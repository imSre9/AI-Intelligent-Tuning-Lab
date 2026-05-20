// * Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
// * SPDX-License-Identifier: MulanPSL-2.0

package modules

import (
	"fmt"
	"keentuned/common"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	tunedVariableDomain     = "variables"
	tunedMainDomain         = "main"
	tunedIncludeField       = "include"
	tunedBootloaderDomain   = "bootloader"
	sysctlDotThunderxDomain = "sysctl.thunderx"
	vmDotThundersDomain     = "vm.thunderx"
	schedulerDotAmdDomain   = "scheduler.amd"
)

const (
	defDoubleFuncReg       = "\\$\\{f:(.*):\\$\\{f:(.*):(.*):(.*)\\}\\}"
	defFuncWithAssertReg   = "\\$\\{f:(.*):(.*):(.*):(.*)\\}"
	defFuncWithOneArgReg   = "\\$\\{f:(.*):(.*)\\}"
	defFuncWithFourArgsReg = "\\$\\{f:(.*):(.*):(.*):(.*):(.*)\\}"
)

// domain
const (
	myConfDomain = "my_cnf"
)

const (
	myConfCondition  = "8 CPU 32G Memory"
	specArmCondition = "aarch64 and special condition"
	specX86Condition = "x86_64 and special condition"
)

var replacedCondDict = map[string]string{
	myConfDomain:            myConfCondition,
	sysctlDotThunderxDomain: specArmCondition,
	vmDotThundersDomain:     specArmCondition,
	schedulerDotAmdDomain:   specX86Condition,
}

const (
	bootloaderRecommend = "recommend: bootloader is recommended to set manually."
	notSupportRecommend = "it is not supported, skipping."
)

var skipParamDict = map[string]bool{
	"channels":       true,
	"isolated_cores": true,
	"ps_blacklist":   true,
}

const (
	detectENVNotMetFmt = "Settings in [%v] domain only suites for %v Env, please set your parameters refer to %v"
)

var expectedEnvRegx = map[string]string{
	"thunderx_cpuinfo_regex": "CPU part\\s+:\\s+(0x0?516)|(0x0?af)|(0x0?a[0-3])|(0x0?b8)\\b",
	"amd_cpuinfo_regex":      "model name\\s+:.*\\bAMD\\b",
}

const (
	defDetectAllReg    = "#(!|\\?)([0-9A-Za-z_]+)#"
	defMarcoString     = "#!([0-9A-Za-z_]+)#"
	defSpecVariableReg = "#\\?([0-9A-Za-z_]+)#"
	recommendReg       = "^recommend.*"
	conditionReg       = "[|&<>=!∈]"
	defVarReg          = "\\$\\{(.*?)\\}"
)

// A parameter with specific value
type Parameter struct {
	Domain string      `json:"domain,omitempty"`
	Name   string      `json:"name,omitempty"`
	Value  interface{} `json:"value,omitempty"`
	DType  string      `json:"dtype,omitempty"`
}

// Profile A profile with a set of parameter
type Profile struct {
	Parameters     []Parameter
	LocalPath      string
	Recommendation string
	Warning        string
}

type methodReq struct {
	Name string        `json:"method_name"`
	Args []interface{} `json:"method_args"`
}

type methodResp struct {
	Suc    bool   `json:"suc"`
	Result string `json:"res"`
}

type DefaultConfDetail struct {
	Domains []string
	Rules   []map[string]string
	URLs    []string
}

var detectSpecEnvDict = map[string]string{
	"innodb_log_file_size": "cpu_core",
}

var methodResultDict = map[string]map[string]string{
	"cpu_core": innodbLogFileSizeDict,
}

var innodbLogFileSizeDict = map[string]string{
	"2":       "1500M",
	"4":       "2048M",
	"8":       "4096M",
	"16":      "8192M",
	"32":      "10240M",
	"64":      "20480M",
	"default": "2048M",
}

// LoadProfile Load a profile
// parse macro value in this function
func LoadProfile(profilename string) (Profile, error) {
	// 1. replace custom/ (defined user dir name space for UI) to profile/
	var customDir = "custom/"
	if strings.Contains(profilename, customDir) {
		profilename = strings.Replace(profilename, customDir, "profile/", 1)
	}

	profileInfo, err := readProFiletoString(profilename)
	if err != nil {
		return Profile{}, err
	}

	warning, recommendations, profMap, err := parseProfiletoMap(profileInfo, profilename)
	if err != nil {
		return Profile{}, err
	}

	var parameters []Parameter

	for domain, profiles := range profMap {
		// Using a map can overwrite old values and use the latest values
		var params = make(map[string]Parameter)
		// slice can ensure sequential of parameters
		var names []string
		// Name deduplication
		var nameExist = make(map[string]bool)

		for _, param := range profiles {
			if !nameExist[param.Name] {
				nameExist[param.Name] = true
				names = append(names, param.Name)
			}

			param.Domain = domain
			params[param.Name] = param
		}

		for _, name := range names {
			parameters = append(parameters, params[name])
		}
	}

	var recommendation string
	for domain, infos := range recommendations {
		recommendation += fmt.Sprintf("\t[%v]\n%v", domain, strings.Join(infos, ""))
	}

	return Profile{
		Parameters:     parameters,
		Recommendation: recommendation,
		Warning:        warning,
		LocalPath:      profilename,
	}, nil
}

func readProFiletoString(fileName string) (string, error) {
	filePath := common.GetProfilePath(fileName)
	if filePath == "" {
		return "", fmt.Errorf("%v does not exist", fileName)
	}

	paramBytes, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("read file '%v' err: %v", fileName, err)
	}

	if len(paramBytes) == 0 {
		return "", fmt.Errorf("file '%v' is empty", fileName)
	}

	replacedStr := strings.ReplaceAll(string(paramBytes), "：", ":")

	return replacedStr, nil
}

func parseProfiletoMap(replacedStr, fileName string) (string, map[string][]string, map[string][]Parameter, error) {
	var (
		deleteDomain  string
		recommendMap  = make(map[string][]string)
		domainMap     = make(map[string][]Parameter)
		includeMap    = make(map[string][]Parameter)
		currentDomain string
		warning       string
	)

	for _, line := range strings.Split(replacedStr, "\n") {
		pureLine := strings.TrimSpace(replaceEqualSign(line))
		if len(pureLine) == 0 {
			continue
		}

		// skip comments
		if strings.HasPrefix(pureLine, "#") {
			continue
		}

		// get currentDomain
		if strings.HasPrefix(pureLine, "[") && strings.HasSuffix(pureLine, "]") {
			currentDomain = strings.TrimSpace(strings.Trim(strings.Trim(pureLine, "["), "]"))
			continue
		}

		// get inherited include profile
		if currentDomain == tunedMainDomain {
			if !strings.Contains(pureLine, tunedIncludeField) {
				continue
			}

			pairs := strings.Split(pureLine, ":")
			if len(pairs) != 2 {
				continue
			}

			includeFile := fmt.Sprintf("%v.conf", strings.TrimSuffix(strings.TrimSpace(pairs[1]), ".conf"))
			includeInfo, err := readProFiletoString(includeFile)
			if err != nil {
				warning += fmt.Sprintf("Read include file '%v' failed %v", pairs[1], common.MultiSeparator)
				continue
			}

			_, _, includeMap, err = parseProfiletoMap(includeInfo, includeFile)
			if err != nil {
				return warning, nil, nil, err
			}
			continue
		}

		// skip deleted domain fields
		if currentDomain == deleteDomain {
			continue
		}

		// clear deleteDomain, until a new domain appears
		if len(deleteDomain) > 0 {
			deleteDomain = ""
		}

		// skip bootloader domain used for recommendation
		if currentDomain == tunedBootloaderDomain {
			if len(recommendMap[tunedBootloaderDomain]) == 0 {
				recommendMap[tunedBootloaderDomain] = append(recommendMap[tunedBootloaderDomain], fmt.Sprintf("\t\t%v\n", bootloaderRecommend))
			}

			continue
		}

		recommend, param, err := readLine(pureLine)
		if len(recommend) != 0 {
			recommendMap[currentDomain] = append(recommendMap[currentDomain], recommend)
			continue
		}

		if err != nil {
			warning += fmt.Sprintf("content '%v' abnormal%v", pureLine, common.MultiSeparator)
			continue
		}

		// when condition is empty, param maybe null
		if param.Name == "" {
			continue
		}

		domainMap[currentDomain] = append(domainMap[currentDomain], param)
	}

	// merge origin profle and inclued profile by map
	if len(includeMap) > 0 {
		var mergedMap = make(map[string][]Parameter)
		for domainName, params := range includeMap {
			mergedMap[domainName] = append(mergedMap[domainName], params...)
		}

		for domainName, params := range domainMap {
			mergedMap[domainName] = append(mergedMap[domainName], params...)
		}

		return warning, recommendMap, mergedMap, nil
	}

	return warning, recommendMap, domainMap, nil
}

func matchString(pattern, s string) bool {
	res, err := regexp.MatchString(pattern, s)
	if err != nil {
		return false
	}

	return res
}

func readLine(line string) (string, Parameter, error) {
	paramSlice := strings.Split(line, ":")
	partLen := len(paramSlice)
	switch {
	case partLen <= 1:
		return "", Parameter{}, fmt.Errorf("param %v length %v is invalid, required: 2", paramSlice, len(paramSlice))
	case partLen == 2:
		return getParam(paramSlice)
	default:
		newSlice := []string{paramSlice[0]}
		newSlice = append(newSlice, strings.Join(paramSlice[1:], ":"))
		return getParam(newSlice)
	}
}

func getParam(paramSlice []string) (string, Parameter, error) {
	paramName := strings.TrimSpace(paramSlice[0])
	valueStr := strings.ReplaceAll(strings.TrimSpace(paramSlice[1]), "\"", "")

	// this is recommendation only
	recommend, skip := isRecommend(valueStr, paramName)
	if skip {
		return recommend, Parameter{}, nil
	}

	param := createParameter(valueStr, paramName)
	return "", param, nil
}

func createParameter(valueStr string, paramName string) Parameter {
	var param Parameter
	// remove inline comment
	var rmCommentVal string
	if strings.Index(valueStr, "#") > 0 {
		rmCommentVal = strings.TrimSpace(strings.Split(valueStr, "#")[0])
	} else {
		rmCommentVal = valueStr
	}

	value, err := strconv.ParseInt(rmCommentVal, 10, 64)
	if err != nil {
		param.DType = "string"
		param.Value = valueStr
		param.Name = paramName

		return param
	}

	param.DType = "int"
	param.Value = value
	param.Name = paramName

	return param
}

func isRecommend(valueStr string, paramName string) (string, bool) {
	var recommend string

	if skipParamDict[paramName] {
		recommend = fmt.Sprintf("\t\t%v: %v\n", paramName, notSupportRecommend)
		return recommend, true
	}

	matched, _ := regexp.MatchString(recommendReg, strings.ToLower(valueStr))
	if matched {
		forceWrapLine := strings.Replace(valueStr, ". Please", ".\n\t\t\tPlease", 1)
		recommend = fmt.Sprintf("\t\t%v: %v\n", paramName, strings.TrimPrefix(forceWrapLine, "recommend:"))
		return recommend, true
	}

	return "", false
}

func replaceEqualSign(origin string) string {
	equalIdx := strings.Index(origin, "=")
	colonIdx := strings.Index(origin, ":")
	// First, '=' exists; if ':' not exist or '=' before ':', replace '=' by ':'
	if equalIdx > 0 && (colonIdx < 0 || equalIdx < colonIdx) {
		return strings.Replace(origin, "=", ":", 1)
	}

	return origin
}

// keentune profile delete
func (profile Profile) DeleteProfile() error {
	return os.Remove(profile.LocalPath)
}

// keentune profile info
func (profile Profile) PrintProfile() (string, error) {
	profilePath := common.GetProfilePath(profile.LocalPath)
	if profilePath == "" {
		return "", fmt.Errorf("%v not found", profile.LocalPath)
	}

	info, err := os.ReadFile(profilePath)

	return string(info), err
}

// keentune profile generate
func (profile Profile) DumpKnobs(output string) error {
	knobs := []Knob{}
	err := common.ConvertoDest(profile.Parameters, &knobs)
	if err != nil {
		return err
	}

	generatePath := common.GetDumpPath("parameter/generate")
	if !common.IsPathExist(generatePath) {
		err := os.MkdirAll(generatePath, 0755)
		if err != nil {
			return fmt.Errorf("create directory '%v' err:%v", generatePath, err)
		}
	}

	_, knobDict := ChangeKnobstoMap(knobs, true)

	return common.Dump2File(generatePath, output, knobDict)
}

func LoadDefaultProfile(defaultConf string) (DefaultConfDetail, error) {
	confBytes, err := os.ReadFile(defaultConf)
	if err != nil {
		return DefaultConfDetail{}, fmt.Errorf("read default conf file err:%v", err)
	}

	if len(confBytes) == 0 {
		return DefaultConfDetail{}, fmt.Errorf("file '%v' is empty", defaultConf)
	}

	var (
		rules   []map[string]string
		domains []string
		urls    []string
		urlDict = make(map[string]struct{})

		rule        = make(map[string]string)
		curDomain   string
		domainCount int
	)

	lines := strings.Split(string(confBytes), "\n")

	for _, line := range lines {
		pureLine := strings.TrimSpace(line)
		if strings.HasPrefix(pureLine, "#") || len(pureLine) == 0 {
			continue
		}

		if strings.Contains(pureLine, "[") && strings.Contains(pureLine, "]") {
			domainCount++
			// append last domain to retConfInfo before new domain
			if curDomain != "" {
				rules = append(rules, rule)
			}

			curDomain = strings.TrimSpace(strings.Trim(strings.Trim(pureLine, "["), "]"))
			rule = make(map[string]string)
			domains = append(domains, curDomain)
			continue
		}

		if strings.Contains(pureLine, "=") {
			parts := strings.Split(pureLine, "=")
			if len(parts) != 2 {
				continue
			}

			// add url by parts[0]
			urlDict[parts[0]] = struct{}{}

			rule[parts[0]] = parts[1]
		}

	}

	// the last domain should be appended, perhaps the last domain matchedRules is empty
	if domainCount-1 == len(rules) {
		rules = append(rules, rule)
	}

	for k := range urlDict {
		urls = append(urls, k)
	}

	if len(domains) != len(rules) {
		return DefaultConfDetail{}, fmt.Errorf("domain len '%v' not equal to its match rules len '%v'", len(domains), len(rules))
	}

	sort.Strings(urls)

	return DefaultConfDetail{
		Domains: domains,
		Rules:   rules,
		URLs:    urls,
	}, nil
}
