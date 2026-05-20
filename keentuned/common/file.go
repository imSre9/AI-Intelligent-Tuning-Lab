package common

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"regexp"

	"github.com/pkg/errors"
)

const (
	TuneCsv      = "tuning_jobs.csv"
	SensitizeCsv = "sensitize_jobs.csv"
)

// format and job status ...
const (
	NA     = "-"
	Format = "2006-01-02 15:04:05"

	// status
	Run    = "running"
	Stop   = "abort"
	Finish = "finish"
	Err    = "error"
	Kill   = "kill"
)

// job type ...
const (
	// JobTuning job type is tuning
	JobTuning    = "tuning"
	JobProfile   = "profile"
	JobTraining  = "training"
	JobBenchmark = "benchmark"
)

// tuning job table header const
const (
	// TabName tuning table column: name
	TabName     = "name"
	TabAlgo     = "algorithm"
	TabStatus   = "status"
	TabRound    = "iteration"
	TabCurRound = "current_iteration"
	TabStart    = "start_time"
	TabEnd      = "end_time"
	TabCost     = "total_time"
	TabWSP      = "workspace"
	TabCmd      = "cmd"
	TabLog      = "log"
)

// TuneJobHeader ...
var TuneJobHeader = []string{
	TabName, TabAlgo, TabStatus, TabRound, TabCurRound,
	TabStart, TabEnd, TabCost, TabWSP, TabCmd, TabLog,
}

// train job table header const
const (
	// TabTrainName train table column: name
	TabTrainName   = "name"
	TabTrainStart  = "start_time"
	TabTrainEnd    = "end_time"
	TabTrainCost   = "total_time"
	TabTrainRound  = "trials"
	TabTrainStatus = "status"
	TabTrainLog    = "log"
	TabTrainWSP    = "workspace"
	TabTrainAlgo   = "algorithm"
	TabTrainPath   = "data_path"
)

// SensitizeJobHeader ...
var SensitizeJobHeader = []string{
	TabTrainName, TabTrainStart, TabTrainEnd, TabTrainCost, TabTrainRound,
	TabTrainStatus, TabTrainLog, TabTrainWSP, TabTrainAlgo,
	TabTrainPath,
}

// table column count
const (
	TuneCols  = 11
	TrainCols = 10
)

// tune job column index
const (
	// TuneNameIdx tuning index for name column
	TuneNameIdx = iota
	TuneAlgoIdx
	TuneStatusIdx
	TuneRoundIdx
	TuneCurRoundIdx
	TuneStartIdx
	TuneEndIdx
	TuneCostIdx
	TuneWSPIdx
	tuneCmdIdx
	tuneLogIdx
)

// train job column index
const (
	// TrainNameIdx training index of name column
	TrainNameIdx = iota
	TrainStartIdx
	TrainEndIdx
	TrainCostIdx
	TrainTrialsIdx
	TrainStatusIdx
	trainLogIdx
	trainWSPIdx
	TrainAlgoIdx
	TrainDataIdx
)

var (
	Empty         = errors.New("record is empty")
	NotExist      = errors.New("record not found")
	HeaderIsEmpty = errors.New("header is empty")
	AlreadyExist  = errors.New("job or record is already existence")
)

type CSVFile struct {
	File  string
	mutex sync.RWMutex
}

func GetTuningPath(fileName string) string {
	partition := "tuning_workspace"
	return assembleFilePath(Daemon.DumpHome, partition, fileName)
}

func GetSensitizePath(fileName string) string {
	partition := "sensitize_workspace"
	return assembleFilePath(Daemon.DumpHome, partition, fileName)
}

func GetProfilePath(fileName string) string {
	fileName = strings.TrimPrefix(fileName, "keentune/")
	fileName = strings.TrimPrefix(fileName, "keentuned/")
	fileName = strings.TrimPrefix(fileName, "profile/")
	partition := "profile"

	workPath := assembleFilePath(Daemon.DumpHome, partition, fileName)
	if IsPathExist(workPath) {
		return workPath
	}

	homePath := fmt.Sprintf("%s/%s/", Daemon.Home, partition)

	profileFile, _ := GetWalkPath(homePath, CleanDirTraversal(fileName))
	if profileFile != "" {
		return profileFile
	}

	return ""
}

func GetProfileWorkPath(fileName string) string {
	return assembleFilePath(Daemon.DumpHome, "profile", fileName)
}

func GetTempPath(fileName string) string {
	return assembleFilePath(Daemon.DumpHome, "tmp", fileName)
}
func GetParamHomePath() string {
	return assembleFilePath(Daemon.Home, "parameter", "")
}

func GetBenchHomePath() string {
	return assembleFilePath(Daemon.Home, "benchmark", "")
}

func GetKeenTunedConfPath(fileName string) string {
	if fileName == "" {
		return KeentunedConfigFile
	}

	if strings.HasPrefix(fileName, "/") {
		return fileName
	}

	fullPath := fmt.Sprintf("%v/%v", Daemon.Home, CleanDirTraversal(fileName))
	return fullPath
}

// GetWalkPath get matched file path
func GetWalkPath(folder, searched string) (string, error) {
	var result string
	err := filepath.Walk(folder, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !fi.IsDir() {
			expr := fmt.Sprintf("/%v$", searched)
			re, _ := regexp.Compile(expr)
			if re != nil && re.MatchString(path) {
				result = path
				return filepath.SkipAll
			}

			return nil
		}

		return nil
	})

	if result == "" {
		return "", fmt.Errorf("%v not found", searched)
	}

	return result, err
}

// WalkFuzzyFilePath walk file path
// args: 0) folder; 1) fuzzy match file
//
// return: 0) full paths; 1) file names; 2) err msg
func WalkFuzzyFilePath(folder, match string) ([]string, []string, error) {
	var files, fullPaths []string
	err := filepath.Walk(folder, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !fi.IsDir() {
			absPath, err := filepath.Abs(path)
			if err != nil {
				return fmt.Errorf("getting getting absolute path of %s: %v", path, err)
			}

			fileName := fi.Name()
			expr := fmt.Sprintf("^.*%v$", match)
			re, _ := regexp.Compile(expr)
			if re != nil && re.MatchString(path) {
				files = append(files, fileName)
				fullPaths = append(fullPaths, absPath)
			}
		}

		return nil
	})

	return fullPaths, files, err
}

func WalkExactFilePath(folder, searched string) ([]string, []string, error) {
	var files, fullPaths []string
	err := filepath.Walk(folder, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !fi.IsDir() {
			absPath, err := filepath.Abs(path)
			if err != nil {
				return fmt.Errorf("getting getting absolute path of %s: %v", path, err)
			}

			fileName := fi.Name()
			expr := fmt.Sprintf("/%v$", searched)
			re, _ := regexp.Compile(expr)
			if re != nil && re.MatchString(path) {
				files = append(files, fileName)
				fullPaths = append(fullPaths, absPath)
			}
		}

		return nil
	})

	return fullPaths, files, err
}

func ReadDir(path, fileName string) (string, error) {
	currentDir, err := os.ReadDir(path)
	if err != nil {
		return "", err
	}

	cleanedFileName := CleanDirTraversal(fileName)

	for _, file := range currentDir {
		if !file.IsDir() && file.Name() == cleanedFileName {
			return filepath.Join(path, file.Name()), nil
		}
	}

	return "", fmt.Errorf("file %s not found", fileName)
}

// CreatCSV create csv file with header
func (cf *CSVFile) CreatCSV(header []string) error {
	if len(header) == 0 {
		return HeaderIsEmpty
	}

	cf.mutex.Lock()
	defer cf.mutex.Unlock()

	f, err := os.OpenFile(cf.File, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0666)
	if err != nil {
		return err
	}

	defer f.Close()
	w := csv.NewWriter(f)
	err = w.Write(header)
	if err != nil {
		return err
	}

	w.Flush()
	return nil
}

// Append append for csv file
func (cf *CSVFile) Append(record []string) error {
	cf.mutex.Lock()
	defer cf.mutex.Unlock()

	f, err := os.OpenFile(cf.File, os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return err
	}

	defer f.Close()
	w := csv.NewWriter(f)
	err = w.Write(record)
	if err != nil {
		return err
	}

	w.Flush()
	return nil
}

// Insert Null value must be assigned "-"
func (cf *CSVFile) Insert(record []string, checkDuplicate bool) error {
	if len(record) == 0 {
		return Empty
	}

	if checkDuplicate {
		primaryKeyIndx := 0
		if cf.HasRecord(record[primaryKeyIndx], primaryKeyIndx) {
			return fmt.Errorf("'%v' %v", record[0], AlreadyExist)
		}
	}

	return cf.Append(record)
}

// MultiInsert Null value must be assigned "-"
func (cf *CSVFile) MultiInsert(records [][]string) error {
	if len(records) == 0 {
		return Empty
	}

	csvFile, err := os.OpenFile(cf.File, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer csvFile.Close()

	writer := csv.NewWriter(csvFile)
	defer writer.Flush()

	return writer.WriteAll(records)
}

// UpdateRow update row info
func (cf *CSVFile) UpdateRow(info map[int]string) error {
	records, err := cf.GetAllRecords()
	if err != nil {
		return err
	}

	prKey := 0
	prVal := info[prKey]

	var found bool
	for rowIdx, record := range records {
		if record[prKey] == prVal {
			found = true
			for colIdx, value := range info {
				records[rowIdx][colIdx] = value
			}
		}
	}

	if !found {
		return NotExist
	}

	return cf.truncWrite(records)
}

// DeleteRow delete row by primary key
func (cf *CSVFile) DeleteRow(primaryKey string) error {
	records, err := cf.GetAllRecords()
	if err != nil || len(records) == 0 {
		return err
	}

	var (
		found         bool
		newContents   [][]string
		primaryKeyIdx = 0
	)

	for _, record := range records {
		if len(record) == 0 {
			continue
		}

		if record[primaryKeyIdx] == primaryKey {
			found = true
			continue
		}

		newContents = append(newContents, record)
	}

	if !found {
		return NotExist
	}

	return cf.truncWrite(newContents)
}

// HasRecord ...
func (cf *CSVFile) HasRecord(match string, grepKey int) bool {
	records, err := cf.GetAllRecords()
	if len(records) == 0 || err != nil {
		return false
	}

	if grepKey < 0 || grepKey >= len(records[0]) {
		return false
	}

	for _, record := range records {
		if len(record) == 0 {
			continue
		}

		if record[grepKey] == match {
			return true
		}
	}

	return false
}

// QuerySuceess ...
func (cf *CSVFile) QuerySuceess(grepValue, match string, grepKey, queryKey int) bool {
	queryValue := cf.GetRecord(grepValue, grepKey, queryKey)
	return queryValue == match
}

// GetRecord ...
func (cf *CSVFile) GetRecord(grepValue string, grepKey, queryKey int) string {
	record, err := cf.GetOneRecord(grepValue, grepKey)
	if err != nil || len(record) == 0 {
		return ""
	}

	if queryKey < 0 || queryKey >= len(record) {
		return ""
	}

	return record[queryKey]
}

// GetAllRecords ...
func (cf *CSVFile) GetAllRecords() ([][]string, error) {
	cf.mutex.RLock()
	defer cf.mutex.RUnlock()

	file, err := os.Open(cf.File)
	if err != nil {
		return nil, NotExist
	}

	defer file.Close()

	r := csv.NewReader(file)

	return r.ReadAll()
}

// GetOneRecord ...
func (cf *CSVFile) GetOneRecord(grepValue string, grepKey int) ([]string, error) {
	records, err := cf.GetAllRecords()
	if err != nil || len(records) == 0 {
		return nil, err
	}

	if grepKey < 0 || grepKey >= len(records[0]) {
		return nil, fmt.Errorf("index %v out of range [0, %v)", grepKey, len(records[0]))
	}

	for i, record := range records {
		if len(record) == 0 {
			continue
		}

		if record[grepKey] == grepValue {
			return records[i], nil
		}
	}

	return nil, NotExist
}

func (cf *CSVFile) truncWrite(info [][]string) error {
	cf.mutex.Lock()
	defer cf.mutex.Unlock()
	f, err := os.OpenFile(cf.File, os.O_WRONLY|syscall.O_TRUNC, 0666)
	if err != nil {
		return err
	}

	defer f.Close()
	w := csv.NewWriter(f)
	err = w.WriteAll(info)
	if err != nil {
		return err
	}

	w.Flush()
	return nil
}

// GetPlainNameWithPath get plain file name with relative path
func GetPlainNameWithPath(fileName string) (string, string) {
	name := filepath.Base(fileName)

	path := filepath.Base(filepath.Dir(fileName))

	return path, name
}

func GetDumpPath(fileName string) string {
	return filepath.Join(Daemon.DumpHome, CleanDirTraversal(fileName))
}

func GetGeneratePath(fileName string) string {
	cleanedFileName := CleanDirTraversal(fileName)
	return filepath.Join(Daemon.DumpHome, "parameter/generate/"+cleanedFileName)
}

func Dump2File(path, fileName string, info interface{}) error {
	if !IsPathExist(path) {
		err := os.MkdirAll(path, os.ModePerm)
		if err != nil {
			return fmt.Errorf("make dir err:[%v]", err)
		}
	}

	fullPath := filepath.Join(path, CleanDirTraversal(fileName))

	resultBytes, err := json.Marshal(info)
	if err != nil {
		return fmt.Errorf("marshal info %v to bytes err:[%v]", info, err)
	}

	err = os.WriteFile(fullPath, resultBytes, 0644)
	if err != nil {
		return fmt.Errorf("write to file [%v] err:[%v]", fileName, err)
	}

	return nil
}

func CleanDirTraversal(evil string) string {
	if !strings.Contains(evil, "..") {
		return evil
	}

	parts := strings.Split(evil, "/")
	cleanedParts := make([]string, 0)
	for _, part := range parts {
		if part == ".." {
			continue
		}

		if strings.TrimSpace(part) != "" {
			cleanedParts = append(cleanedParts, part)
		}
	}

	if strings.HasPrefix(evil, "/") {
		return filepath.Clean("/" + strings.Join(cleanedParts, "/"))
	}

	return filepath.Clean(strings.Join(cleanedParts, "/"))
}
