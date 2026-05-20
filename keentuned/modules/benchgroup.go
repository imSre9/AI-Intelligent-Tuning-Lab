// * Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
// * SPDX-License-Identifier: MulanPSL-2.0

package modules

import (
	"encoding/json"
	"fmt"
	"keentuned/common"
	"os"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"gonum.org/v1/gonum/stat"
)

const (
	itemLenWarnFmt      = "find bench.json items length [%v] is not equal to /benchmark response scores length [%v], please check the bench.json and the python script whether matched"
	itemNotFoundWarnFmt = "benchmark response  [%v] detail info not exist, please check the bench.json and the python script whether matched"

	debugScoreInfoFmt = "\n\t[%v]\t(weight: %.1f)\tscores %v,\taverage = %.3f,\t%v"
	positiveWeightFmt = "\n\t[%v]\t(weight: %.1f)\taverage scores = %.3f"
)

var BenchDusConn *dbus.Conn
var benchDusCh []chan *dbus.Signal
var BenchReady []chan struct{}

type benchYml struct {
	IP        string `yaml:"ip"`
	Available bool   `yaml:"available"`
	Dest      Dest   `yaml:"destination"`
	BenchConf string `yaml:"benchmark"`
}

type Dest struct {
	IP        string `yaml:"ip"`
	Reachable bool   `yaml:"reachable"`
}

type Metrics struct {
	Name     string    `json:"name,omitempty"`
	Negative bool      `json:"negative"`
	Weight   float32   `json:"weight"`
	Strict   bool      `json:"strict"`
	Value    float64   `json:"value,omitempty"`
	Baseline []float64 `json:"base,omitempty"`
}

type Benchmark struct {
	Command    string    `json:"benchmark_cmd"`
	ScriptPath string    `json:"local_script_path"`
	Metrics    []Metrics `json:"items"`
}

type BenchGroup struct {
	IPs           []string
	Benchmark     Benchmark
	BenchConf     string
	Port          string
	RespPort      string
	RespIP        string
	DestIP        string
	Timeout       int
	HeartbeatTime int
	SafeQuit      *SafeChan
}

func (metrics Metrics) Report() error {
	return nil
}

func (metrics Metrics) toString() error {
	return nil
}

// Connect to the benchmark group and run baseline benchmark
func (bench BenchGroup) Connect(round int) ([]Metrics, string, error) {
	// try to connect to the benchmark group
	err := bench.SafeQuit.CheckStopped()
	if err != nil {
		return nil, "", fmt.Errorf("connect bench process ahead stopped")
	}

	err = bench.CheckAvailable()
	if err != nil {
		return nil, "", err
	}

	// send benchmark script to the benchmark group
	err = bench.sendScript()
	if err != nil {
		return nil, "", err
	}

	// run baseline benchmark
	isBase := true
	metrics, benchmarkResult, err := bench.RunBenchmark(round, isBase)
	if err != nil {
		return nil, "", err
	}

	// check benchmark heartbeat
	go func() {
		t := time.NewTicker(time.Duration(bench.HeartbeatTime) * time.Second)
		common.Debugf("", "bench heartbeat checking time %v...\n", time.Duration(bench.HeartbeatTime)*time.Second)
		maxRetryNum := 3
		count := 0
		defer t.Stop()
		for {
			select {
			case <-t.C:
				err := bench.CheckAlive()
				if err != nil {
					count++
				}

				if count >= maxRetryNum {
					common.Debugln("", "bench heartbeat checking failed")
					bench.Terminate()
					return
				}
			case _, ok := <-bench.SafeQuit.C:
				if !ok {
					common.Debugln("", "bench safe quit")
					bench.Terminate()
					return
				}
			case <-common.TuningServiceFinish:
				common.Debugln("", "bench service active finish")
				bench.SafeQuit.SafeStop()
				return
			}
		}

	}()

	return metrics, benchmarkResult, nil
}

func (bench BenchGroup) CheckBenchmark() (Benchmark, error) {
	// get origin benchmark config
	origin, err := common.GetBenchMark(bench.BenchConf)
	if err != nil {
		return Benchmark{}, err
	}

	// convert origin benchmark config to dest benchmark config
	err = common.ConvertoDest(origin, &bench.Benchmark)
	if err != nil {
		return Benchmark{}, err
	}

	return bench.Benchmark, nil
}

/*
request:

	{
		"bench_id": 1,
		"benchmark_cmd": "python3 benchmark/wrk/wrk_http_long.py localhost",
		"resp_ip": "xx.xx.xx.xx",
		"resp_port": "9871"
	}

response:
{"suc": true, "msg": "Benchmark is Runing"}

report:

	{
		"suc": true,
		"msg": {
			"Latency_90": [
				10350.0
			],
			"Latency_99": [
				21080.0
			],
			"Requests_sec": [
				40645.81
			],
			"Transfer_sec": [
				164590000.0
			]
		},
		"bench_id": 1
	}
*/
func (bench BenchGroup) RunBenchmark(round int, isBase bool) ([]Metrics, string, error) {
	if err := bench.SafeQuit.CheckStopped(); err != nil {
		return nil, "", fmt.Errorf("run benchmark process ahead stopped")
	}

	var (
		wg           sync.WaitGroup
		metrics      []Metrics
		errMsgs      = make([]string, len(bench.IPs))
		benchResults = make([]map[string][]float64, len(bench.IPs))
		err          error

		// Concurrency Execution Benchmark Request
		benchmarkCmd = strings.Replace(strings.Replace(bench.Benchmark.Command, "{remote_script_path}", bench.Benchmark.ScriptPath, 1), "{target_ip}", bench.DestIP, 1)
	)

	benchDusCh = make([]chan *dbus.Signal, len(bench.IPs)+1)
	BenchReady = make([]chan struct{}, len(bench.IPs)+1)
	BenchDusConn, err = dbus.SessionBus()
	if err != nil {
		return nil, "", err
	}

	defer BenchDusConn.Close()

	for idx, ip := range bench.IPs {
		BenchReady[idx+1] = make(chan struct{}, 1)
		wg.Add(1)
		go func(wg *sync.WaitGroup, ip string, idx int, errMsgs []string) {
			defer func() {
				common.IsInnerBenchRequests[idx+1] = false
				wg.Done()
			}()

			req := common.Requester{
				Method: "POST",
				URL:    fmt.Sprintf("%s:%s/benchmark", ip, bench.Port),
				Body: map[string]interface{}{
					"bench_id":      idx + 1,
					"benchmark_cmd": benchmarkCmd,
					"resp_ip":       common.Daemon.IP,
					"resp_port":     common.Daemon.Port,
				},
			}

			common.IsInnerBenchRequests[idx+1] = true

			var benchmarkRes = make(map[string][]float64)

			for i := 1; i <= round; i++ {
				err := bench.shortConnRequest(req, ip, idx+1, benchmarkRes)
				if err != nil {
					errMsgs[idx] = fmt.Sprint(err)
					return
				}
			}

			benchResults[idx] = benchmarkRes

		}(&wg, ip, idx, errMsgs)

	}

	wg.Wait()

	var retErrMsg string
	for i := range errMsgs {
		if errMsgs[i] != "" {
			retErrMsg += fmt.Sprintln(errMsgs[i])
		}
	}

	if retErrMsg != "" {
		return nil, "", fmt.Errorf(retErrMsg)
	}

	// merge results
	var resultMap = make(map[string][]float64)
	for _, result := range benchResults {
		for name, value := range result {
			resultMap[name] = append(resultMap[name], value...)
		}
	}

	var resultString string

	for _, item := range bench.Benchmark.Metrics {
		average := stat.Mean(resultMap[item.Name], nil)
		if isBase {
			item.Baseline = resultMap[item.Name]
		} else {
			item.Value = average
		}

		if item.Weight > 0.0 {
			resultString += fmt.Sprintf(positiveWeightFmt, item.Name, item.Weight, average)
		}

		metrics = append(metrics, item)
	}

	return metrics, resultString, nil
}

func (bench BenchGroup) shortConnRequest(req common.Requester, ip string, ipIdx int, benchmarkRes map[string][]float64) error {
	var resp = common.GeneralResp{}

	dbusMatchOpts, err := bench.createBenchDbusSignal(ipIdx)
	if err != nil {
		return fmt.Errorf("create benchmark Dbus signal failed, %v", err)
	}

	defer BenchDusConn.RemoveMatchSignal(dbusMatchOpts...)

	if err := common.RemoteCall(req, &resp); err != nil {
		return fmt.Errorf("remote call '%v' for benchmark err: %v", ip, err)
	}

	if !resp.Suc {
		return fmt.Errorf("remote call '%v' for benchmark failed: %v", ip, resp.Msg)
	}

	ticker := time.NewTicker(time.Duration(bench.Timeout) * time.Minute)
	defer ticker.Stop()

	if err := bench.SafeQuit.CheckStopped(); err != nil {
		return fmt.Errorf("wait for benchmark result process ahead stopped")
	}

	select {
	case <-ticker.C:
		return fmt.Errorf("remote call '%v' for benchmark timeout", ip)
	case <-common.StopSig:
		_ = bench.Terminate()
		return fmt.Errorf("node %v benchmark ahead stopped", ip)
	case <-BenchReady[ipIdx]:
		var result = struct {
			Suc bool        `json:"suc"`
			Msg interface{} `json:"msg"`
			ID  int         `json:"bench_id"`
		}{}

		var info []byte
		var ok bool
		fullSignalName := fmt.Sprintf("com.keentune.Benchmark%v.MessageReceived%v", ipIdx, ipIdx)
		for signal := range benchDusCh[ipIdx] {
			if signal.Name == fullSignalName {
				// fmt.Printf("receive message %v\n", id)
				info, ok = signal.Body[0].([]byte)
				if !ok {
					return fmt.Errorf("remote call '%v' assert dbus singnal body failed", ip)
				}
				break
			}

		}

		err := json.Unmarshal(info, &result)
		if err != nil {
			return fmt.Errorf("benchmark response unmarshal err: %v", err)
		}

		if !result.Suc {
			msg := fmt.Sprint(result.Msg)
			if msg == "benchmark running stderr: stderr = unable to connect to localhost:http Connection refused" {
				return fmt.Errorf("'%v' benchmark failed, check if the 'nginx' service is running properly", ip)
			}

			return fmt.Errorf("remote call '%v' for benchmark err: %v", ip, msg)
		}

		res, ok := result.Msg.(map[string]interface{})
		if !ok {
			return fmt.Errorf("remote call '%v' for benchmark assert  msg err: %v", ip, result.Msg)
		}

		for name, values := range res {
			for _, value := range values.([]interface{}) {
				result, ok := value.(float64)
				if !ok {
					return fmt.Errorf("remote call '%v' for benchmark assert value to float64 failed: %v", ip, value)
				}
				benchmarkRes[name] = append(benchmarkRes[name], result)
			}
		}

		return nil
	}
}

func (bench BenchGroup) Terminate() error {
	req := common.Requester{
		URL:    "/terminate",
		Method: "get",
		Body:   nil,
	}

	var resp = common.GeneralResp{}

	results, err := bench.request(req, &resp)
	if err != nil {
		return err
	}

	var errMsg string

	for i := range results {
		res, ok := results[i].(*common.GeneralResp)
		if !ok {
			errMsg += fmt.Sprintln("assert resp to general object failed")
			continue
		}
		if !res.Suc {
			errMsg += fmt.Sprintln(res.Msg)
			continue
		}
	}

	errMsg = strings.TrimSpace(errMsg)
	if errMsg != "" {
		return fmt.Errorf(errMsg)
	}

	return nil
}

func (bench BenchGroup) request(req common.Requester, resp interface{}) ([]interface{}, error) {
	result := make([]interface{}, len(bench.IPs))
	errMsg := make([]string, len(bench.IPs))
	var wg sync.WaitGroup
	for i := range bench.IPs {
		wg.Add(1)
		go func(id int, bench BenchGroup, req common.Requester, resp interface{}, wg *sync.WaitGroup) {
			defer wg.Done()
			uri := req.URL
			req.URL = fmt.Sprintf("%s:%s%s", bench.IPs[id], bench.Port, uri)

			if err := common.RemoteCall(req, resp); err != nil {
				errMsg[id] = fmt.Sprintf("%s remote call err: %v", uri, err)
				return
			}

			result[id] = resp
		}(i, bench, req, resp, &wg)

	}

	wg.Wait()

	var retMsg string

	for i := range errMsg {
		if errMsg[i] != "" {
			retMsg += errMsg[i] + "\n"
		}
	}

	retMsg = strings.TrimSpace(retMsg)
	if retMsg != "" {
		return nil, fmt.Errorf(retMsg)
	}

	return result, nil
}

func (bench BenchGroup) CheckAvailable() error {
	req := common.Requester{
		URL:    "/avaliable",
		Method: "post",
		Body: map[string]string{
			"agent_address": bench.DestIP,
		},
	}

	var resp = map[string]bool{}

	results, err := bench.request(req, &resp)
	if err != nil {
		return err
	}

	var unavailable string

	for idx, result := range results {
		res, ok := result.(*map[string]bool)
		if !ok {
			return fmt.Errorf("assert type %v to *map error", reflect.TypeOf(result))
		}

		resMap := *res

		if !resMap[bench.DestIP] {
			unavailable += fmt.Sprintf("bench %s can't connect to target %s\n", bench.IPs[idx], bench.DestIP)
		}
	}

	if unavailable != "" {
		return fmt.Errorf(unavailable)
	}

	return nil
}

func (bench BenchGroup) CheckAlive() error {
	req := common.Requester{
		URL:    "/status",
		Method: "get",
		Body:   nil,
	}

	var resp = common.StatusResp{}

	results, err := bench.request(req, &resp)
	if err != nil {
		return err
	}

	var notAliveInfo string

	for idx, result := range results {
		res, ok := result.(*common.StatusResp)
		if !ok || res.Status != "alive" {
			notAliveInfo += fmt.Sprintf("%s is not alive\n", bench.IPs[idx])
		}
	}

	if notAliveInfo != "" {
		return fmt.Errorf(notAliveInfo)
	}

	return nil
}

func (bench BenchGroup) sendScript() error {
	fileName := common.GetBenchJsonPath(bench.Benchmark.ScriptPath)

	if fileName == "" {
		return fmt.Errorf("can't find benchmark script '%v'", bench.Benchmark.ScriptPath)
	}

	benchBytes, err := os.ReadFile(fileName)
	if err != nil {
		return fmt.Errorf("read %v err:%v", bench.Benchmark.ScriptPath, err)
	}

	req := common.Requester{
		URL:    "/sendfile",
		Method: "post",
		Body: map[string]interface{}{
			"file_name":   bench.Benchmark.ScriptPath,
			"body":        string(benchBytes),
			"encode_type": "utf-8",
		},
	}

	var resp = common.GeneralResp{}

	results, err := bench.request(req, &resp)
	if err != nil {
		return err
	}

	var errMsg string
	for _, result := range results {
		res, ok := result.(*common.GeneralResp)
		if !ok || !res.Suc {
			errMsg += res.Msg + "\n"
		}
	}

	if errMsg != "" {
		return fmt.Errorf(errMsg)
	}

	return nil
}

func (bench BenchGroup) createBenchDbusSignal(ipIdx int) ([]dbus.MatchOption, error) {
	var err error

	suffix := fmt.Sprint(ipIdx)
	objPath := fmt.Sprintf("/com/keentune/BenchmarkResult%s", suffix)
	matchRules := []dbus.MatchOption{
		dbus.WithMatchObjectPath(dbus.ObjectPath(objPath)),
		dbus.WithMatchInterface("com.keentune.Benchmark" + suffix),
		dbus.WithMatchMember("MessageReceived" + suffix),
	}

	// listen the specified signal with rules
	err = BenchDusConn.AddMatchSignal(matchRules...)
	if err != nil {
		return nil, err
	}

	benchDusCh[ipIdx] = make(chan *dbus.Signal, 1)
	BenchDusConn.Signal(benchDusCh[ipIdx])

	return matchRules, nil
}

func (bench BenchGroup) GetAvailable(wg *sync.WaitGroup, yml map[string]interface{}, retInfo *string) {
	defer wg.Done()

	req := common.Requester{
		URL:    "/avaliable",
		Method: "post",
		Body: map[string]string{
			"agent_address": bench.DestIP,
		},
	}

	var resp = map[string]bool{}
	benchGrpYml := make([]benchYml, 0)

	results, err := bench.request(req, &resp)
	if err != nil {
		*retInfo = fmt.Sprintf("bench group request avaliable failed, %v", err)
		for _, srcIp := range bench.IPs {
			benchGrpYml = append(benchGrpYml, benchYml{
				IP:        srcIp,
				Available: false,
				Dest: Dest{
					IP:        bench.DestIP,
					Reachable: false,
				},
			})
		}

		yml["bench-group-1"] = benchGrpYml
		return
	}

	for idx, result := range results {
		res, ok := result.(*map[string]bool)
		if !ok {
			benchGrpYml = append(benchGrpYml, benchYml{
				IP:        bench.IPs[idx],
				Available: true,
				BenchConf: bench.BenchConf,
				Dest: Dest{
					IP:        bench.DestIP,
					Reachable: false,
				},
			})

			continue
		}

		destInfo := *res
		benchGrpYml = append(benchGrpYml, benchYml{
			IP:        bench.IPs[idx],
			Available: true,
			BenchConf: bench.BenchConf,
			Dest: Dest{
				IP:        bench.DestIP,
				Reachable: destInfo[bench.DestIP],
			},
		})
	}

	yml["bench-group-1"] = benchGrpYml
}

func (bench BenchGroup) ShowStart() (string, []string) {
	var (
		req = common.Requester{
			URL:    "/avaliable",
			Method: "post",
			Body: map[string]string{
				"agent_address": bench.DestIP,
			},
		}

		resp          = map[string]bool{}
		okInfo        string
		warningMsg    []string
		okIPs         []string
		destReachable = true
	)

	for _, ip := range bench.IPs {
		req.URL = fmt.Sprintf("%s:%s%s", ip, bench.Port, req.URL)
		err := common.RemoteCall(req, &resp)
		if err != nil {
			warning := fmt.Sprintf("bench-group[%v] source offline: %v\n", 1, ip)
			warningMsg = append(warningMsg, warning)
			continue
		}

		if !resp[ip] {
			warning := fmt.Sprintf("bench-group[%v] source %v destination unreachable: %v\n", 1, ip, bench.DestIP)
			warningMsg = append(warningMsg, warning)
			destReachable = false
		}

		okIPs = append(okIPs, ip)
	}

	if len(okIPs) == 0 {
		return "", warningMsg
	}

	if destReachable {
		okInfo = fmt.Sprintf("bench-group[%v]:\n"+
			"\tsource: %v\n"+
			"\tdestination: %v\n",
			1, strings.Join(okIPs, ", "), bench.DestIP)
		return okInfo, warningMsg
	}

	okInfo = fmt.Sprintf("bench-group[%v]:\n"+
		"\tsource: %v\n",
		1, strings.Join(okIPs, ", "))
	return okInfo, warningMsg
}
