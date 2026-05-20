// * Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
// * SPDX-License-Identifier: MulanPSL-2.0

package modules

import (
	"encoding/json"
	"fmt"
	"keentuned/api"
	"keentuned/common"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

type Brain struct {
	IP                     string
	Port                   string
	Job                    string
	Iteration              int
	TuningAlgo             string
	SensitizeAlgo          string
	AvaliableTuningAlgo    []string
	AvaliableSensitizeAlgo []string
	rules                  [][3]string
	Timeout                int
	HeartbeatTime          int
	SafeQuit               *SafeChan

	// Mutex                  sync.Mutex
}

type brainAVLResp struct {
	Success   bool     `json:"suc"`
	Data      []string `json:"data"`
	Explainer []string `json:"explainer"`
	Tune      []string `json:"tune"`
}

type brainYml struct {
	BrainIP  string   `yaml:"ip"`
	AlgoTune []string `yaml:"algo_tuning"`
	AlgoSen  []string `yaml:"algo_sensi"`
}

// connect and init brain
func (brain *Brain) Connect(knobs []Knob, rules [][3]string, metrics []Metrics) error {
	if err := brain.SafeQuit.CheckStopped(); err != nil {
		return fmt.Errorf("connect brain process ahead stopped")
	}

	err := brain.CheckAvailable()
	if err != nil {
		return err
	}

	err = brain.init(knobs, rules, metrics)
	if err != nil {
		return err
	}

	go func() {
		t := time.NewTicker(time.Duration(brain.HeartbeatTime) * time.Second)
		common.Debugf("", "brain heartbeat checking time %v...\n", time.Duration(brain.HeartbeatTime)*time.Second)
		reTry := 3
		count := 0
		defer t.Stop()
		for {
			select {
			case <-t.C:
				err := brain.CheckAvailable()
				if err != nil {
					count++
				}

				if count >= reTry {
					brain.Terminate()
					common.Debugln("", "brain heartbeat checking failed")
					return
				}
			case _, ok := <-brain.SafeQuit.C:
				if !ok {
					brain.Terminate()
					common.Debugln("", "brain safe quit")
					return
				}
			case <-common.TuningServiceFinish:
				brain.SafeQuit.SafeStop()
				common.Debugln("", "brain service active finish")
				return
			}
		}
	}()

	return nil
}

/*
response:
{
	"iteration": 0,
	"candidate": [
		{
			"domain": "sysctl",
			"name": "net.unix.max_dgram_qlen@group-1",
			"range": [
				128,
				1048576
			],
			"dtype": "int",
			"step": 128,
			"base": "400383",
			"value": 390223
		}
	],
	"budget": 1.0,
	"parameter_value": "390223,1,42,347"
}
*/

func (brain *Brain) Acquire(grpCount int) ([]Profile, error) {
	if err := brain.SafeQuit.CheckStopped(); err != nil {
		return nil, fmt.Errorf("brain acquire process ahead stopped")
	}

	url := fmt.Sprintf("%s:%s/acquire", brain.IP, brain.Port)
	req := common.Requester{
		URL:    url,
		Method: "get",
		Body:   nil,
	}
	var resp struct {
		// Suc            bool        `json:"suc"`
		// Msg            string      `json:"msg"`
		Iteration      int         `json:"iteration"`
		Candidate      []Parameter `json:"candidate"`
		Budget         float64     `json:"budget"`
		ParameterValue string      `json:"parameter_value"`
	}

	err := common.RemoteCall(req, &resp)
	if err != nil {
		return []Profile{}, err
	}

	var profiles = make([]Profile, grpCount)
	for _, param := range resp.Candidate {
		nameParts := strings.Split(param.Name, "@group-")
		if len(nameParts) != 2 {
			return []Profile{}, fmt.Errorf("invalid parameter name: %s, expect 'xxx@group-n'", param.Name)
		}

		grpIdx, err := strconv.Atoi(nameParts[1])
		if err != nil {
			return []Profile{}, fmt.Errorf("parse '%v' for group index: %v, expect '1-9'", param.Name, err)
		}

		if grpIdx > len(profiles) {
			return []Profile{}, fmt.Errorf("invalid group index: %d, expect [1,%v]", grpIdx, grpCount)
		}

		profiles[grpIdx-1].Parameters = append(profiles[grpIdx-1].Parameters, param)
	}

	paramValCSV := &common.CSVFile{
		File: fmt.Sprintf("%v/parameters_value.csv", common.GetTuningPath(brain.Job)),
	}

	err = paramValCSV.Append(strings.Split(resp.ParameterValue, ","))
	if err != nil {
		common.Errorf("", "save parameters value failed: %v", err)
	}

	return profiles, nil
}

/*
request:
{
	"bench_score": {
		"Latency_90": [
			12070
		],
		"Latency_99": [
			26830
		],
		"Requests_sec": [
			37447.37
		],
		"Transfer_sec": [
			151640000
		]
	},
	"iteration": 0
}

response:
{
	"suc": true,
	"msg": "",
	"time_data": "1700794462.1716025,1700794462.1799302,1700794464.9492595,1700794464.9498382",
	"score_data": "37447.37,7.869052185206781"
}
*/

func (brain *Brain) Feedback(metrics []Metrics, iteration int) error {
	if err := brain.SafeQuit.CheckStopped(); err != nil {
		return fmt.Errorf("feedback to brain process ahead stopped")
	}

	items := map[string][]float64{}
	for _, metric := range metrics {
		items[metric.Name] = []float64{
			metric.Value,
		}
	}

	body := map[string]interface{}{
		"bench_score": items,
		"iteration":   iteration,
	}

	url := fmt.Sprintf("%s:%s/feedback", brain.IP, brain.Port)
	req := common.Requester{
		URL:    url,
		Method: "post",
		Body:   body,
	}

	var resp = struct {
		Suc       bool   `json:"suc"`
		Msg       string `json:"msg"`
		TimeData  string `json:"time_data"`
		ScoreData string `json:"score_data"`
	}{}

	err := common.RemoteCall(req, &resp)
	if err != nil {
		return err
	}

	if !resp.Suc {
		return fmt.Errorf("call brain 'feedback' failed, msg: %v", resp.Msg)
	}

	scoreCSV := &common.CSVFile{
		File: fmt.Sprintf("%v/score.csv", common.GetTuningPath(brain.Job)),
	}

	err = scoreCSV.Append(strings.Split(resp.ScoreData, ","))
	if err != nil {
		common.Errorf("", "save score value failed: %v", err)
	}

	timeCSV := &common.CSVFile{
		File: fmt.Sprintf("%v/time.csv", common.GetTuningPath(brain.Job)),
	}

	err = timeCSV.Append(strings.Split(resp.TimeData, ","))
	if err != nil {
		common.Errorf("", "append time.csv failed: %v", err)
	}

	return nil
}

// end and return best profile
func (brain *Brain) End(grpCount int, force bool) ([]Profile, []Dump, error) {
	var (
		profiles []Profile
		dumps    []Dump
		err      error
	)

	if !force {
		profiles, dumps, err = brain.Best(grpCount)
		if err != nil {
			return []Profile{}, []Dump{}, err
		}
	}

	url := fmt.Sprintf("%s:%s/end", brain.IP, brain.Port)
	req := common.Requester{
		URL:    url,
		Method: "get",
		Body:   nil,
	}

	var resp = common.GeneralResp{}
	_ = common.RemoteCall(req, &resp)
	if err != nil {
		fmt.Printf("call brain 'end' failed, msg: %v\n", resp.Msg)
		return profiles, dumps, err
	}

	return profiles, dumps, nil
}

func (brain *Brain) CheckAvailable() error {
	_, err := brain.available()

	return err
}

func (brain *Brain) available() (brainAVLResp, error) {
	url := fmt.Sprintf("%s:%s/avaliable", brain.IP, brain.Port)

	req := common.Requester{
		URL:    url,
		Method: "get",
		Body:   nil,
	}

	resp := brainAVLResp{}

	err := common.RemoteCall(req, &resp)
	if err != nil {
		return resp, fmt.Errorf("call brain 'available' failed: %v", err)
	}

	return resp, nil
}

/*
init request:
{
	"algorithm": "random",
	"baseline_score": {
		"Latency_90": {
			"negative": true,
			"weight": 0,
			"strict": true,
			"base": [
				10350
			]
		}
	},
	"iteration": 12,
	"name": "11_24_test_copy",
	"parameters": [
		{
			"domain": "sysctl",
			"name": "net.unix.max_dgram_qlen@group-1",
			"range": [
				128,
				1048576
			],
			"dtype": "int",
			"step": 128,
			"base": "400383"
		},
		{
			"domain": "sysctl",
			"name": "net.ipv4.tcp_sack@group-1",
			"options": [
				"0",
				"1"
			],
			"dtype": "string",
			"base": "0"
		}
	],
	"rule_list": []
}

init response:
{
	"suc": true,
	"msg": "",
	"parameters_head": "net.unix.max_dgram_qlen@group-1,net.ipv4.tcp_sack@group-1",
	"score_head": "Requests_sec,mathematical_loss",
	"time_head": "acquire_start,acquire_end,feedback_start,feedback_end"
}*/
// Init ...
func (brain *Brain) init(knobs []Knob, rules [][3]string, metrics []Metrics) error {
	if err := brain.SafeQuit.CheckStopped(); err != nil {
		return fmt.Errorf("init brain process ahead stopped")
	}

	url := fmt.Sprintf("%s:%s/init", brain.IP, brain.Port)
	baseScore := map[string]Metrics{}
	for _, metric := range metrics {
		name := metric.Name
		metric.Name = ""
		baseScore[name] = metric
	}

	body := map[string]interface{}{
		"algorithm":      brain.TuningAlgo,
		"name":           brain.Job,
		"parameters":     knobs,
		"rule_list":      rules,
		"baseline_score": baseScore,
		"iteration":      brain.Iteration,
	}

	req := common.Requester{
		URL:    url,
		Method: "post",
		Body:   body,
	}

	var initResp = struct {
		Suc       bool        `json:"suc"`
		Msg       interface{} `json:"msg"`
		ParamHead string      `json:"parameters_head"`
		ScoreHead string      `json:"score_head"`
		TimeHead  string      `json:"time_head"`
	}{}

	// fmt.Printf("brain init request %+v\n", req.Body)

	err := common.RemoteCall(req, &initResp)
	if err != nil {
		return fmt.Errorf("call brain 'init' failed: %v", err)
	}

	if !initResp.Suc {
		return fmt.Errorf("'init' failed, msg: %v", initResp.Msg)
	}

	jobPath := common.GetTuningPath(brain.Job)
	paramPath := fmt.Sprintf("%v/parameters_value.csv", jobPath)
	_ = os.WriteFile(paramPath, []byte(initResp.ParamHead+"\n"), 0666)

	scorePath := fmt.Sprintf("%v/score.csv", jobPath)
	_ = os.WriteFile(scorePath, []byte(initResp.ScoreHead+"\n"), 0666)

	timePath := fmt.Sprintf("%v/time.csv", jobPath)
	err = os.WriteFile(timePath, []byte(initResp.TimeHead+"\n"), 0666)
	if err != nil {
		common.Errorf(common.ParamTune, "write time csv failed: %v", err)
	}

	knobsBytes, err := json.Marshal(knobs)
	if err != nil {
		common.Warnf(common.ParamTune, "save to knobs.json %v", err)
	} else {
		knobsFile := fmt.Sprintf("%v/knobs.json", common.GetTuningPath(brain.Job))
		_ = os.WriteFile(knobsFile, knobsBytes, 0666)
	}

	scoreBytes, err := json.Marshal(baseScore)
	if err != nil {
		common.Warnf(common.ParamTune, "save to bench.json %v", err)
	} else {
		benchFile := fmt.Sprintf("%v/bench.json", common.GetTuningPath(brain.Job))
		_ = os.WriteFile(benchFile, scoreBytes, 0666)
	}
	return nil
}

func (brain *Brain) Terminate() error {
	url := fmt.Sprintf("%s:%s/terminate", brain.IP, brain.Port)
	req := common.Requester{
		URL:    url,
		Method: "get",
		Body:   nil,
	}

	var resp = common.GeneralResp{}

	err := common.RemoteCall(req, &resp)
	if err != nil {
		return fmt.Errorf("call brain 'terminate' failed: %v", err)
	}

	if !resp.Suc {
		return fmt.Errorf("call brain 'terminate' failed, msg: %v", resp.Msg)
	}

	return nil
}

/*
best response:
{
	"iteration": 0,
	"candidate": [
		{
			"domain": "sysctl",
			"name": "net.unix.max_dgram_qlen@group-1",
			"range": [
				128,
				1048576
			],
			"dtype": "int",
			"step": 128,
			"base": "400383",
			"value": 390223
		},
		{
			"domain": "sysctl",
			"name": "net.ipv4.tcp_sack@group-1",
			"options": [
				"0",
				"1"
			],
			"dtype": "string",
			"base": "0",
			"value": "0"
		}
	],

	"bench_score": {
		"Latency_90": {
			"negative": true,
			"weight": 100,
			"strict": true,
			"base": [
				10350
			],
			"value": 12070.0
		}
	}
}
*/

func (brain *Brain) Best(grpCount int) ([]Profile, []Dump, error) {
	if err := brain.SafeQuit.CheckStopped(); err != nil {
		return nil, nil, fmt.Errorf("get best from brain process ahead stopped")
	}

	url := fmt.Sprintf("%s:%s/best", brain.IP, brain.Port)
	req := common.Requester{
		URL:    url,
		Method: "get",
		Body:   nil,
	}

	var resp struct {
		Iteration  int                `json:"iteration"`
		Candidate  []Knob             `json:"candidate"`
		BenchScore map[string]Metrics `json:"bench_score"`
	}

	err := common.RemoteCall(req, &resp)
	if err != nil {
		return []Profile{}, []Dump{}, err
	}

	if len(resp.Candidate) == 0 {
		return []Profile{}, []Dump{}, fmt.Errorf("no candidate found")
	}

	var profiles = make([]Profile, grpCount)
	var dumps = make([]Dump, grpCount)
	for _, knob := range resp.Candidate {
		nameParts := strings.Split(knob.Name, "@group-")
		if len(nameParts) != 2 {
			return []Profile{}, []Dump{}, fmt.Errorf("invalid parameter name: %s, expect 'xxx@group-n'", knob.Name)
		}

		grpIdx, err := strconv.Atoi(nameParts[1])
		if err != nil {
			return []Profile{}, []Dump{}, fmt.Errorf("parse '%v' for group index: %v, expect '1-9'", knob.Name, err)
		}

		if grpIdx > len(profiles) {
			return []Profile{}, []Dump{}, fmt.Errorf("invalid group index: %d, expect [1,%v]", grpIdx, grpCount)
		}

		var profileParam Parameter

		err = common.ConvertoDest(knob, &profileParam)
		if err != nil {
			return []Profile{}, []Dump{}, err
		}

		profiles[grpIdx-1].Parameters = append(profiles[grpIdx-1].Parameters, profileParam)

		dumps[grpIdx-1].Parameters = append(dumps[grpIdx-1].Parameters, knob)
	}

	for idx := range dumps {
		dumps[idx].Iteration = resp.Iteration
		dumps[idx].Score = resp.BenchScore
	}

	return profiles, dumps, nil
}

func (brain *Brain) KeepAlive(data string) error {
	if err := brain.SafeQuit.CheckStopped(); err != nil {
		return fmt.Errorf("check brain alive process ahead stopped")
	}

	if err := brain.CheckDataReady(data); err != nil {
		return err
	}

	go func() {
		t := time.NewTicker(time.Duration(brain.HeartbeatTime) * time.Second)
		common.Debugf("", "brain heartbeat checking training time %v...\n", time.Duration(brain.HeartbeatTime)*time.Second)
		reTry := 3
		count := 0
		defer t.Stop()
		for {
			select {
			case <-t.C:
				err := brain.CheckAvailable()
				if err != nil {
					count++
				}

				if count >= reTry {
					brain.Terminate()
					common.Debugln("", "brain heartbeat checking failed")
					return
				}

			case <-common.TrainingServiceFinish:
				brain.SafeQuit.SafeStop()
				common.Debugln("", "brain service active finish")
				return
			case _, ok := <-brain.SafeQuit.C:
				if !ok {
					_ = brain.Terminate()
					common.Debugln("", "brain service active finish")
					return
				}
			}
		}
	}()

	return nil
}

func (brain *Brain) CheckDataReady(data string) error {
	err := common.Ping(brain.IP, brain.Port)
	if err != nil {
		return fmt.Errorf("ping brain service failed, %v", err)
	}

	availableResp, err := brain.available()
	if err != nil {
		return err
	}

	for _, value := range availableResp.Data {
		if value == data {
			return nil
		}
	}

	return fmt.Errorf("data file '%v' does not exist", data)
}

func (brain *Brain) TrainImpl(flag api.TrainFlag) error {
	if err := brain.SafeQuit.CheckStopped(); err != nil {
		return fmt.Errorf("training imply process ahead stopped")
	}

	reportIP, err := common.GetExternalIP()
	if err != nil {
		return fmt.Errorf("get local external ip err:%v", err)
	}

	sensitivity := &Sensitivity{
		IP:         brain.IP,
		Port:       brain.Port,
		Data:       flag.Data,
		Job:        flag.Job,
		ReportIP:   reportIP,
		ReportPort: common.Daemon.Port,
		Algo:       brain.SensitizeAlgo,
		trials:     flag.Trials,
	}

	err = sensitivity.start()
	if err != nil {
		return err
	}

	SensiDbusConn, err = dbus.SessionBus()
	if err != nil {
		return err
	}

	defer SensiDbusConn.Close()

	err = brain.createSensiDbusSignal()
	if err != nil {
		return err
	}

	err = brain.reportSensiResult(sensitivity)
	if err != nil {
		return err
	}

	err = sensitivity.saveAndShow()
	if err != nil {
		return err
	}

	return nil
}

func (brain *Brain) reportSensiResult(sensi *Sensitivity) error {
	var sensitizeParams struct {
		Success bool        `json:"suc"`
		Head    string      `json:"head"`
		Result  [][]float64 `json:"result"`
		Msg     interface{} `json:"msg"`
	}

	common.IsInnerSensitizeRequest = true
	defer func() { common.IsInnerSensitizeRequest = false }()

	ticker := time.NewTicker(time.Duration(brain.Timeout) * time.Minute)
	defer ticker.Stop()

	errTimeout := fmt.Errorf("training wait for %v minutes timeout", brain.Timeout)

	select {
	case <-SensiReady:
		fullSignalName := "com.keentune.Sensitize.MessageReceived"
		var info []byte
		var ok bool
		for signal := range sensiDbusCh {
			if signal.Name == fullSignalName {
				info, ok = signal.Body[0].([]byte)
				if !ok {
					return fmt.Errorf("sensitivity assert dbus singnal body failed")
				}
				break
			}

		}

		if err := json.Unmarshal(info, &sensitizeParams); err != nil {
			return err
		}

		if !sensitizeParams.Success {
			return fmt.Errorf("report sensitivity error msg: %v", sensitizeParams.Msg)
		}
	case <-common.StopSig:
		_ = brain.Terminate()
		return fmt.Errorf("training is ahead stopped")
	case <-ticker.C:
		_ = brain.Terminate()
		return errTimeout

	case _, working := <-brain.SafeQuit.C:
		if !working {
			_ = brain.Terminate()
			return fmt.Errorf("training is stopped ahead")
		}
	}

	sensi.Result = sensitizeParams.Result
	sensi.Header = sensitizeParams.Head

	return nil
}

func (brain *Brain) GetAvailable(wg *sync.WaitGroup, yml map[string]interface{}, retInfo *string) {
	defer wg.Done()
	var brainDetail brainYml
	var availableResp brainAVLResp
	availableResp, err := brain.available()
	if err != nil {
		yml["brain"] = brainYml{
			BrainIP: brain.IP,
		}

		*retInfo = fmt.Sprint(err)
		return
	}

	brainDetail.BrainIP = brain.IP

	brainDetail.AlgoTune = availableResp.Tune
	brainDetail.AlgoSen = availableResp.Explainer

	yml["brain"] = brainDetail
}

func (brain *Brain) ShowStart() (string, string) {
	res, err := brain.available()
	if err != nil {
		return "", fmt.Sprintf("%v brain offline: %v\n", common.WarningFlag, brain.IP)
	}

	okInfo := fmt.Sprintf("brain: %v\n", brain.IP)
	okInfo += fmt.Sprintf("Avaliable algorithm: %v\n"+
		"Avaliable sensitivity algorithm: %v\n",
		strings.Join(res.Tune, ", "), strings.Join(res.Explainer, ", "))

	return okInfo, ""
}

func (brain *Brain) createSensiDbusSignal() error {
	if err := brain.SafeQuit.CheckStopped(); err != nil {
		return fmt.Errorf("create sensitize dbus signal, %v", err)
	}

	matchRules := []dbus.MatchOption{
		dbus.WithMatchObjectPath("/com/keentune/SensitizeResult"),
		dbus.WithMatchInterface("com.keentune.Sensitize"),
		dbus.WithMatchMember("MessageReceived"),
	}

	// add signal
	err := SensiDbusConn.AddMatchSignal(matchRules...)
	if err != nil {
		return err
	}

	// process the received signal in another goroutine
	sensiDbusCh = make(chan *dbus.Signal, 1)
	SensiDbusConn.Signal(sensiDbusCh)
	return nil
}
