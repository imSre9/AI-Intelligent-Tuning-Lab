package main

import (
	"encoding/json"
	"fmt"
	"io"
	"keentuned/common"
	m "keentuned/modules"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	// LimitBytes ...
	LimitBytes = 1024 * 1024 * 5
)

var cmdPattern = "^keentune\\s+" +
	"(" +
	"(--help|init|--version|-v)" +
	"|" +
	"(param\\s+" +
	"(" +
	"(delete\\s+--job\\s+([A-Za-z0-9_]+))" +
	"|(dump\\s+--job\\s+([A-Za-z0-9_]+)(\\s+(--force|-f))?)" +
	"|jobs|list|rollback|stop" +
	"|(tune\\s+(--job|-j)\\s+([A-Za-z0-9_]+)\\s+(--iteration|-i)\\s+[1-9]\\d+)" +
	")" +
	")" +
	"|" +
	"(" +
	"profile\\s+" +
	"(" +
	"(delete\\s+--name\\s+((custom|application|basic|ecs|tuned)/)?([A-Za-z0-9_-]+).conf)" +
	"|(generate\\s+--name\\s+([A-Za-z0-9_-]+).conf(\\s+(--force|-f))?)" +
	"|(info\\s+([A-Za-z0-9_-]+).conf)" +
	"|list|rollback" +
	"|(set\\s+(--group\\d+\\s+)?((custom|application|basic|ecs|tuned)/)?([A-Za-z0-9_-]+).conf)" +
	")" +
	")" +
	"|" +
	"(sensitize\\s+" +
	"(" +
	"(delete\\s+--job\\s+([A-Za-z0-9_]+))" +
	"|jobs|stop" +
	"|(train\\s+--data\\s+([A-Za-z0-9_]+)\\s+--job\\s+([A-Za-z0-9_]+)\\s+--trials\\s+[1-9][0-9]?)" +
	")" +
	")" +
	")\\s?$"

func serveHTTP() {
	router := http.NewServeMux()
	// register router
	register(router)

	addr := ":" + common.Daemon.Port
	svr := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	svr.SetKeepAlivesEnabled(false)
	err := svr.ListenAndServe()
	if err != nil {
		common.Errorf("", "listen and serve err: %v", err)
		os.Exit(1)
	}
}

func register(r *http.ServeMux) {
	r.Handle("/benchmark_result", http.HandlerFunc(handler))
	r.Handle("/sensitize_result", http.HandlerFunc(handler))
	r.Handle("/status", http.HandlerFunc(status))
	r.Handle("/cmd", authMiddleware(http.HandlerFunc(command)))
	r.Handle("/write", authMiddleware(http.HandlerFunc(write)))
	r.Handle("/read", authMiddleware(http.HandlerFunc(read)))
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// some uri only local access allowed for ui
		if r.URL.Path == "/cmd" || r.URL.Path == "/write" || r.URL.Path == "/read" {
			remoteIP := r.RemoteAddr
			ipv4Host := "127.0.0.1"
			localHost := "localhost"
			ipv6Host := "::1"

			if remoteIP == "" {
				http.Error(w, "Access denied. Empty remote address.", http.StatusForbidden)
				return
			}

			ipWithBrackets := remoteIP[:strings.LastIndex(remoteIP, ":")]

			ip := strings.Trim(ipWithBrackets, "[]")
			if ip != ipv4Host && ip != localHost && ip != ipv6Host {
				msg := fmt.Sprintf("Access denied. %v is only accessible from localhost.", r.URL.Path)
				w.WriteHeader(http.StatusForbidden)
				w.Write([]byte(fmt.Sprintf("{\"suc\": false, \"msg\": \"%v\"}", msg)))
				return
			}
		}

		// handle request
		next.ServeHTTP(w, r)
	})
}

func isTimestampWithinRange(timestamp string) bool {
	// Convert a string to an integer
	timeRequest, err := strconv.ParseFloat(timestamp, 64)
	if err != nil {
		return false
	}

	currentTime := time.Now().Unix()

	timeDeviation := int64(100)

	// Check if the request time is within the allowed range
	requestTime := int64(timeRequest)
	if currentTime-timeDeviation > requestTime || currentTime+timeDeviation < requestTime {
		return false
	}

	return true
}

func write(w http.ResponseWriter, r *http.Request) {
	var result = new(string)
	if strings.ToUpper(r.Method) != "POST" {
		*result = fmt.Sprintf("request method '%v' is not supported", r.Method)
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(*result))
		return
	}

	var err error
	defer func() {
		w.WriteHeader(http.StatusOK)
		if err != nil {
			w.Write([]byte(fmt.Sprintf("{\"suc\": false, \"msg\": \"%v\"}", getMsg(err.Error(), ""))))
			common.Errorf("", "write operation: %v", getMsg(err.Error(), ""))
			return
		}

		w.Write([]byte(fmt.Sprintf("{\"suc\": true, \"msg\": \"%s\"}", getMsg(*result, ""))))
		common.Infof("", "write operation: %v", *result)
	}()

	bytes, err := io.ReadAll(&io.LimitedReader{R: r.Body, N: LimitBytes})
	if err != nil {
		return
	}

	var req struct {
		Name    string `json:"name"`
		Info    string `json:"info"`
		Replace string `json:"replace"`
	}

	err = json.Unmarshal(bytes, &req)
	if err != nil {
		err = fmt.Errorf("parse request info failed: %v", err)
		return
	}

	req.Name = strings.TrimSpace(req.Name)

	var (
		pattern         = "^[a-zA-Z0-9_-]+.conf$"
		reqNameMatched  bool
		rplNameMatched  bool
		matchNameErr    error
		matchRplNameErr error
	)

	reqNameMatched, matchNameErr = regexp.MatchString(pattern, req.Name)
	if matchNameErr != nil || !reqNameMatched {
		err = fmt.Errorf("unexpected input name: %v, [a-zA-Z0-9_-]+.conf pattern expected", req.Name)
		return
	}

	if req.Replace != "" {
		rplNameMatched, matchRplNameErr = regexp.MatchString(pattern, req.Replace)
		if matchRplNameErr != nil || !rplNameMatched {
			err = fmt.Errorf("unexpected input replace name: %v, [a-zA-Z0-9_-]+.conf pattern expected", req.Replace)
			return
		}
	}

	if req.Name == filepath.Base(common.GetKeenTunedConfPath("")) && strings.Contains(req.Info, "[brain]") {
		if service.lock.TaskInfo() != "" {
			err = fmt.Errorf("another task '%v' is running, operation is not supported", service.lock.TaskInfo())
			return
		}

		*result, err = common.UpdateKeentunedConf(req.Info)
		return
	}

	fullName := getFullPath(req.Name)

	parts := strings.Split(fullName, "/")
	if !common.IsPathExist(strings.Join(parts[:len(parts)-1], "/")) {
		os.MkdirAll(strings.Join(parts[:len(parts)-1], "/"), os.ModePerm)
	}

	err = os.WriteFile(fullName, []byte(req.Info), 0755)
	if err != nil {
		return
	}

	if req.Replace != "" && req.Replace != req.Name {
		os.Remove(getFullPath(req.Replace))
	}

	*result = fmt.Sprintf("write file '%v' successfully.", req.Name)
	return
}

func getFullPath(name string) string {
	var fullName string
	if strings.HasPrefix(name, "/") {
		return name
	}

	if strings.Contains(name, "profile/") {
		fullName = fmt.Sprintf("%v/%v", common.Daemon.DumpHome, name)
		return fullName
	}

	fullName = fmt.Sprintf("%v/profile/%v", common.Daemon.DumpHome, name)
	return fullName
}

func handler(w http.ResponseWriter, r *http.Request) {
	// check request method
	var msg string
	if strings.ToUpper(r.Method) != "POST" {
		msg = fmt.Sprintf("request method [%v] is not found", r.Method)
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(msg))
		return
	}

	bytes, err := io.ReadAll(&io.LimitedReader{R: r.Body, N: LimitBytes})
	defer report(r.URL.Path, bytes, err)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"suc": true, "msg": ""}`))
	return
}

func report(url string, value []byte, err error) {
	if err != nil {
		common.Errorf("", "handle %v failed, get value %s, err %v", url, value, err)
		return
	}

	if strings.Contains(url, "benchmark_result") {
		var benchResult struct {
			Suc     bool        `json:"suc"`
			Msg     interface{} `json:"msg"`
			BenchID int         `json:"bench_id"`
		}

		err := json.Unmarshal(value, &benchResult)
		if err != nil {
			fmt.Printf("unmarshal bench id err: %v", err)
			return
		}

		isInnerRequest := common.IsInnerBenchRequests[benchResult.BenchID]
		common.Debugf("", "inner Bench switch value [%v]; benchmark result recieved: %+v", isInnerRequest, string(value))

		if isInnerRequest && benchResult.BenchID > 0 {
			suffix := fmt.Sprint(benchResult.BenchID)
			objPath := dbus.ObjectPath("/com/keentune/BenchmarkResult" + suffix)
			name := fmt.Sprintf("com.keentune.Benchmark%v.MessageReceived%v", suffix, suffix)
			err = m.BenchDusConn.Emit(objPath, name, value)
			if err != nil {
				common.Errorf("", "benchmark dbus conn emit failed, %v", err)
				return
			}
			m.BenchReady[benchResult.BenchID] <- struct{}{}
		}
		return
	}

	if strings.Contains(url, "sensitize_result") && common.IsInnerSensitizeRequest {
		err = m.SensiDbusConn.Emit("/com/keentune/SensitizeResult", "com.keentune.Sensitize.MessageReceived", value)
		if err != nil {
			common.Errorf("", "sensitize dbus conn emit failed, %v", err)
			return
		}

		common.Debugf("", "sensitize result recieved: %+v", string(value))

		m.SensiReady <- struct{}{}
		return
	}
}

func status(w http.ResponseWriter, r *http.Request) {
	// check request method
	var msg string
	if strings.ToUpper(r.Method) != "GET" {
		msg = fmt.Sprintf("request method [%v] is not found", r.Method)
		// log.Error("", msg)
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(msg))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "alive"}`))
	return
}

func command(w http.ResponseWriter, r *http.Request) {
	var result = new(string)
	var err error
	var resp struct {
		Suc bool   `json:"suc"`
		Msg string `json:"msg"`
	}
	defer func() {
		w.WriteHeader(http.StatusOK)
		var errResp, okResp string
		if err != nil {
			resp.Suc = false
			resp.Msg = fmt.Sprint(err)
			errResp = fmt.Sprintf("{\"suc\": false, \"msg\": \"%v\"}", err.Error())
		} else {
			if strings.Contains(*result, "[ERROR]") && !strings.Contains(*result, "[+]") || strings.Contains(*result, "[-]") {
				resp.Suc = false
			} else {
				resp.Suc = true
			}

			resp.Msg = *result
			okResp = fmt.Sprintf("{\"suc\": true, \"msg\": \"%s\"}", *result)
		}

		bytes, err := json.Marshal(resp)
		if err != nil {
			fmt.Println(err)
			switch resp.Suc {
			case true:
				w.Write([]byte(okResp))
			default:
				w.Write([]byte(errResp))
			}
			return
		}

		w.Write(bytes)
		return
	}()

	if strings.ToUpper(r.Method) != "POST" {
		err = fmt.Errorf("request method \"%v\" is not supported", r.Method)
		return
	}

	var cmd string
	cmd, err = getCmd(r.Body)
	if err != nil {
		return
	}

	err = execCmd(cmd, result)
	if err != nil {
		return
	}
}

func execCmd(inputCmd string, result *string) error {
	cmd := exec.Command("/bin/bash", "-c", inputCmd)
	// Create get command output pipeline
	stderr, _ := cmd.StderrPipe()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("can not obtain stdout pipe for command: %s", err)
	}

	if err = cmd.Start(); err != nil {
		return fmt.Errorf("command start err: %v", err)
	}

	bytes, err := io.ReadAll(stdout)
	if err != nil {
		return fmt.Errorf("ReadAll Stdout: %v", err.Error())
	}

	if len(bytes) == 0 {
		bytes, _ = io.ReadAll(stderr)
	}

	if err = cmd.Wait(); err != nil {
		parts := strings.Split(string(bytes), "failed, msg: ")
		if len(parts) > 0 {
			return fmt.Errorf("%s", getMsg(parts[len(parts)-1], inputCmd))
		}

		return fmt.Errorf("%s", getMsg(string(bytes), inputCmd))
	}

	if strings.Contains(string(bytes), "Y(yes)/N(no)") {
		msg := strings.Split(string(bytes), "Y(yes)/N(no)")
		if len(msg) != 2 {
			return fmt.Errorf("get result %v", string(bytes))
		}

		*result = getMsg(msg[1], inputCmd)
		return nil
	}

	*result = getMsg(string(bytes), inputCmd)

	return nil
}

func getMsg(origin, cmd string) string {
	if strings.HasSuffix(cmd, "-h") || strings.Contains(cmd, "jobs") {
		return origin
	}

	// replace color control special chars
	matchStr := "\u001B\\[1;40;3[1-3]m(.*?)\u001B\\[0m"
	pureMSg := origin
	matched, _ := regexp.MatchString(matchStr, pureMSg)
	if matched {
		re := regexp.MustCompile(matchStr)
		pureMSg = re.ReplaceAllString(strings.TrimSpace(origin), "$1")
	}

	// changeLinefeed := strings.ReplaceAll(pureMSg, "\n", "\\n")
	changeTab := strings.ReplaceAll(pureMSg, "\t", " ")
	return strings.ReplaceAll(strings.TrimSuffix(changeTab, "\\n"), "\"", "'")
}

func getCmd(body io.ReadCloser) (string, error) {
	bytes, err := io.ReadAll(&io.LimitedReader{R: body, N: LimitBytes})
	if err != nil {
		return "", err
	}

	var reqInfo struct {
		Cmd string `json:"cmd"`
	}

	err = json.Unmarshal(bytes, &reqInfo)
	if err != nil {
		return "", err
	}

	reqInfo.Cmd = strings.TrimSpace(reqInfo.Cmd)
	match, err := regexp.MatchString(cmdPattern, reqInfo.Cmd)
	if err != nil || !match {
		return "", fmt.Errorf("unexpected or incorrected input command, %v", reqInfo.Cmd)
	}

	if strings.Contains(reqInfo.Cmd, "delete") || strings.Contains(reqInfo.Cmd, "dump") {
		return "echo y|" + reqInfo.Cmd, nil
	}

	return reqInfo.Cmd, nil
}

// TuneCmdResp ...
type TuneCmdResp struct {
	Iteration    int    `json:"iteration"`
	BaseRound    int    `json:"baseline_bench_round"`
	TuningRound  int    `json:"tuning_bench_round"`
	RecheckRound int    `json:"recheck_bench_round"`
	Algo         string `json:"algorithm"`
}

// TrainCmdResp ...
type TrainCmdResp struct {
	Trial int    `json:"trial"`
	Algo  string `json:"algorithm"`
	Data  string `json:"data"`
}

func read(w http.ResponseWriter, r *http.Request) {
	var result = new(string)
	w.Header().Set("content-type", "text/json")
	if strings.ToUpper(r.Method) != "POST" {
		*result = fmt.Sprintf("request method '%v' is not supported", r.Method)
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(*result))
		return
	}

	var err error
	defer func() {
		w.WriteHeader(http.StatusOK)
		if err != nil {
			w.Write([]byte(fmt.Sprintf("{\"suc\": false, \"msg\": \"%v\"}", err.Error())))
			// log.Errorf("", "read operation: %v", err)
			return
		}

		w.Write([]byte(fmt.Sprintf("{\"suc\": true, \"msg\": %s}", *result)))
	}()

	bytes, err := io.ReadAll(&io.LimitedReader{R: r.Body, N: LimitBytes})
	if err != nil {
		return
	}

	var req struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}

	err = json.Unmarshal(bytes, &req)
	if err != nil {
		err = fmt.Errorf("parse request info failed: %v", err)
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	pattern := "^$|^[a-zA-Z0-9_-]+(.conf)?$"
	match, err := regexp.MatchString(pattern, req.Name)
	if err != nil || !match {
		err = fmt.Errorf("unexpected input name: %v, ^$|[a-zA-Z0-9_]+(\\.conf)?$ pattern expected", req.Name)
		return
	}

	switch strings.ToLower(req.Type) {
	case "tuning":
		err = readTuneInfo(req.Name, result)
		return
	case "training":
		err = readTrainInfo(req.Name, result)
		return
	case "param-bench":
		err = readParamAndBenchConf(req.Name, result)
		return
	case "target-group":
		err = readTargetGroup(req.Name, result)
		return
	default:
		err = fmt.Errorf("type '%v' is not supported", req.Type)
		return
	}
}

// readParamAndBenchConf read parameter and benchmark config path from job backup conf
func readParamAndBenchConf(job string, result *string) error {
	params, bench, err := common.GetJobParamConfig(job)
	if err != nil {
		return err
	}
	var resp struct {
		Params string `json:"parameters"`
		Bench  string `json:"benchmark"`
	}

	resp.Params = params
	resp.Bench = bench

	bytes, err := json.Marshal(resp)
	*result = string(bytes)
	return err
}

// readTrainInfo read training rerun info from job records
func readTrainInfo(job string, result *string) error {
	sensiCF := &common.CSVFile{
		File: common.GetDumpPath(common.SensitizeCsv),
	}
	record, err := sensiCF.GetOneRecord(job, common.TrainNameIdx)
	if err != nil {
		return fmt.Errorf("search '%v' err: %v", job, err)
	}

	if len(record) != common.TrainCols {
		return fmt.Errorf("search '%v' record '%v' Incomplete", job, strings.Join(record, ","))
	}

	var resp TrainCmdResp
	resp.Trial, _ = strconv.Atoi(record[common.TrainTrialsIdx])
	resp.Algo = record[common.TrainAlgoIdx]
	resp.Data = record[common.TrainDataIdx]
	bytes, err := json.Marshal(resp)
	if err != nil {
		return err
	}

	*result = string(bytes)
	return nil
}

// readTuneInfo read tuning rerun info from job records and backup conf
func readTuneInfo(job string, result *string) error {
	tuningCF := &common.CSVFile{
		File: common.GetDumpPath(common.TuneCsv),
	}
	records, err := tuningCF.GetOneRecord(job, common.TuneNameIdx)
	if err != nil {
		return fmt.Errorf("'%v' not exists", job)
	}

	if len(records) != common.TuneCols {
		return fmt.Errorf("invalid record '%v': column size %v, expected %v", job, len(records), common.TuneCols)
	}

	var resp = TuneCmdResp{}
	iteration, err := strconv.Atoi(strings.Trim(records[common.TuneRoundIdx], " "))
	if err != nil || iteration <= 0 {
		return fmt.Errorf("'%v' not exists", "iteration")
	}

	resp.Algo = records[common.TuneAlgoIdx]
	resp.Iteration = iteration

	m, err := common.GetRerunConf(records[common.TuneWSPIdx] + "/keentuned.conf")
	if err != nil {
		return err
	}

	resp.BaseRound = m["BaseRound"].(int)
	resp.TuningRound = m["TuningRound"].(int)
	resp.RecheckRound = m["RecheckRound"].(int)

	bytes, err := json.Marshal(resp)
	if err != nil {
		return err
	}

	*result = string(bytes)
	return nil
}

// readTargetGroup  read target group info by grep condition
//  1. grep is empty, represents getting the total group;
//  2. grep is non-empty, e.g.: "cpu_high_load.conf", an active status profile name,
//     represents grep the profile set target group(s).
func readTargetGroup(grepValue string, result *string) error {
	defer func() {
		if len(*result) > 0 {
			*result = fmt.Sprintf("\"%v\"", *result)
		}
	}()

	if grepValue == "" {
		for _, group := range service.target.Groups {
			*result += fmt.Sprintf("[target-group-%v]\\n", group.NO)
			*result += fmt.Sprintf("TARGET_IP = %v\\n", strings.Join(group.IPs, ","))
		}

		return nil
	}

	nameIdx := 0
	groupIdx := 1

	activeCF := &common.CSVFile{
		File: common.GetProfilePath("active.conf"),
	}
	activeGroup := activeCF.GetRecord(grepValue, nameIdx, groupIdx)
	if len(activeGroup) == 0 {
		return fmt.Errorf("No records found")
	}

	actives := strings.Split(activeGroup, " ")
	for _, group := range service.target.Groups {
		for _, info := range actives {
			if strings.Contains(group.GroupName, strings.Trim(info, "group")) {
				*result += fmt.Sprintf("[target-group-%v]\\n", group.NO)
				*result += fmt.Sprintf("TARGET_IP = %v\\n", strings.Join(group.IPs, ","))
				break
			} else {
				for _, ip := range group.IPs {
					if info == ip {
						*result += fmt.Sprintf("[target-group-%v]\\n", group.NO)
						*result += fmt.Sprintf("TARGET_IP = %v\\n", ip)
					}
				}
			}
		}
	}

	if *result == "" {
		return fmt.Errorf("No matched group found")
	}

	return nil
}
