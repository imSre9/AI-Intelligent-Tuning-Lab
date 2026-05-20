// * Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
// * SPDX-License-Identifier: MulanPSL-2.0

package common

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"sync"

	"github.com/go-ini/ini"
)

const (
	KeentunedConfigFile = "/etc/keentune/keentuned/keentuned.conf"
)

const (
	// TargetSectionPrefix ...
	targetSectionPrefix = "target-group"
	benchSectionPrefix  = "bench-group"
)

var Daemon DaemonConfig

var (
	IsInnerBenchRequests    []bool
	IsInnerSensitizeRequest bool

	StopSig = make(chan os.Signal, 1)

	TuningServiceFinish   = make(chan bool, 1)
	TrainingServiceFinish = make(chan bool, 1)
)

const (
	duplicateIPinfo = "\tDuplicate ip '%v' in groups %v and %v!\n"
)

// Context ...
type Context struct {
	DaemonConfig   DaemonConfig   `ini:"-"`
	BrainConfig    BrainConfig    `ini:"-"`
	TarGrpConfig   TarGrpConfig   `ini:"-"`
	BenchGrpConfig BenchGrpConfig `ini:"-"`
}

type DaemonConfig struct {
	Home          string `ini:"KEENTUNED_HOME"`
	IP            string `ini:"-"`
	Port          string `ini:"PORT"`
	HeartbeatTime uint   `ini:"HEARTBEAT_TIME"`
	DumpHome      string `ini:"DUMP_HOME"`
	BaseDump      bool   `ini:"DUMP_BASELINE_CONFIGURATION"`
	ExecDump      bool   `ini:"DUMP_TUNING_CONFIGURATION"`
	BestDump      bool   `ini:"DUMP_BEST_CONFIGURATION"`
	BaselineRound uint   `json:"BASELINE_BENCH_ROUND"`
	TuningRound   uint   `json:"TUNING_BENCH_ROUND"`
	RecheckRound  uint   `json:"RECHECK_BENCH_ROUND"`
	LogFileLvl    string `ini:"LOGFILE_LEVEL"`
	FileName      string `ini:"LOGFILE_NAME"`
	Interval      uint   `ini:"LOGFILE_INTERVAL"`
	BackupCount   uint   `ini:"LOGFILE_BACKUP_COUNT"`
	Version       string `ini:"VERSION_NUM"`
	BackupAll     bool   `ini:"BACKUP_ALL"`
	BenchTimeout  uint   `ini:"BENCHMARK_TIMEOUT"`
	SensTimeout   uint   `ini:"SENSITIZE_TIMEOUT"`
	TargetTimeout uint   `ini:"TARGET_SET_TIMEOUT"`
}

// BrainConfig brain config
type BrainConfig struct {
	IP        string `ini:"BRAIN_IP"`
	Port      string `ini:"BRAIN_PORT"`
	Algorithm string `ini:"AUTO_TUNING_ALGORITHM"`
	Explainer string `ini:"SENSITIZE_ALGORITHM"`
}

// TarGrpConfig target groups config
type TarGrpConfig struct {
	Groups []TargetConfig
}

// TargetConfig target config
type TargetConfig struct {
	GroupName string
	ID        int
	IPs       []string
	Port      string
	ParamConf string
}

/*
The reason for using several redundant structures in both the common and modules packages is that during service startup, the context needs to be loaded. Using a structure to load configuration data at this stage is a preferable choice as it facilitates accessing and retrieving values. At the same time, it ensures the encapsulation of data structures in the modules layer and allows for the extension of private fields in this layer. The approach of importing packages was not used to address this redundancy issue because the context is located in the common package, which should only be called and should not further call other packages to avoid circular dependencies.

Conclusion: It is necessary to analyze and make a decision on whether to maintain the current situation with redundant structures defined in two different packages or sacrifice the encapsulation of the modules layer by extracting the structures to the common package to eliminate the redundancy.
*/
// Knob ...
type Knob struct {
	Domain   string    `json:"domain,omitempty"`
	Name     string    `json:"name,omitempty"`
	Range    []float32 `json:"range,omitempty"`
	Options  []string  `json:"options,omitempty"`
	Sequence []string  `json:"sequence,omitempty"`
	Dtype    string    `json:"dtype"`
	Step     int       `json:"step,omitempty"`
}

// BenchGrpConfig bench group config
type BenchGrpConfig struct {
	SrcIPs    []string
	SrcPort   string
	DestIP    string
	BenchConf string
	Benchmark Benchmark
}

type Benchmark struct {
	Command  string    `json:"benchmark_cmd"`
	FilePath string    `json:"local_script_path"`
	Metrics  []Metrics `json:"items"`
}

type Metrics struct {
	Name     string
	Negative bool
	Weight   float32
	Strict   bool
	Value    float32
}

const (
	customPathName  = "- custom"
	profilePathName = "- profile"
)

const manuallyFixedTips = "Please manually fix %v file issue to ensure better tuning services." + "\ndetail refer to '%v' field '%v'"

// keentune profile list
func (daemon DaemonConfig) ListProfile() (string, string, error) {
	// 1. get total paths and files in dump and home
	dumpDir := filepath.Join(daemon.DumpHome, "profile")
	customPaths, customFiles, err := WalkFuzzyFilePath(dumpDir, ".conf")
	if err != nil {
		return "", "", err
	}

	homeDir := filepath.Join(daemon.Home, "profile")
	homePaths, homeFiles, err := WalkFuzzyFilePath(homeDir, ".conf")
	if err != nil {
		return "", "", err
	}

	totalPaths := append(customPaths, homePaths...)
	totalFiles := append(customFiles, homeFiles...)

	// 2. get repeated files warning info
	fileNameDict := make(map[string][]string)
	for curIdx, name := range totalFiles {
		fileNameDict[name] = append(fileNameDict[name], totalPaths[curIdx])
	}

	var warningInfo string
	for name, paths := range fileNameDict {
		if len(paths) > 1 {
			warningInfo += fmt.Sprintf("\t %v found in %v\n", name, strings.Join(paths, ", "))
		}
	}

	// 3. get profile dir tree for totalFileList
	var profileDict = make(map[string][]string)
	var dirNames, homeDirNames []string

	// list custom profile group file first
	profileDict[customPathName] = customFiles
	dirNames = append(dirNames, customPathName)

	for _, path := range homePaths {
		dirName, fileName := GetPlainNameWithPath(path)
		dirName = fmt.Sprintf("- %v", dirName)
		if len(profileDict[dirName]) == 0 {
			homeDirNames = append(homeDirNames, dirName)
		}

		profileDict[dirName] = append(profileDict[dirName], fileName)
	}

	sort.Strings(homeDirNames)
	// add home dir names after custom dir names
	dirNames = append(dirNames, homeDirNames...)

	var totalFileList [][]string
	for _, name := range dirNames {
		totalFileList = append(totalFileList, profileDict[name])
	}

	// 4. get active profile group file
	activeFileName := GetProfilePath("active.conf")
	activeCF := CSVFile{File: activeFileName}
	records, _ := activeCF.GetAllRecords()
	var activeDict = make(map[string][]string)
	for _, record := range records {
		if len(record) == 3 { // 3 active conf tuple length
			desc := fmt.Sprintf("\t[active]\t%v\ttarget_info: %v", record[0], record[1])
			relativePath := record[2]
			activeDict[record[0]] = []string{
				desc, relativePath,
			}
		}
	}

	// 5. collect profile list
	var fileListInfo string
	for idx, name := range dirNames {
		if name == profilePathName && len(totalFileList[idx]) <= 1 {
			continue
		}

		if name != "" {
			fileListInfo += fmt.Sprintln(name)
		}

		var activeList, availableList string
		for _, value := range totalFileList[idx] {
			if value == "active.conf" || value == "default.conf" {
				continue
			}

			activeInfo, find := activeDict[value]
			dirName := strings.TrimPrefix(name, "- ")
			if find && len(activeInfo) >= 2 && activeInfo[1] == dirName {
				activeList += fmt.Sprintln(ColorString("GREEN", activeInfo[0]))
				continue
			}

			availableList += fmt.Sprintf("\t[available]\t%v\n", value)
		}

		fileListInfo += activeList + availableList
	}

	// 6. report profile list
	if len(fileListInfo) == 0 {
		err = fmt.Errorf("There is no profile configuration file exists, please execute keentune param dump first.")
		return "", warningInfo, err
	}

	return fileListInfo, warningInfo, nil
}

func LoadContext(cfg *ini.File) (Context, error) {
	keentunedSec := cfg.Section("keentuned")

	var cxt Context
	Daemon = DaemonConfig{
		Home:          keentunedSec.Key("KEENTUNED_HOME").MustString("/etc/keentune/keentuned"),
		Port:          keentunedSec.Key("PORT").MustString("9871"),
		HeartbeatTime: keentunedSec.Key("HEARTBEAT_TIME").MustUint(10),
		DumpHome:      keentunedSec.Key("DUMP_HOME").MustString("/var/keentune/keentuned"),
		BaseDump:      keentunedSec.Key("DUMP_BASELINE_CONFIGURATION").MustBool(false),
		ExecDump:      keentunedSec.Key("DUMP_TUNING_CONFIGURATION").MustBool(false),
		BestDump:      keentunedSec.Key("DUMP_BEST_CONFIGURATION").MustBool(true),
		BaselineRound: keentunedSec.Key("BASELINE_BENCH_ROUND").MustUint(1),
		TuningRound:   keentunedSec.Key("TUNING_BENCH_ROUND").MustUint(1),
		RecheckRound:  keentunedSec.Key("RECHECK_BENCH_ROUND").MustUint(1),
		BackupAll:     keentunedSec.Key("BACKUP_ALL").MustBool(false),
		LogFileLvl:    keentunedSec.Key("LOGFILE_LEVEL").MustString("info"),
		FileName:      keentunedSec.Key("LOGFILE_NAME").MustString("keentuned.log"),
		Interval:      keentunedSec.Key("LOGFILE_INTERVAL").MustUint(10),
		BackupCount:   keentunedSec.Key("LOGFILE_BACKUP_COUNT").MustUint(14),
		Version:       keentunedSec.Key("VERSION_NUM").MustString("1.0.1"),
		BenchTimeout:  keentunedSec.Key("BENCHMARK_TIMEOUT").MustUint(10),
		SensTimeout:   keentunedSec.Key("SENSITIZE_TIMEOUT").MustUint(10),
		TargetTimeout: keentunedSec.Key("TARGET_SET_TIMEOUT").MustUint(30),
	}

	cxt.DaemonConfig = Daemon

	// for Anolis23 case, the network maybe not available when start daemon
	realIP, _ := GetExternalIP()
	if realIP == "" {
		realIP = "localhost"
	}

	Daemon.IP = realIP

	brainSec := cfg.Section("brain")
	cxt.BrainConfig = BrainConfig{
		IP:        brainSec.Key("BRAIN_IP").MustString("127.0.0.1"),
		Port:      brainSec.Key("BRAIN_PORT").MustString("9872"),
		Algorithm: brainSec.Key("AUTO_TUNING_ALGORITHM").MustString("random"),
		Explainer: brainSec.Key("SENSITIZE_ALGORITHM").MustString("LASSO"),
	}

	var err error

	cxt.BenchGrpConfig, err = LoadBenchGroup(cfg)
	if err != nil {
		return cxt, err
	}

	cxt.TarGrpConfig, err = LoadTargetGroup(cfg)
	if err != nil {
		return cxt, err
	}

	return cxt, nil
}

func LoadTargetGroup(cfg *ini.File) (TarGrpConfig, error) {
	var (
		sections    []string
		err         error
		targetgroup TarGrpConfig
		allGroupIPs = make(map[string]string)
	)

	sections = cfg.SectionStrings()
	for _, secName := range sections {
		if strings.Contains(secName, targetSectionPrefix) {
			targetSec := cfg.Section(secName)

			var group TargetConfig

			group.GroupName = secName

			group.Port = targetSec.Key("TARGET_PORT").MustString("9873")

			ips := strings.Split(targetSec.Key("TARGET_IP").MustString("localhost"), ",")
			group.IPs, err = CheckIPValidity(ips)

			if err != nil {
				return targetgroup, fmt.Errorf("[%v] %v", secName, err)
			}

			idStr := secName[13:] // trim "target-group-" prefix for id
			id, err := strconv.Atoi(idStr)
			if err != nil {
				return targetgroup, fmt.Errorf("[%v] parse group id err: %v", secName, idStr)
			}

			group.ID = id
			group.ParamConf = targetSec.Key("PARAMETER").MustString("sysctl.json")
			paramFiles := strings.Split(group.ParamConf, ",")

			_, _, err = GetKnobs(paramFiles, id)
			if err != nil {
				tips := fmt.Sprintf(manuallyFixedTips, "parameter", KeentunedConfigFile, "PARAMETER")
				tips = fmt.Sprintf("%v\n%v get knobs from '%v' err %v", tips, WarningFlag, group.ParamConf, err)
				fmt.Printf("%v %v\n", ColorString("yellow", "[Tips]"), tips)
				targetgroup.Groups = append(targetgroup.Groups, group)
				return targetgroup, nil
			}

			if err = checkIPRepeated(secName, group.IPs, allGroupIPs); err != nil {
				return targetgroup, fmt.Errorf("check IP Repeated:\n%v", err)
			}

			targetgroup.Groups = append(targetgroup.Groups, group)
		}
	}

	return targetgroup, nil
}

func LoadBenchGroup(cfg *ini.File) (BenchGrpConfig, error) {
	var (
		benchGroup  BenchGrpConfig
		err         error
		allGroupIPs = make(map[string]string)
	)

	sections := cfg.SectionStrings()
	var benchSecName string
	for _, secName := range sections {
		if strings.Contains(secName, benchSectionPrefix) {
			benchSecName = secName
			break // The current version only supports one bench group
		}
	}

	benchSec := cfg.Section(benchSecName)
	ips := strings.Split(benchSec.Key("BENCH_SRC_IP").MustString("localhost"), ",")
	benchGroup.SrcIPs, err = CheckIPValidity(ips)
	if err != nil {
		return benchGroup, fmt.Errorf("[%v] %v", benchSecName, err)
	}

	IsInnerBenchRequests = make([]bool, len(benchGroup.SrcIPs)*2)

	if err = checkIPRepeated(benchSecName, benchGroup.SrcIPs, allGroupIPs); err != nil {
		return benchGroup, fmt.Errorf("check IP Repeated:\n%v", err)
	}

	benchGroup.SrcPort = benchSec.Key("BENCH_SRC_PORT").MustString("9874")
	benchGroup.DestIP = benchSec.Key("BENCH_DEST_IP").MustString("localhost")
	benchGroup.BenchConf = benchSec.Key("BENCH_CONFIG").MustString("wrk_http_long.json")
	benchGroup.Benchmark, err = GetBenchMark(benchGroup.BenchConf)
	if err != nil {
		tips := fmt.Sprintf(manuallyFixedTips, "benchmark", KeentunedConfigFile, "BENCH_CONFIG")
		tips = fmt.Sprintf("%v\n%v get benchmark from '%v' err %v", tips, WarningFlag, benchGroup.BenchConf, err)
		fmt.Printf("%v %v\n", ColorString("yellow", "[Tips]"), tips)
		return benchGroup, nil
	}

	return benchGroup, nil
}

func checkIPRepeated(groupName string, ips []string, allGroupIPs map[string]string) error {
	var duplicateInfo string
	for _, ip := range ips {
		if ip == "localhost" || ip == "127.0.0.1" {
			localIP := "localhost"
			_, exist := allGroupIPs[localIP]
			if !exist {
				allGroupIPs[localIP] = groupName
				continue
			}

			duplicateInfo += fmt.Sprintf(duplicateIPinfo, ip, allGroupIPs[localIP], groupName)
			continue
		}

		_, exist := allGroupIPs[ip]
		if !exist {
			allGroupIPs[ip] = groupName
			continue
		}

		duplicateInfo += fmt.Sprintf(duplicateIPinfo, ip, allGroupIPs[ip], groupName)
		continue
	}

	if len(duplicateInfo) != 0 {
		return fmt.Errorf(duplicateInfo)
	}

	return nil
}

func GetKnobs(confs []string, groupNo int) ([]Knob, [][3]string, error) {
	if len(confs) == 0 {
		return nil, nil, fmt.Errorf("param file suffix is not json, param name is needed")
	}

	// var domains = make(map[string]string)
	var retRules = make([][3]string, 0)
	var retKnobs = make([]Knob, 0)
	var allDomainDict = make(map[string]Knob) // Dictionary can be used to remove duplicates
	for _, conf := range confs {
		fileName := strings.TrimSpace(conf)
		if fileName == "" {
			return nil, nil, fmt.Errorf("param file suffix is needed")
		}

		if !strings.HasSuffix(fileName, ".json") {
			return nil, nil, fmt.Errorf("param file suffix is not json")
		}

		paramConf := GetParamJsonPath(fileName)
		if paramConf == "" {
			return nil, nil, fmt.Errorf("param file [%v] does not exist", fileName)
		}

		rules, err := readParamFile(paramConf, groupNo, allDomainDict)
		if err != nil {
			return nil, nil, err
		}

		retRules = append(retRules, rules...)
	}

	for _, knob := range allDomainDict {
		retKnobs = append(retKnobs, knob)
	}

	return retKnobs, retRules, nil
}

func readParamFile(fileName string, groupNo int, allDomainDict map[string]Knob) ([][3]string, error) {
	bytes, err := os.ReadFile(fileName)
	if err != nil {
		return nil, fmt.Errorf("read [%v] file:%v\n", fileName, err)
	}

	if len(bytes) == 0 {
		return nil, fmt.Errorf("file is empty")
	}

	var domainDict map[string]interface{}

	err = json.Unmarshal(bytes, &domainDict)
	if err != nil {
		return nil, fmt.Errorf("Unmarshal err: %v, ", err)
	}

	if len(domainDict) == 0 {
		return nil, fmt.Errorf("assert file '%v' is empty", fileName)
	}

	var (
		// rules format rules:[["client_body_timeout@group-1", "send_timeout@group-1", ">="],...]
		rules          = make([][3]string, 0)
		paramNames     = make(map[string]bool)
		paramFmt       = "{\"domain\":{\"param1\":{\"dtype\":\"string\",\"options\":[\"0\",\"1\"]}}}"
		groupSeperator = "@group-"
	)

	for domain, paramMap := range domainDict {
		switch params := paramMap.(type) {
		case map[string]interface{}:
			for name, detail := range params {
				var knob = Knob{}
				err := MaptoStruct(detail, &knob)
				if err != nil {
					return nil, err
				}

				err = checkKnob(knob)
				if err != nil {
					return nil, fmt.Errorf("check %v file: %v", fileName, err)
				}

				paramNames[name] = true

				knob.Domain = domain
				knob.Name = fmt.Sprintf("%v@group-%v", name, groupNo)

				allDomainDict[name] = knob
			}

		case []interface{}:
			err = parseRules(params, &rules)
			if err != nil {
				return nil, err
			}

		default:
			return nil, fmt.Errorf("param type is %v, expect rules array [][3]string or struct like: %v",
				reflect.TypeOf(params),
				paramFmt)
		}
	}

	for idx, rule := range rules {
		for i := 0; i < len(rule)-1; i++ {
			exist := paramNames[rule[i]]
			if !exist {
				return nil, fmt.Errorf("rule name '%v' is not found in param list", rule[i])
			}

			rules[idx][i] = fmt.Sprintf("%s%s%v", rule[i], groupSeperator, groupNo)
		}
	}

	return rules, nil
}

func parseRules(param []interface{}, rules *[][3]string) error {
	for _, originRules := range param {
		rulesArgs, assertOK := originRules.([]interface{})
		if !assertOK {
			return fmt.Errorf("'%v' type %v is not ok, expect array", originRules, reflect.TypeOf(originRules))
		}

		if len(rulesArgs) != 3 {
			return fmt.Errorf("rule '%v' length is %v, expect 3", originRules, len(rulesArgs))
		}

		var rule [3]string
		for idx, ruleArgs := range rulesArgs {
			arg, assertOK := ruleArgs.(string)
			if !assertOK {
				return fmt.Errorf("'%v' rules is not a string", ruleArgs)
			}

			rule[idx] = arg
		}

		*rules = append(*rules, rule)
	}

	return nil
}

func checkKnob(knob Knob) error {
	const (
		dTypeCheckFmt       = "param %v data type must be one of int, float, string or bool. find: %v"
		rangeCompareFmt     = "param %v range[1] must be larger than range[0]"
		rangeSeqOptCheckFmt = "param %v field range, options and sequence, only one of them can exist"
		rangeSeqFmt         = "param %v field range and sequence, only one of them can exist"
		rangeOptFmt         = "param %v field range and options, only one of them can exist"
		seqOptFmt           = "param %v field sequence and options, only one of them can exist"
		stepUnsuportedFmt   = "param %v 'step' field is not supported for data type %v"
	)

	// check data type
	if !isDataTypeOK(knob.Dtype) {
		return fmt.Errorf(dTypeCheckFmt, knob.Name, knob.Dtype)
	}

	// check range length=2
	if len(knob.Range) == 2 {
		low := knob.Range[0]
		high := knob.Range[1]
		if high <= low {
			return fmt.Errorf(rangeCompareFmt, knob.Name)
		}
	}

	if len(knob.Range) == 0 && len(knob.Sequence) == 0 && len(knob.Options) == 0 {
		return fmt.Errorf(rangeSeqOptCheckFmt, knob.Name)
	}

	if len(knob.Range) > 0 && len(knob.Sequence) > 0 {
		return fmt.Errorf(rangeSeqFmt, knob.Name)
	}

	if len(knob.Range) > 0 && len(knob.Options) > 0 {
		return fmt.Errorf(rangeOptFmt, knob.Name)
	}

	if len(knob.Sequence) > 0 && len(knob.Options) > 0 {
		return fmt.Errorf(seqOptFmt, knob.Name)
	}

	if (knob.Dtype == "string" || knob.Dtype == "str") && knob.Step > 0 {
		return fmt.Errorf(stepUnsuportedFmt, knob.Name, knob.Dtype)
	}

	return nil
}

func isDataTypeOK(dtype string) bool {
	switch strings.Trim(strings.ToLower(dtype), " ") {
	case "int":
		return true
	case "float":
		return true
	case "string", "str", "":
		return true
	case "bool":
		return true
	default:
		return false
	}
}

func GetParamJsonPath(fileName string) string {
	if fileName == "" {
		return fileName
	}

	// home dir
	partition := "parameter"
	homePath := assembleFilePath(Daemon.Home, partition, fileName)
	if IsPathExist(homePath) {
		return homePath
	}

	// dump dir
	dumpPath := assembleFilePath(Daemon.DumpHome, partition, fileName)
	if IsPathExist(dumpPath) {
		return dumpPath
	}

	// generate dir
	partition = "parameter/generate"
	generatePath := assembleFilePath(Daemon.DumpHome, partition, fileName)
	if IsPathExist(generatePath) {
		return generatePath
	}

	return ""
}

func GetBenchJsonPath(fileName string) string {
	if fileName == "" {
		return ""
	}

	cleanedFileName := CleanDirTraversal(fileName)
	benchConfPath, err := GetWalkPath(Daemon.Home, cleanedFileName)
	if err != nil {
		return ""
	}

	if IsPathExist(benchConfPath) {
		return benchConfPath
	}

	return ""
}

func assembleFilePath(parent, partition, fileName string) string {
	if fileName == "" {
		return fmt.Sprintf("%s/%s", parent, partition)
	}

	cleanedFileName := CleanDirTraversal(fileName)

	// absolute path
	dirSepCount := strings.Count(strings.TrimSuffix(cleanedFileName, "/"), "/")
	if strings.HasPrefix(cleanedFileName, "/") && dirSepCount > 1 {
		return cleanedFileName
	}

	// relative path or file
	trimmedPath := strings.TrimPrefix(cleanedFileName, fmt.Sprintf("%s/", partition))

	return fmt.Sprintf("%s/%s/%s", parent, partition, trimmedPath)
}

func GetBenchMark(fileName string) (Benchmark, error) {
	var bench Benchmark

	benchFilePath := GetBenchJsonPath(strings.TrimSpace(fileName))

	if benchFilePath == "" {
		return bench, fmt.Errorf("benchmark file name is empty")
	}

	bytes, err := os.ReadFile(benchFilePath)
	if err != nil {
		return bench, fmt.Errorf("read [%v] file:%v", fileName, err)
	}

	if len(bytes) == 0 {
		return bench, fmt.Errorf("%v file is blank", fileName)
	}

	var benchDict map[string][]map[string]interface{}

	err = json.Unmarshal(bytes, &benchDict)
	if err != nil {
		return bench, fmt.Errorf("Unmarshal %v err: %v, ", fileName, err)
	}

	benchmarks := benchDict["benchmark"]
	if len(benchmarks) == 0 {
		return bench, fmt.Errorf("benchmark is empty in %v", fileName)
	}

	var (
		metrics         []Metrics
		zeroWeightCount int
		benchConf       = benchmarks[0]
	)

	cmd, assertOK := benchConf["benchmark_cmd"].(string)
	if !assertOK || cmd == "" {
		return bench, fmt.Errorf("benchmark_cmd not found in %v", fileName)
	}

	scriptPath, assertOK := benchConf["local_script_path"].(string)
	if !assertOK || scriptPath == "" {
		return bench, fmt.Errorf("local_script_path not found in %v", fileName)
	}

	items, assertOK := benchConf["items"].(map[string]interface{})
	if !assertOK || len(items) == 0 {
		return bench, fmt.Errorf("items not found in %v", fileName)
	}

	for name, detail := range items {
		var metric Metrics
		if err := MaptoStruct(detail, &metric); err != nil {
			return Benchmark{}, err
		}

		metric.Name = strings.TrimSpace(name)

		if metric.Weight < 0.0 {
			return bench, fmt.Errorf("benchmark [%v] weight is less than 0.0", name)
		}

		if metric.Weight == 0.0 {
			zeroWeightCount++
		}

		metrics = append(metrics, metric)
	}

	if len(items) == zeroWeightCount {
		return bench, fmt.Errorf("at least one weight must be greater than 0.0")
	}

	bench = Benchmark{
		Command:  cmd,
		FilePath: scriptPath,
		Metrics:  metrics,
	}

	return bench, nil
}

// UpdateKeentunedConf ...
func UpdateKeentunedConf(info string) (string, error) {
	details := strings.Split(info, "\n")
	if len(details) == 0 {
		return "", fmt.Errorf("info is empty")
	}

	var mutex = &sync.RWMutex{}
	mutex.Lock()
	defer mutex.Unlock()

	var result string
	cfg, usrCfg, err := loadCfg(info)
	if err != nil {
		return "", fmt.Errorf("load conf err, %v", err)
	}

	result = setCfg(details, cfg, usrCfg)

	if strings.Contains(info, "-group-") {
		compareCfg(cfg, usrCfg)

		_, err = LoadTargetGroup(cfg)
		if err != nil {
			return "", err
		}

		_, err = LoadBenchGroup(cfg)
		if err != nil {
			return "", err
		}
	}

	err = cfg.SaveTo(KeentunedConfigFile)
	if err != nil {
		return result, err
	}

	if result != "" {
		result = fmt.Sprintf("[Warning] %v", result)
		return result, nil
	}

	result = "keentuned configure save success"

	return result, nil
}

// compareCfg compare with user configuration and delete useless target group from itself
func compareCfg(cfg *ini.File, usrCfg *ini.File) {
	cfgSecNames := cfg.SectionStrings()
	for _, sec := range cfgSecNames {
		// Delete useless group sections before
		if strings.Contains(sec, targetSectionPrefix) {
			userSec, err := usrCfg.GetSection(sec)
			if err != nil || userSec == nil {
				cfg.DeleteSection(sec)
				continue
			}
		}
	}
}

func loadCfg(info string) (*ini.File, *ini.File, error) {
	cfg, err := ini.Load(KeentunedConfigFile)
	if err != nil || cfg == nil {
		return nil, nil, fmt.Errorf("load %s, %v", "keentuned.conf", err)
	}

	tempPath := fmt.Sprintf("%v/temp.conf", Daemon.DumpHome)
	_ = os.WriteFile(tempPath, []byte(info), 0644)
	defer os.Remove(tempPath)
	usrCfg, err := ini.Load(tempPath)
	if err != nil || usrCfg == nil {
		return nil, nil, fmt.Errorf("parse request to conf: %v", err)
	}

	return cfg, usrCfg, nil
}

func setCfg(details []string, cfg *ini.File, usrCfg *ini.File) string {
	var domain, result string
	var benchGroupCount int
	var isNeedRemove bool
	for _, line := range details {
		pureLine := strings.TrimSpace(line)
		if len(pureLine) == 0 {
			continue
		}

		if strings.Contains(pureLine, "[") {
			if isNeedRemove {
				isNeedRemove = false
			}

			domain = strings.Trim(strings.Trim(strings.TrimSpace(line), "]"), "[")
			// Currently, only supported one bench group, redundant will be deleted
			if strings.Contains(domain, benchSectionPrefix) {
				benchGroupCount++
				if benchGroupCount >= 2 {
					result += fmt.Sprintf("[%v] is removed, only one bench group is supported.\n", domain)
					usrCfg.DeleteSection(domain)
					isNeedRemove = true
				}
			}

			continue
		}

		// if isNeedRemove is true, it will be set to false, until the next domain.
		if isNeedRemove {
			continue
		}

		kvs := strings.Split(pureLine, "=")
		if len(kvs) != 2 {
			result += fmt.Sprintln(pureLine)
			continue
		}

		value := strings.TrimSpace(strings.Trim(kvs[1], "\""))
		cfg.Section(domain).Key(strings.TrimSpace(strings.ToUpper(kvs[0]))).SetValue(value)

	}

	return result
}

// GetJobParamConfig ...
func GetJobParamConfig(job string) (string, string, error) {
	jobPath := GetTuningPath(job)
	if !IsPathExist(jobPath) {
		return "", "", fmt.Errorf("job '%v' does not exist", job)
	}

	confFile := fmt.Sprintf("%v/keentuned.conf", jobPath)
	cfg, err := ini.InsensitiveLoad(confFile)
	if err != nil {
		return "", "", err
	}

	var parameterConf string
	var benchSecName string
	sections := cfg.SectionStrings()
	for _, sectionName := range sections {
		if strings.Contains(sectionName, benchSectionPrefix) {
			benchSecName = sectionName
			continue
		}

		if !strings.Contains(sectionName, targetSectionPrefix) {
			continue
		}

		target := cfg.Section(sectionName)
		parameterConf += fmt.Sprintf("%v:", sectionName)
		parameter := target.Key("PARAMETER").MustString("")
		confs := strings.Split(parameter, ",")
		for _, conf := range confs {
			fullPath := GetParamJsonPath(conf)
			parameterConf += fmt.Sprintf(" %v,", fullPath)
		}
		parameterConf = fmt.Sprintf("%v\n", strings.TrimSuffix(parameterConf, ","))
	}

	bench := cfg.Section(benchSecName)
	benchName := bench.Key("BENCH_CONFIG").MustString("wrk_http_long.json")
	benchConf := GetBenchJsonPath(benchName)

	return strings.TrimSuffix(parameterConf, "\n"), benchConf, nil
}

// GetRerunConf get rerun configuration
func GetRerunConf(jobConf string) (map[string]interface{}, error) {
	cfg, err := ini.InsensitiveLoad(jobConf)
	if err != nil {
		return nil, fmt.Errorf("failed to parse %s, %v", jobConf, err)
	}

	var retConf = make(map[string]interface{})
	kd := cfg.Section("keentuned")
	retConf["BaseRound"] = kd.Key("BASELINE_BENCH_ROUND").MustInt()
	retConf["TuningRound"] = kd.Key("TUNING_BENCH_ROUND").MustInt()
	retConf["RecheckRound"] = kd.Key("RECHECK_BENCH_ROUND").MustInt()

	return retConf, nil
}

func GetTargetGroupCount() int {
	var groupCount int
	cfg, err := ini.InsensitiveLoad(KeentunedConfigFile)
	if err != nil {
		return 0
	}

	sections := cfg.SectionStrings()

	for _, secName := range sections {
		if strings.Contains(secName, targetSectionPrefix) {
			groupCount++
		}
	}

	return groupCount
}
