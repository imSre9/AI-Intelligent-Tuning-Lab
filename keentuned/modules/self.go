package modules

import (
	"fmt"
	"keentuned/api"
	"keentuned/common"
	"math"
	"os"
	"sort"
	"sync"
	"time"

	"path/filepath"

	"encoding/json"
	"strings"

	"crypto/md5"

	"gonum.org/v1/gonum/stat"
	"gopkg.in/yaml.v3"
)

const hexTable = "0123456789abcdef"

type Self struct {
	TuningAlgo      string
	TrainingAlgo    string
	StartTime       time.Time
	EndTime         time.Time
	Step            int
	Job             string
	Verbose         bool
	HomePath        string
	WorkPath        string
	SafeQuit        *SafeChan
	KeenTuneConfMD5 string
}

type Dump struct {
	Iteration  int
	Parameters []Knob
	Score      map[string]Metrics
}

type SafeChan struct {
	C    chan struct{}
	once sync.Once
}

// NewSafeChan ...
func NewSafeChan() *SafeChan {
	return &SafeChan{C: make(chan struct{}, 1)}
}

// SafeStop ...
func (sc *SafeChan) SafeStop() {
	sc.once.Do(func() {
		close(sc.C)
	})
}

func (sc *SafeChan) CheckStopped() error {
	select {
	case <-common.StopSig:
		return fmt.Errorf("watch dog found process ahead stopped")
	case _, ok := <-sc.C:
		if !ok {
			return fmt.Errorf("safe quit found process ahead stopped")
		}
		return nil
	default:
		return nil
	}
}

func (s *Self) CheckTuningJobRepeated(flag api.TuneFlag) error {
	filePath := common.GetDumpPath(common.TuneCsv)
	tuningCSV := &common.CSVFile{File: filePath}
	csvFileExist := common.IsPathExist(filePath)

	// check job exist
	if csvFileExist && tuningCSV.HasRecord(flag.Name, common.TuneNameIdx) {
		return fmt.Errorf("the specified name '%v' already exists, run 'keentune param delete --job %v' first or change name and try again", flag.Name, flag.Name)
	}

	return nil
}

func (s *Self) CreateTuningJob(flag api.TuneFlag) error {
	// create job file
	err := os.WriteFile(flag.Log, []byte{}, 0644) // 0644 is the permission of file for UI
	if err != nil {
		return err
	}

	filePath := common.GetDumpPath(common.TuneCsv)
	tuningCSV := &common.CSVFile{File: filePath}
	csvFileExist := common.IsPathExist(filePath)
	// check file exist
	if !csvFileExist {
		err := tuningCSV.CreatCSV(common.TuneJobHeader)
		if err != nil {
			return fmt.Errorf("File '%v' creat failed, %v", filePath, err)
		}
	}

	workPath := common.GetTuningPath(flag.Name)
	err = os.MkdirAll(workPath, 0755)
	if err != nil {
		return fmt.Errorf("mkdir for %v failed, %v", flag.Name, err)
	}

	cmd := fmt.Sprintf("keentune param tune --job %v -i %v", flag.Name, flag.Round)

	s.StartTime = time.Now()

	jobInfo := []string{
		flag.Name, s.TuningAlgo, common.Run, fmt.Sprint(flag.Round),
		"0", s.StartTime.Format(common.Format), common.NA, common.NA,
		workPath, cmd, flag.Log,
	}

	checkDuplicate := true
	err = tuningCSV.Insert(jobInfo, checkDuplicate)
	if err != nil {
		return err
	}

	// copy keentuned.conf to workpath
	input, err := os.ReadFile(common.KeentunedConfigFile)
	if err != nil {
		return err
	}

	outputFile := fmt.Sprintf("%v/keentuned.conf", workPath)
	err = os.WriteFile(outputFile, input, 0644)
	return err
}

func (s *Self) IncreaseStep(initVal ...int) int {
	// If there are no initial values provided,
	if len(initVal) == 0 {
		// Increment the tuner's current Step value by 1.
		s.Step++
		// Return the updated step value.
		return s.Step
	}

	// If there is an initial value provided,
	// set the tuner's step value to the first element of initVal plus 1.
	s.Step = initVal[0] + 1

	// Return the updated step value.
	return s.Step
}

func (s *Self) DumpBest(job string, dumps []Dump) {
	// 1. Check if the best commonuration dump feature is enabled. If not, return immediately.
	if !common.Daemon.BestDump {
		return
	}

	// 2. Define the file name suffix for the best commonurations.
	suffix := "_best.json"

	var fileList string

	// Get the path where tuning results are stored.
	jobPath := common.GetTuningPath(job)

	// Iterate through all dumps the tuner.
	for index := range dumps {
		err := common.Dump2File(jobPath, fmt.Sprintf("%v_group%v%v", job, index+1, suffix), dumps[index])
		if err != nil {
			// Log a warning if there's an error while saving a group's best commonuration.
			common.Warnf(common.ParamTune, "dump best.json failed, %v", err)
			continue
		}

		// Append the saved file's full path to the list of dumped files.
		fileList += fmt.Sprintf("\n\t%v/%v_group%v%v", jobPath, job, index+1, suffix)
	}

	// Log the step number along with the successful dump message and the list of dumped files.
	common.Infof(common.ParamTune, "\nStep%v. Best commonuration dump successfully. File list: %v\n\n", s.IncreaseStep(), fileList)
}

func (s *Self) UpdateTuningStatus(status string) {
	tuningJobsFile := common.GetDumpPath(common.TuneCsv)
	cf := &common.CSVFile{
		File: tuningJobsFile,
	}

	if !cf.HasRecord(s.Job, common.TuneNameIdx) {
		return
	}

	updateInfo := map[int]string{
		common.TuneNameIdx:   s.Job,
		common.TuneStatusIdx: status,
		common.TuneEndIdx:    time.Now().Format(common.Format),
		common.TuneCostIdx:   common.CalculateDuration(s.StartTime),
	}

	err := cf.UpdateRow(updateInfo)
	if err != nil {
		common.Warnf(common.ParamTune, "update status failed, %v", err)
	}
}

func (s *Self) UpdateTrainingStatus(status string) {
	trainingJobsFile := common.GetDumpPath(common.SensitizeCsv)
	cf := &common.CSVFile{
		File: trainingJobsFile,
	}

	if !cf.HasRecord(s.Job, common.TrainNameIdx) {
		return
	}

	updateInfo := map[int]string{
		common.TrainNameIdx:   s.Job,
		common.TrainStatusIdx: status,
		common.TrainEndIdx:    time.Now().Format(common.Format),
		common.TrainCostIdx:   common.CalculateDuration(s.StartTime),
	}

	err := cf.UpdateRow(updateInfo)
	if err != nil {
		common.Warnf(common.ParamTune, "update status failed, %v", err)
	}
}

func (s *Self) GetOptimalUplift(benchScores map[string]Metrics, metrics ...Metrics) string {
	var result string
	var itemNames []string

	for name := range benchScores {
		itemNames = append(itemNames, name)
	}

	sort.Strings(itemNames)

	// if it is the best benchmark score, update the best benchScores value by the metrics
	if len(metrics) > 0 {
		for _, info := range metrics {
			item := benchScores[info.Name]
			item.Value = info.Value
			benchScores[info.Name] = item
		}
	}

	for _, name := range itemNames {
		info := benchScores[name]
		if len(info.Baseline) == 0 {
			continue
		}

		average := stat.Mean(info.Baseline, nil)
		raito := common.IncreaseRatio(info.Value, average)

		if s.Verbose {
			// Check if the score is consistent with the Negative property of the info
			if (raito < 0.0 && info.Negative) || (raito > 0.0 && !info.Negative) {
				info := common.ColorString("Green", fmt.Sprintf("%.3f%%", math.Abs(float64(raito))))
				result += fmt.Sprintf("[%v]\tImproved by %s;\t(baseline = %.3f)", name, info, average)
				continue
			}

			info := common.ColorString("Red", fmt.Sprintf("%.3f%%", math.Abs(float64(raito))))
			result += fmt.Sprintf("[%v]\tDeclined by %s;\t(baseline = %.3f)", name, info, average)
			continue
		}

		if info.Weight > 0.0 {
			// Same logic as above for determining improvement/decline and coloring
			if (raito < 0.0 && info.Negative) || (raito > 0.0 && !info.Negative) {
				info := common.ColorString("Green", fmt.Sprintf("%.3f%%", math.Abs(float64(raito))))
				result += fmt.Sprintf("[%v]\tImproved by %s", name, info)
				continue
			}

			info := common.ColorString("Red", fmt.Sprintf("%.3f%%", math.Abs(float64(raito))))
			result += fmt.Sprintf("[%v]\tDeclined by %s", name, info)
		}

	}

	return result
}

func (s *Self) CheckDeletedProfile(fileName string) (string, error) {
	// 1. check if the profile exists and repeated
	profilePath, err := s.CheckProfileRepeated([]string{fileName})
	if err != nil {
		return "", err
	}

	absPath := profilePath[0]

	// 2. check if the profile is active
	var (
		cf = common.CSVFile{
			File: common.GetProfilePath("active.conf"),
		}

		relitivePath, name = common.GetPlainNameWithPath(absPath)
	)

	record, _ := cf.GetOneRecord(name, 0)
	// 3. replace relitive path to custom if it is profile
	if relitivePath == "profile" {
		relitivePath = "custom"
	}

	if len(record) == 3 && record[2] == relitivePath {
		return "", fmt.Errorf("%v is active profile, please run 'keentune profile rollback' before delete", fileName)
	}

	// 4. check if the profile is in home dir
	if strings.Contains(absPath, s.HomePath) {
		return "", fmt.Errorf("profile %v is not supported to delete, located in KeenTune Home Dir %v", fileName, s.HomePath)
	}

	return absPath, nil
}

func (s *Self) Delete(flag, jobPath string) error {
	var err error
	if flag == "param" {
		tuningCSV := &common.CSVFile{
			File: common.GetDumpPath(common.TuneCsv),
		}

		name := filepath.Base(jobPath)

		err = tuningCSV.DeleteRow(name)
		if err != nil {
			return err
		}

		err = os.Remove(fmt.Sprintf("%v/%v.log", common.LogHome, name))
		if err != nil {
			common.Warnf("", "param delete log failed, %v", err)
		}
	}

	if flag == "sensitize" {
		sensiCSV := &common.CSVFile{
			File: common.GetDumpPath(common.SensitizeCsv),
		}

		name := filepath.Base(jobPath)

		err = sensiCSV.DeleteRow(name)
		if err != nil {
			return err
		}

		err = os.Remove(fmt.Sprintf("%v/keentuned-sensitize-train-%v.log", common.LogHome, name))
		if err != nil {
			common.Warnf("", "param delete log failed, %v", err)
		}
	}

	err = os.RemoveAll(jobPath)
	if err != nil {
		return fmt.Errorf("remove %v failed, %v", jobPath, err.Error())
	}

	return nil
}

func (s *Self) CreateTrainingJob(flag api.TrainFlag) error {
	err := os.WriteFile(flag.Log, []byte{}, 0644)
	if err != nil {
		return fmt.Errorf("write log failed %v", err)
	}

	if err = s.SafeQuit.CheckStopped(); err != nil {
		return fmt.Errorf("check train flag, %v", err)
	}

	filePath := common.GetDumpPath(common.TuneCsv)

	if !common.IsPathExist(filePath) {
		return fmt.Errorf("File '%v' does not exist.", filePath)
	}

	tuningJobCSV := &common.CSVFile{
		File: filePath,
	}

	records, err := tuningJobCSV.GetOneRecord(flag.Data, common.TuneNameIdx)
	if err != nil {
		return fmt.Errorf("--data '%v' does not exist, run 'keentune param tune' to perform an auto-tuning job.", flag.Data)
	}

	if len(records) != common.TuneCols {
		return fmt.Errorf("invalid record '%v' in tuning_jobs.csv: column size %v, expected %v", flag.Data, len(records), common.TuneCols)
	}

	if records[common.TuneStatusIdx] != "finish" {
		return fmt.Errorf("--data, auto-tuning job '%v' status is %v, can not training sensibility model", flag.Data, records[common.TuneStatusIdx])
	}

	return s.createTrainingJob(flag)
}

func (s *Self) HasJobRunning(taskInfo string) bool {
	tuningCF := &common.CSVFile{File: common.GetDumpPath(common.TuneCsv)}
	tuneResult := tuningCF.HasRecord(common.Run, common.TuneStatusIdx)
	sensiCF := &common.CSVFile{File: common.GetDumpPath(common.SensitizeCsv)}
	sensiResult := sensiCF.HasRecord(common.Run, common.TrainStatusIdx)

	hasOtherJobRuning := taskInfo != "" && !strings.Contains(taskInfo, "sensitivity ") && !strings.Contains(taskInfo, "tuning ")

	return tuneResult || sensiResult || hasOtherJobRuning
}

func (s *Self) CheckTrainingJobRepeated(flag api.TrainFlag) error {
	filePath := common.GetDumpPath(common.SensitizeCsv)
	sensitizeCSV := &common.CSVFile{File: filePath}
	fileExist := common.IsPathExist(filePath)

	// check job repeated
	if fileExist && sensitizeCSV.HasRecord(flag.Job, common.TrainNameIdx) {
		return fmt.Errorf("--job, the specified name '%v' already exists, run 'keentune sensitize delete --job %v' first or change name and try again", flag.Job, flag.Job)
	}

	return nil
}

func (s *Self) createTrainingJob(flag api.TrainFlag) error {
	if err := s.SafeQuit.CheckStopped(); err != nil {
		return fmt.Errorf("create training job , %v", err)
	}

	filePath := common.GetDumpPath(common.SensitizeCsv)
	sensitizeCSV := &common.CSVFile{File: filePath}
	// check file exist
	if !common.IsPathExist(filePath) {
		err := sensitizeCSV.CreatCSV(common.SensitizeJobHeader)
		if err != nil {
			return fmt.Errorf("File '%v' creat failed, %v", filePath, err)
		}
	}

	sensiWorkPath := common.GetSensitizePath(flag.Job)
	err := os.Mkdir(sensiWorkPath, 0755)
	if err != nil {
		return fmt.Errorf("mkdir for %v, failed, %v", flag.Job, err)
	}

	s.StartTime = time.Now()

	jobInfo := []string{
		flag.Job, s.StartTime.Format(common.Format), common.NA,
		common.NA, fmt.Sprint(flag.Trials), common.Run,
		flag.Log, sensiWorkPath, s.TrainingAlgo, flag.Data,
	}

	checkDuplicate := true
	err = sensitizeCSV.Insert(jobInfo, checkDuplicate)
	if err != nil {
		return err
	}

	// copy keentuned.conf to workpath
	input, err := os.ReadFile(common.KeentunedConfigFile)
	if err != nil {
		return err
	}

	outputFile := fmt.Sprintf("%v/keentuned.conf", sensiWorkPath)
	_ = os.WriteFile(outputFile, input, 0644)

	// copy knobs.json from tuning workspace to training workspace
	tuneknobsFile := fmt.Sprintf("%v/knobs.json", common.GetTuningPath(flag.Data))
	sensiknobsFile := fmt.Sprintf("%v/knobs.json", sensiWorkPath)

	input, err = os.ReadFile(tuneknobsFile)
	if err != nil {
		return err
	}

	_ = os.WriteFile(sensiknobsFile, input, 0644)
	return nil
}

func (s *Self) ListParam() (string, error) {
	// 1. list param json files
	paramHeader := "Parameter List"
	paramHomePath := common.GetParamHomePath()
	match := ".json"
	paramListInfo, err := s.getListInfo(paramHomePath, match, paramHeader)
	if err != nil {
		return "", err
	}

	// 2. list bench json files
	benchHeader := "Benchmark List"
	benchHomePath := common.GetBenchHomePath()
	benchListInfo, err := s.getListInfo(benchHomePath, match, benchHeader)
	if err != nil {
		return paramListInfo, err
	}

	return fmt.Sprintf("%v\n%v", paramListInfo, benchListInfo), nil
}

func (s *Self) getListInfo(filePath, match, header string) (string, error) {
	_, matchedFiles, err := common.WalkFuzzyFilePath(filePath, match)
	if err != nil {
		return "", fmt.Errorf("%v walk path: %v, err: %v", header, filePath, err)
	}

	var listInfo string

	for _, value := range matchedFiles {
		listInfo += fmt.Sprintf("\n\t%v", value)
	}

	if len(matchedFiles) > 0 {
		listInfo = fmt.Sprintf("%v%v", header, listInfo)
	} else {
		listInfo = fmt.Sprintf("%v\n\t%v", header, common.ColorString("red", "file not found"))
	}

	return fmt.Sprintln(listInfo), nil
}

func (self *Self) SaveInitYml(ymlInfo map[string]interface{}) error {
	bytes, err := yaml.Marshal(ymlInfo)
	if err != nil {
		return err
	}

	yamlFile := fmt.Sprintf("%v/init.yaml", self.HomePath)
	return os.WriteFile(yamlFile, bytes, 0644)
}

func (self *Self) GetJobBest() ([]string, error) {
	jobPath := common.GetTuningPath(self.Job)
	if !common.IsPathExist(jobPath) {
		return nil, fmt.Errorf("find the tuned file [%v] does not exist, please confirm that the tuning job [%v] exists or is completed. ", jobPath, self.Job)
	}

	const bestSuffix = "_best.json"
	bestFiles, _, err := common.WalkFuzzyFilePath(jobPath, bestSuffix)
	if err != nil {
		return nil, fmt.Errorf("search the job '%v' file path err: %v ", self.Job, err)
	}

	if len(bestFiles) == 0 {
		return nil, fmt.Errorf("find the job '%v' best json doesn't exist", self.Job)
	}

	return bestFiles, nil
}

func (self *Self) Dump2Profile(job string, bestParams []string, force bool) (string, error) {
	var (
		fileExist bool
		workPath  = common.GetProfileWorkPath("")
	)

	const bestSuffix = "_best.json"
	var reply string
	for _, bestJson := range bestParams {
		outputFile := fmt.Sprintf("%v/%v.conf", workPath,
			strings.TrimSuffix(filepath.Base(bestJson), bestSuffix))
		fileExist = fileExist || common.IsPathExist(outputFile)

		if fileExist && !force {
			return "", fmt.Errorf("dump has already operated, try 'keentune param dump --job %v -f' to overwrite or give up", job)
		}

		domainDict, err := self.getParamsByBest(bestJson)
		if err != nil {
			return "", fmt.Errorf("get parameters by best json failed, %v", err)
		}

		var content string

		for domain, params := range domainDict {
			content += fmt.Sprintf("[%v]\n", domain)
			for _, param := range params {
				names := strings.Split(param.Name, "@")
				if param.DType == "string" {
					content += fmt.Sprintf("%v=\"%v\"\n", names[0], param.Value)
					continue
				}
				content += fmt.Sprintf("%v=%-1.f\n", names[0], param.Value)
			}
		}

		if err = os.WriteFile(outputFile, []byte(content), 0644); err != nil {
			return "", fmt.Errorf("write to file [%v] err: %v", outputFile, err)
		}

		reply += fmt.Sprintf("\n\t%v", outputFile)
	}

	return reply, nil
}

func (*Self) getParamsByBest(bestJson string) (map[string][]Parameter, error) {
	var err error
	paramBytes, err := os.ReadFile(bestJson)
	if err != nil {
		return nil, fmt.Errorf("read file '%v' err:%v", bestJson, err)
	}

	var bestDict map[string]interface{}
	if err = json.Unmarshal(paramBytes, &bestDict); err != nil {
		return nil, fmt.Errorf("Unmarshal err:%v", err)
	}

	originParams, ok := bestDict["Parameters"]
	if !ok {
		return nil, fmt.Errorf("best Parameters don't exist")
	}

	var knobs = make([]Parameter, 0)
	err = common.ConvertoDest(originParams, &knobs)
	if err != nil {
		return nil, fmt.Errorf("ConvertoDest err:%v", err)
	}

	var paramsMap = make(map[string][]Parameter)

	for _, param := range knobs {
		paramsMap[param.Domain] = append(paramsMap[param.Domain], param)
	}

	return paramsMap, nil
}

func (self *Self) FormtShowJobs(cmdName string) (string, error) {
	var filePath string
	switch cmdName {
	case "sensitize":
		filePath = common.GetDumpPath(common.SensitizeCsv)
	case "param":
		filePath = common.GetDumpPath(common.TuneCsv)
	default:
		return "", fmt.Errorf("%v not supported for getting jobs", cmdName)
	}

	// 1. read sensitize job
	cf := &common.CSVFile{
		File: filePath,
	}

	records, err := cf.GetAllRecords()
	if err != nil {
		msg := fmt.Sprintf("get job csv file failed, %v", err)
		common.Error("", msg)
		return "", fmt.Errorf("get job csv file failed, %v", err)
	}

	// 2. get showing data
	var printRecords [][]string
	for _, record := range records {
		if cmdName == "sensitize" {
			row := []string{
				record[common.TrainNameIdx],
				record[common.TrainAlgoIdx],
				record[common.TrainTrialsIdx],
				record[common.TrainStatusIdx],
				record[common.TrainStartIdx],
				record[common.TrainEndIdx],
			}
			printRecords = append(printRecords, row)
			continue
		}

		if cmdName == "param" {
			row := []string{
				record[common.TuneNameIdx],
				record[common.TuneAlgoIdx],
				record[common.TuneRoundIdx],
				record[common.TuneStatusIdx],
				record[common.TuneStartIdx],
				record[common.TuneEndIdx],
			}
			printRecords = append(printRecords, row)
		}
	}

	return common.FormatInTable(printRecords), nil
}

func (self *Self) Stop() {
	common.StopSig <- os.Interrupt
}

func (self *Self) CheckKeentunedConfChanged() bool {
	var lk = sync.Mutex{}
	lk.Lock()
	defer lk.Unlock()

	if !common.IsPathExist(common.KeentunedConfigFile) {
		return false
	}

	return self.KeenTuneConfMD5 != self.getKeenTunedConfMD5()
}

func (self *Self) StoreKeenTunedConfMD5() {
	var lk = sync.Mutex{}
	lk.Lock()
	self.KeenTuneConfMD5 = self.getKeenTunedConfMD5()
}

func (self *Self) getKeenTunedConfMD5() string {
	infos, _ := os.ReadFile(common.KeentunedConfigFile)
	src := md5.Sum(infos)
	var dst = make([]byte, 32)
	j := 0
	for _, v := range src {
		dst[j] = hexTable[v>>4]
		dst[j+1] = hexTable[v&0x0f]
		j += 2
	}

	return string(dst)
}

func (self *Self) CheckProfileRepeated(profileName []string) ([]string, error) {
	var errMsg string
	var profiles []string

	for _, fileName := range profileName {
		// multi group profile set, some group may not assign profile set
		if fileName == "" {
			profiles = append(profiles, fileName)
			continue
		}

		// profile is absolute path
		if filepath.IsAbs(fileName) {
			if !common.IsPathExist(fileName) {
				return nil, fmt.Errorf("profile [%v] is not exist", fileName)
			}
			profiles = append(profiles, fileName)
			continue
		}

		// default profile is only filename
		workDir := filepath.Join(common.Daemon.DumpHome, "profile")
		homeDir := filepath.Join(common.Daemon.Home, "profile")

		trimd := strings.TrimPrefix(strings.TrimPrefix(fileName, "keentune/"), "keentuned/")
		dir := strings.TrimPrefix(filepath.Dir(trimd), "profile/")
		var searched, workFiles, homeFiles []string

		// profile is relative path
		if dir != "." {
			if dir != "profile" {
				homeDir = filepath.Join(homeDir, dir)
			}

			if dir != "custom" && dir != "profile" {
				workDir = filepath.Join(workDir, dir)
			}

			workFile, _ := common.ReadDir(workDir, filepath.Base(fileName))
			if workFile != "" {
				searched = append(searched, workFile)
			}

			homeFile, _ := common.ReadDir(homeDir, filepath.Base(fileName))
			if homeFile != "" {
				searched = append(searched, homeFile)
			}

		} else {
			// filename is only a file
			workFiles, _, _ = common.WalkExactFilePath(workDir, filepath.Base(fileName))
			homeFiles, _, _ = common.WalkExactFilePath(homeDir, filepath.Base(fileName))

			searched = append(searched, workFiles...)
			searched = append(searched, homeFiles...)
		}

		if len(searched) == 0 {
			errMsg += fmt.Sprintf("file '%v' does not exist, expect in '%v' or in '%v'", fileName, common.Daemon.Home, common.Daemon.DumpHome)
			continue
		}

		if len(searched) > 1 {
			errMsg += fmt.Sprintf("\t%v found in\n\t%v \n\tplease try again with absolute path\n", fileName, strings.Join(searched, "\n\t"))
			continue
		}
		profiles = append(profiles, searched[0])
	}

	if errMsg != "" {
		return nil, fmt.Errorf(strings.TrimSuffix(errMsg, "\n"))
	}

	return profiles, nil
}

func (self *Self) SaveDomains(domains map[string][]string) {
	// save domain info
	domainBytes, _ := json.Marshal(domains)
	_ = os.WriteFile(common.GetTempPath(domainFile), domainBytes, 0644)
}

func (self *Self) SaveDefaultDomains(domains *sync.Map) {
	var mutex = &sync.RWMutex{}
	mutex.Lock()
	defer mutex.Unlock()
	var dumpDomain = make(map[string]interface{})
	domains.Range(func(key, value interface{}) bool {
		ip, ok := key.(string)
		if ok {
			dumpDomain[ip] = value
		}
		return true
	})

	if len(dumpDomain) == 0 {
		return
	}

	info, _ := json.Marshal(dumpDomain)

	_ = os.WriteFile(common.GetTempPath(domainFile), info, 0644)
}

func (self *Self) CleanDoamins() {
	_ = os.WriteFile(common.GetTempPath(domainFile), []byte{}, 0644)
}

func (self *Self) LoadDomains() string {
	dumpDomainsFile := common.GetTempPath(domainFile)
	info, _ := os.ReadFile(dumpDomainsFile)
	return string(info)
}
