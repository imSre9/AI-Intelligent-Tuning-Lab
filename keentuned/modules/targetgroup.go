// * Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
// * SPDX-License-Identifier: MulanPSL-2.0

package modules

import (
	"fmt"
	"keentuned/common"
	"os"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	firstIndent  = "    "
	secondIndent = "\t"
	thirdIndent  = "\t   "
	fourthIndent = "\t\t"
)

const (
	domainFile   = "rollbackDomain.json"
	targetPrefix = "target-group"
)

type targetYml struct {
	IP        string   `yaml:"ip"`
	Available bool     `yaml:"available"`
	Knobs     []string `yaml:"knobs"`
	Domain    []string `yaml:"domain"`
}

// parameter config for tuning
type Knob struct {
	Domain       string      `json:"domain,omitempty"`
	Name         string      `json:"name,omitempty"`
	Range        []float32   `json:"range,omitempty"`
	Options      []string    `json:"options,omitempty"`
	Sequence     []string    `json:"sequence,omitempty"`
	Dtype        string      `json:"dtype"`
	Step         int         `json:"step,omitempty"`
	Message      string      `json:"msg,omitempty"`
	InitialValue interface{} `json:"base,omitempty"`
	Value        interface{} `json:"value,omitempty"`
}

type TargetGroups struct {
	Groups        []TargetGroup
	IPMap         map[int]string
	HeartbeatTime int
	Knob          []Knob
	Rules         [][3]string
	Domains       map[string][]string
}

type TargetGroup struct {
	GroupName string
	IPs       []string
	Port      string
	NO        int
	Conf      []string
}

type targetAVLResponse struct {
	Feature detail `json:"feature"`
	Domain  detail `json:"domain"`
}

type detail struct {
	Active    []string `json:"actived"`
	Available []string `json:"available"`
}

// configRes configure result
type configRes struct {
	Detail map[string]ParamResult `json:"detail"`
	Suc    bool                   `json:"suc"`
	Msg    string                 `json:"msg"`
}

type SetConfigRes struct {
	Detail map[string]SettedDetail `json:"detail"`
	Suc    bool                    `json:"suc"`
	Skip   bool                    `json:"skip"`
	Msg    string                  `json:"msg"`
}

type SettedDetail struct {
	Suc  bool        `json:"suc"`
	Skip bool        `json:"skip"`
	Msg  interface{} `json:"msg"`
}

type ParamResult struct {
	Value interface{} `json:"value"`
	Msg   string      `json:"msg"`
	Suc   bool        `json:"suc"`
}

// Connect, Try to connect each target in target group
func (target *TargetGroups) Connect(safeCh *SafeChan) error {
	// try to connect each target in target group
	err := safeCh.CheckStopped()
	if err != nil {
		return fmt.Errorf("connect target, %v", err)
	}

	err = target.CheckAlive()
	if err != nil {
		return fmt.Errorf("check target alive failed, %v", err)
	}

	// check target group heartbeat
	go func(target *TargetGroups) {
		common.Debugf("", "target heartbeat checking time %v...\n", time.Duration(target.HeartbeatTime)*time.Second)
		t := time.NewTicker(time.Duration(target.HeartbeatTime) * time.Second)
		reTry := 3
		count := 0
		defer t.Stop()
		for {
			select {
			case <-t.C:
				err := target.CheckAlive()
				if err != nil {
					count++
				}

				if count >= reTry {
					common.Debugln("", "target heartbeat checking failed")
					return
				}
			case _, ok := <-safeCh.C:
				if !ok {
					common.Debugln("", "targets safe quit")
					return
				}
			case <-common.TuningServiceFinish:
				common.Debugln("", "targets service active finish")
				safeCh.SafeStop()
				return
			}
		}
	}(target)

	return nil
}

// ChangeKnobstoMap change knobs to map uesed for request /configure
func ChangeKnobstoMap(knobs []Knob, withValue bool) ([]string, map[string]interface{}) {
	var knobMap = map[string][]map[string]interface{}{}
	var domainMap = map[string]interface{}{}
	// change knobs to map slice by domain
	for _, knob := range knobs {
		nameParts := strings.Split(knob.Name, "@")
		if len(nameParts) >= 1 {
			name := nameParts[0]
			var info = map[string]interface{}{}
			if withValue {
				info["value"] = knob.Value
				info["dtype"] = knob.Dtype
			} else {
				info["dtype"] = knob.Dtype
			}

			param := map[string]interface{}{
				name: info,
			}

			knobMap[knob.Domain] = append(knobMap[knob.Domain], param)
		}
	}

	var domains []string

	// merge map slice to map
	for domain, params := range knobMap {
		var destMap = make(map[string]interface{})
		for _, param := range params {
			for name, info := range param {
				destMap[name] = info
			}
		}

		domainMap[domain] = destMap
		domains = append(domains, domain)
	}

	return domains, domainMap
}

// UpdateKnobValue update knob value according to configure result
func UpdateKnobValue(knobs []Knob, configResult map[string]configRes) ([]Knob, string) {
	var failedMsg string

	for i := range knobs {
		domain := knobs[i].Domain
		nameParts := strings.Split(knobs[i].Name, "@")

		if len(nameParts) >= 1 {
			name := nameParts[0]
			suc := configResult[domain].Detail[name].Suc
			value := configResult[domain].Detail[name].Value

			if !suc {
				msg := configResult[domain].Detail[name].Msg
				failedMsg += fmt.Sprintf("configure '%v' for %v: %v\n", domain, name, msg)
				continue
			}

			if value != nil {
				knobs[i].InitialValue = value
			}
		}

	}

	return knobs, failedMsg
}

// SetProfile keentune profile set
/*
set request:
{
	"data": {
		"sysctl": {
			"vm.zone_reclaim_mode": {
				"dtype": "string",
				"value": "0"
			}
		}
	},
	"readonly": false
}

set response:
{
	"sysctl": {
		"detail": {
			"fs.aio-max-nr": {
				"suc": true,
				"skip": false,
				"msg": 3686400
			}
		},
		"suc": true,
		"skip": false,
		"msg": ""
	}
}
*/
func (target *TargetGroups) SetProfile(profiles []Profile) (map[string][]string, common.ProfileSetResp, error) {
	if len(profiles) != len(target.Groups) {
		return nil, common.ProfileSetResp{}, fmt.Errorf("setted profiles does not match the count of groups, get %v, expected %v", len(profiles), len(target.Groups))
	}

	var wg sync.WaitGroup
	var settedResult = make([]common.ProfileSetResp, len(target.Groups))
	var err error

	var (
		recommendMap = make(map[string]struct{})
		warningInfo  = make(map[string]struct{})
		groupDomains = make(map[string][]string)
	)

	for idx, profile := range profiles {
		if len(profile.Parameters) == 0 {
			if profile.LocalPath == "" {
				continue
			}

			profile, err = LoadProfile(profile.LocalPath)
			if err != nil {
				return groupDomains, common.ProfileSetResp{}, err
			}
		}

		recommendMap[profile.Recommendation] = struct{}{}
		warningInfo[profile.Warning] = struct{}{}

		knobs := []Knob{}
		err := common.ConvertoDest(profile.Parameters, &knobs)
		if err != nil {
			return groupDomains, common.ProfileSetResp{}, err
		}

		groupKey := fmt.Sprintf("target-group%v", target.Groups[idx].NO)
		domains, body := ChangeKnobstoMap(knobs, true)
		groupDomains[groupKey] = domains

		// one profile to one group, get group by idx
		port := target.Groups[idx].Port

		// get the matched group by idx
		for _, ip := range target.Groups[idx].IPs {
			wg.Add(1)

			go func(grpIdx int, wg *sync.WaitGroup, ip, port string) {
				defer wg.Done()
				url := fmt.Sprintf("%s:%s/configure", ip, port)
				req := common.Requester{
					Method: "POST",
					Body: map[string]interface{}{
						"data":     body,
						"readonly": false,
					},
					URL: url,
				}

				var resp = map[string]SetConfigRes{}

				err := common.RemoteCall(req, &resp)
				if err != nil {
					settedResult[grpIdx].Error += fmt.Sprintf("%vnode %v set failed: %v\n", secondIndent, ip, err)
					return
				}

				var setResult string
				var totalSucCount int
				for domain, result := range resp {
					setResult += fmt.Sprintf("%v[%v] ", thirdIndent, domain)

					if !result.Suc {
						setResult += fmt.Sprintf("%s: %v\n", common.ErrFlag, result.Msg)
						continue
					}

					if result.Skip {
						setResult += fmt.Sprintf("%v, %v\n", result.Msg, common.ColorString("yellow", "skipped"))
						continue
					}

					var sucCount int
					var warningInfo, failedInfo []string

					for name, info := range result.Detail {
						if info.Suc && !info.Skip {
							sucCount++
							totalSucCount++
							continue
						}

						msg := strings.ReplaceAll(fmt.Sprint(info.Msg), "\n", ". ")
						if !strings.Contains(msg, fmt.Sprintf("%s:%s", domain, name)) {
							msg = fmt.Sprintf("%s: %v", name, msg)
						}

						if !info.Suc && !info.Skip {
							failedInfo = append(failedInfo, fmt.Sprintf("%v%v %v", fourthIndent, common.ErrFlag, msg))
							continue
						}

						warningInfo = append(warningInfo, fmt.Sprintf("%v%v %v", fourthIndent, common.WarningFlag, msg))
					}

					skipCount, failedCount := len(warningInfo), len(failedInfo)
					skipped := common.ColorString("yellow", "skipped")
					success := common.ColorString("green", "success")
					failed := common.ColorString("red", "failed")
					oneMsg := fmt.Sprintf("%v %v, %v %v, %v %v", sucCount, success, failedCount, failed, skipCount, skipped)

					if skipCount == 0 && failedCount == 0 {
						oneMsg += "\n"
					}

					if failedCount > 0 {
						oneMsg += fmt.Sprintf("\n%v\n", strings.Join(failedInfo, "\n"))
					}

					if skipCount > 0 {
						oneMsg += fmt.Sprintf("\n%v\n", strings.Join(warningInfo, "\n"))
					}

					setResult += oneMsg
				}

				if totalSucCount == 0 {
					settedResult[grpIdx].Error += fmt.Sprintf("%vnode %v set failed, details:\n%v", secondIndent, ip, setResult)
					return
				}

				settedResult[grpIdx].Info += fmt.Sprintf("%vnode %v set result:\n%v", secondIndent, ip, setResult)

			}(idx, &wg, ip, port)
		}
	}

	wg.Wait()

	var errMsg string
	var recommendation string

	var info string

	var warning string
	for key := range warningInfo {
		if strings.TrimSpace(key) != "" {
			warning += fmt.Sprintf("%v\t%v\n", common.WarningFlag, key)
		}
	}

	for key := range recommendMap {
		recommendation += fmt.Sprintf("\t%v\n", key)
	}

	for idx, result := range settedResult {
		fileName := path.Base(profiles[idx].LocalPath)
		if result.Error != "" {
			errMsg += fmt.Sprintf("%vgroup %v set profile: %v\n%v", firstIndent,
				idx+1, fileName, result.Error)
		}

		if result.Info != "" {
			info += fmt.Sprintf("%vgroup %v set profile: %v\n%v", firstIndent,
				idx+1, fileName, result.Info)
		}
	}

	retResp := common.ProfileSetResp{
		Warning:        warning,
		Recommendation: recommendation,
		Info:           strings.TrimSuffix(info, "\n"),
	}

	if errMsg != "" {
		_ = target.Rollback()
		return groupDomains, retResp, fmt.Errorf(errMsg)
	}

	return groupDomains, retResp, nil
}

/*
get request:
{
	"data": {
		"sysctl": {
			"vm.zone_reclaim_mode": {
				"dtype": "string"
			}
		}
	},
	"readonly": true
}

get response:
{
	"sysctl": {
		"detail": {
			"vm.zone_reclaim_mode": {
				"suc": true,
				"value": "0",
				"msg": ""
			}
		},
		"suc": true,
		"msg": ""
	}
}

*/
// ReadConfigure read configure of target environment
func (target *TargetGroups) ReadConfigure() error {
	var wg sync.WaitGroup
	var responses = make([][]Knob, len(target.Groups))
	var failedMsgs = make([]string, len(target.IPMap))
	var ipIndx int
	var totalKnobs []Knob
	var totalRules = make([][3]string, 0)
	var groupDomains = make(map[string][]string)
	for grpIdx, grp := range target.Groups {
		originKnobs, rules, err := common.GetKnobs(grp.Conf, grp.NO)
		if err != nil {
			return err
		}

		totalRules = append(totalRules, rules...)

		// Resolve circular dependency issue when converting Knob structures across different packages
		var groupKnobs []Knob
		for _, origin := range originKnobs {
			var newKnob Knob
			err = common.ConvertoDest(origin, &newKnob)
			if err != nil {
				return err
			}

			groupKnobs = append(groupKnobs, newKnob)
		}

		grpKey := fmt.Sprintf("target-group%v", grp.NO)
		domains, data := ChangeKnobstoMap(groupKnobs, false)
		groupDomains[grpKey] = domains

		req := common.Requester{
			Method: "post",
			Body: map[string]interface{}{
				"data":     data,
				"readonly": true,
			},
		}

		for i := range grp.IPs {
			wg.Add(1)
			ipIndx++

			req.URL = fmt.Sprintf("%s:%s/configure", grp.IPs[i], grp.Port)

			go func(idx, totalIdx, grpIdx int, ip string, req common.Requester, wg *sync.WaitGroup) {
				defer func() {
					if err := recover(); err != nil {
						common.Errorf("", "readConfigure panic: %v", err)
					}
				}()

				defer wg.Done()
				var resp = map[string]configRes{}

				err := common.RemoteCall(req, &resp)
				if err != nil {
					failedMsgs[totalIdx-1] = fmt.Sprintf("configure %v : %v\n", ip, err)
					return
				}

				if idx == 0 {
					knobs, failedMsg := UpdateKnobValue(groupKnobs, resp)
					if failedMsg != "" {
						failedMsgs[totalIdx-1] = failedMsg
						return
					}

					responses[grpIdx] = knobs
				}

			}(i, ipIndx, grpIdx, grp.IPs[i], req, &wg)
		}

	}

	wg.Wait()

	var errMsg string

	for _, failedMsg := range failedMsgs {
		if failedMsg != "" {
			errMsg += failedMsg
		}
	}

	if errMsg != "" {
		return fmt.Errorf(errMsg)
	}

	for idx := range responses {
		totalKnobs = append(totalKnobs, responses[idx]...)
	}

	target.Knob = totalKnobs
	target.Rules = totalRules
	target.Domains = groupDomains

	return nil
}

// keentune profile rollback
// keentune param rollback
// keentune rollback

/*
		{
	    "suc": true,
	    "res": null
		}
*/
func (target *TargetGroups) Rollback() error {
	req := common.Requester{
		URL:    "/rollback",
		Method: "GET",
		Body:   nil,
	}

	type rollbacResp struct {
		Suc bool                   `json:"suc"`
		Res map[string]interface{} `json:"res"`
	}
	var resp = rollbacResp{}
	results, err := target.request(req, &resp)
	if err != nil {
		return err
	}

	var errMsg string

	for idx, result := range results {
		info, ok := result.(*rollbacResp)
		if !ok {
			errMsg += fmt.Sprintf("rollback response assert failed, get %v", result)
			continue
		}

		if !info.Suc {
			var res string
			for _, value := range info.Res {
				res += fmt.Sprintf("\t%v\n", value)
			}
			errMsg += fmt.Sprintf("node %v rollback failed\n%v", target.IPMap[idx+1], res)
			continue
		}

	}

	if errMsg != "" {
		return fmt.Errorf(errMsg)
	}

	return nil
}

func (target *TargetGroups) request(req common.Requester, resp interface{}) ([]interface{}, error) {
	var idx int
	var retResp = make([]interface{}, len(target.IPMap))
	var errMsgs = make([]string, len(target.IPMap))
	var wg sync.WaitGroup
	for _, target := range target.Groups {
		for i := range target.IPs {
			wg.Add(1)
			go func(idx, totalIdx int, target TargetGroup, req common.Requester, resp interface{}, wg *sync.WaitGroup) {
				defer wg.Done()
				ip := target.IPs[idx]
				uri := req.URL
				req.URL = ip + ":" + target.Port + uri
				err := common.RemoteCall(req, resp)
				if err != nil {
					errMsgs[totalIdx] = fmt.Sprintf("target group %v node %v remote call %v error %v", target.NO, ip, uri, err)
					return
				}

				retResp[totalIdx] = resp
			}(i, idx, target, req, resp, &wg)

			idx++
		}
	}

	wg.Wait()

	var retMsg string

	for i := range errMsgs {
		if errMsgs[i] != "" {
			retMsg += errMsgs[i] + "\n"
		}
	}

	if retMsg != "" {
		return nil, fmt.Errorf(retMsg)
	}

	return retResp, nil
}

func (target *TargetGroups) CheckAlive() error {
	req := common.Requester{
		URL:    "/status",
		Method: "GET",
		Body:   nil,
	}

	var resp = common.StatusResp{}

	results, err := target.request(req, &resp)
	if err != nil {
		return err
	}

	var notAliveInfo string

	for idx, result := range results {
		detail, ok := result.(*common.StatusResp)

		if !ok || detail.Status != "alive" {
			notAliveInfo += fmt.Sprintf("target '%s' is not alive\n", target.IPMap[idx+1])
		}
	}

	if notAliveInfo != "" {
		return fmt.Errorf(notAliveInfo)
	}

	return nil
}

func (target *TargetGroups) ShowStart() (string, []string) {
	var (
		req = common.Requester{
			URL:    "/status",
			Method: "GET",
			Body:   nil,
		}

		resp = common.StatusResp{}

		warningMsgs []string
		okInfo      string
	)

	for _, target := range target.Groups {
		var okIPs []string
		for _, ip := range target.IPs {
			uri := req.URL
			req.URL = ip + ":" + target.Port + uri
			err := common.RemoteCall(req, &resp)
			if err != nil {
				warning := fmt.Sprintf("target-group[%v] offline: %v\n", target.NO, ip)
				warningMsgs = append(warningMsgs, warning)
				continue
			}
			okIPs = append(okIPs, ip)
		}

		if len(okIPs) > 0 {
			okInfo += fmt.Sprintf("target-group[%v]: %v\n", target.NO, strings.Join(okIPs, ", "))
		}
	}

	return okInfo, warningMsgs
}

func (target *TargetGroups) Terminate() error {
	req := common.Requester{
		URL:    "/terminate",
		Method: "GET",
		Body:   nil,
	}

	var resp = common.GeneralResp{}

	results, err := target.request(req, &resp)
	if err != nil {
		return err
	}

	var errMsg string

	for i := range results {
		res, ok := results[i].(*common.GeneralResp)

		if !ok || !res.Suc {
			errMsg += res.Msg + "\n"
		}
	}

	if errMsg != "" {
		return fmt.Errorf(errMsg)
	}

	return nil
}

func (target *TargetGroups) UpdateActiveFile(profilenames []string) error {
	var (
		fileSettedInfo = fmt.Sprintln("name,group_info,path")
		activeInfo     = make(map[string][]string)
		activePath     = make(map[string]string)
		activeFile     = common.GetProfilePath("active.conf")
	)

	for groupIndex := range target.Groups {
		fileName := strings.Replace(profilenames[groupIndex], "custom/", "profile/", 1)
		profilePath := common.GetProfilePath(fileName)
		if profilePath != "" {
			path, fileName := common.GetPlainNameWithPath(profilePath)
			activeInfo[fileName] = append(activeInfo[fileName], fmt.Sprintf("group%v", target.Groups[groupIndex].NO))

			if path == "profile" {
				activePath[fileName] = "custom"
			} else {
				activePath[fileName] = path
			}
		}
	}

	// example: cpu_high_load.conf,group1,basic
	for name, info := range activeInfo {
		fileSettedInfo += fmt.Sprintf("%s,%s,%s\n", name, strings.Join(info, " "), activePath[name])
	}

	if err := os.WriteFile(activeFile, []byte(fileSettedInfo), os.ModePerm); err != nil {
		return err
	}

	return nil
}

func (target *TargetGroups) UpdateDefaultActive(fileName string) error {
	var (
		header     = []string{"name", "group_info", "path"}
		activeFile = common.GetProfilePath("active.conf")

		// get real path, replace "custom/" to "profiles/" for UI
		profilePath    = common.GetProfilePath(strings.Replace(fileName, "custom/", "profile/", 1))
		dir, plainName = common.GetPlainNameWithPath(profilePath)
		ip             = target.Groups[0].IPs[0]

		err error
	)

	// save profile dir by custom to active.conf
	if dir == "profile" {
		dir = "custom"
	}

	record := []string{plainName, ip, dir}

	cf := &common.CSVFile{
		File: activeFile,
	}

	records, _ := cf.GetAllRecords()

	switch len(records) {
	case 0:
		err = cf.CreatCSV(header)
		if err != nil {
			return err
		}

		return cf.Insert(record, false)
	case 1:
		return cf.Insert(record, false)
	default:
		nameIdx := 0
		ipIdx := 1
		dirIdx := 2

		for _, record := range records {
			if len(record) == 0 {
				continue
			}

			if record[nameIdx] == plainName {
				if record[dirIdx] == dir {
					info := map[int]string{
						0: plainName,
						1: fmt.Sprintf("%s %s", record[ipIdx], ip),
					}

					return cf.UpdateRow(info)
				}

				return cf.Insert(record, false)
			}
		}

		return cf.Insert(record, false)
	}
}

func (target *TargetGroups) GetAvailable(wg *sync.WaitGroup, yml map[string]interface{}, retInfo *string) {
	defer wg.Done()

	req := common.Requester{
		URL:    "/available",
		Method: "GET",
		Body:   nil,
	}

	var resp = targetAVLResponse{}

	results, err := target.request(req, &resp)
	if err != nil {
		results = make([]interface{}, len(target.IPMap))
	}

	var targetResults = make([][]targetYml, len(target.Groups))
	var ipIdxDict = map[string]int{}

	for idx, ip := range target.IPMap { // idx larger than 0
		ipIdxDict[ip] = idx - 1
	}

	var targetCount = len(target.IPMap)
	for grpId, group := range target.Groups {
		for _, ip := range group.IPs {
			resID := ipIdxDict[ip]
			if resID < 0 || resID >= targetCount {
				continue
			}

			res, ok := results[resID].(*targetAVLResponse)
			if !ok {
				targetResults[grpId] = append(targetResults[grpId], targetYml{
					IP:        ip,
					Available: false,
					Knobs:     group.Conf,
					Domain:    []string{},
				})

				*retInfo += fmt.Sprintf("\t%v %v offline\n", group.NO, ip)

				continue
			}

			targetResults[grpId] = append(targetResults[grpId], targetYml{
				IP:        ip,
				Available: true,
				Knobs:     group.Conf,
				Domain:    append([]string{}, res.Domain.Available...),
			})
		}
	}

	for grpID, results := range targetResults {
		groupName := fmt.Sprintf("target-group-%v", target.Groups[grpID].NO)
		yml[groupName] = results
	}
}

func (target *TargetGroups) SetDefaultProfile(defaultConf string) (*sync.Map, common.ProfileSetResp, error) {
	if len(target.Groups) == 0 || len(target.IPMap) == 0 {
		return nil, common.ProfileSetResp{}, fmt.Errorf("no target available, fix the keentuned.conf and restart keentuned or exec keentune profile set manually")
	}

	var (
		wg           sync.WaitGroup
		setReults    = make([]common.ProfileSetResp, len(target.IPMap))
		errMsgs      = make([]string, len(target.IPMap))
		ipIdxDict    = make(map[string]int, len(target.IPMap))
		totalDomains = &sync.Map{}
	)

	for id, ip := range target.IPMap {
		ipIdxDict[ip] = id - 1
	}

	var needCleanNo int

	for _, group := range target.Groups {
		for _, ip := range group.IPs {
			wg.Add(1)
			needCleanNo++
			go func(ip, port string, grpNo, cleanNo int, wg *sync.WaitGroup) {
				defer wg.Done()
				matchedConf, err := getSuitableConf(grpNo, ip, defaultConf, port)
				if err != nil {
					if strings.Contains(err.Error(), "does not exist") {
						errMsgs[ipIdxDict[ip]] = fmt.Sprintf("%v get suitable profile, but %v\n", ip, err)
						return
					}

					errMsgs[ipIdxDict[ip]] = fmt.Sprintf("%v get suitable profile failed, %v\n", ip, err)
					return
				}

				// check profile repeated and without relitive path
				self := &Self{}
				if _, err = self.CheckProfileRepeated([]string{matchedConf}); err != nil {
					msg := fmt.Sprintf("'%v' check profile repeated failed: %v", ip, err)
					errMsgs[ipIdxDict[ip]] = msg
					return
				}

				// set matched conf to target mechine
				gp := TargetGroup{
					IPs:  []string{ip},
					Port: port,
					NO:   grpNo,
				}

				newTarget := &TargetGroups{
					Groups: []TargetGroup{gp},
					IPMap:  map[int]string{1: ip},
				}

				if err := newTarget.Rollback(); err != nil {
					errMsgs[ipIdxDict[ip]] = fmt.Sprintf("%v rollback failed, %v\n", ip, err)
					return
				}

				if cleanNo == 1 {
					// clean active file
					fileName := common.GetProfileWorkPath("active.conf")
					_ = os.WriteFile(fileName, []byte{}, os.ModePerm)

					// clean domain file after rollback	success
					self.CleanDoamins()
				}

				domains, resp, err := newTarget.SetProfile([]Profile{{LocalPath: matchedConf}})
				if err != nil {
					errMsgs[ipIdxDict[ip]] = fmt.Sprintf("%v set profile %v failed, %v\n", ip, matchedConf, err)
					return
				}

				err = newTarget.UpdateDefaultActive(matchedConf)
				if err != nil {
					errMsgs[ipIdxDict[ip]] = fmt.Sprintf("%v update default active file failed, %v\n", ip, err)
					return
				}

				totalDomains.Store(ip, domains)

				setReults[ipIdxDict[ip]] = resp

			}(ip, group.Port, group.NO, needCleanNo, &wg)

		}
	}

	wg.Wait()

	retErr := strings.Join(errMsgs, "")

	var warningInfo string
	var recommendation string
	var info string
	for _, v := range setReults {
		warningInfo += v.Warning
		recommendation += v.Recommendation
		info += v.Info
	}

	retResp := common.ProfileSetResp{
		Warning:        warningInfo,
		Recommendation: recommendation,
		Info:           info,
	}

	if retErr != "" {
		return totalDomains, retResp, fmt.Errorf(strings.TrimSuffix(retErr, "\n"))
	}

	return totalDomains, retResp, nil
}

func getSuitableConf(num int, ip, defaultConf, port string) (string, error) {
	// get active conf by history setting
	activeFile := getActiveConf(num, ip)
	if activeFile != "" {
		var customDir = "custom/"
		if strings.Contains(activeFile, customDir) {
			activeFile = strings.Replace(activeFile, customDir, "profile/", 1)
		}

		filePath := common.GetProfilePath(activeFile)
		if filePath == "" {
			return "", fmt.Errorf("%v does not exist", activeFile)
		}

		return activeFile, nil
	}

	// parse regex matched conf
	var envs = make(map[string]string)
	detail, err := LoadDefaultProfile(defaultConf)
	if err != nil {
		return "", fmt.Errorf("load default profile failed %v", err)
	}

	for _, uri := range detail.URLs {
		url := fmt.Sprintf("%v:%v/%v", ip, port, uri)
		req := common.Requester{
			URL:    url,
			Method: "get",
			Body:   nil,
		}

		var resp = map[string]string{}

		err := common.RemoteCall(req, &resp)
		if err != nil {
			return "", fmt.Errorf("%v get %v env failed, %v", ip, uri, err)
		}

		env, ok := resp[uri]
		if !ok {
			envs[uri] = resp["name"] // os_release get env by name
			continue
		}

		envs[uri] = env
	}

	var matchedConf string
	for idx, domain := range detail.Domains {
		var matchedEnv = true
		for ruleName, rule := range detail.Rules[idx] {
			matched, _ := regexp.MatchString(rule, envs[ruleName])
			matchedEnv = matchedEnv && matched
		}

		if matchedEnv {
			matchedConf = fmt.Sprintf("%v.conf", domain)
			break
		}
	}

	if matchedConf == "" {
		return "", fmt.Errorf("no matched conf found")
	}

	return matchedConf, nil
}

func (target *TargetGroups) TryConnect() (bool, error) {
	var (
		ticker  = time.NewTicker(time.Duration(10) * time.Second)
		timeout = time.NewTicker(time.Duration(common.Daemon.TargetTimeout) * time.Minute)
	)

	defer func() {
		ticker.Stop()
		timeout.Stop()
	}()

	err := target.CheckAlive()
	if err == nil {
		return true, nil
	}

	for {
		select {
		case <-ticker.C:
			err := target.CheckAlive()
			if err == nil {
				return true, nil
			}
		case <-timeout.C:
			return false, fmt.Errorf("waiting for target connection timeout")
		}
	}
}

// get active profile with relative path
func getActiveConf(groupNo int, ip string) string {
	var fileName string
	groupNoStr := fmt.Sprint(groupNo)
	activeFileName := common.GetProfileWorkPath("active.conf")
	cf := &common.CSVFile{
		File: activeFileName,
	}

	records, _ := cf.GetAllRecords()
	for _, record := range records {
		if len(record) == 3 {
			ids := strings.Split(record[1], " ")
			for _, idInfo := range ids {
				if idInfo == ip {
					fileName = record[0]
					return fmt.Sprintf("%v/%v", record[2], record[0])
				}

				if strings.TrimPrefix(idInfo, "group") == groupNoStr {
					fileName = record[0]
					return fmt.Sprintf("%v/%v", record[2], record[0])
				}
			}
		}
	}

	return fileName
}
