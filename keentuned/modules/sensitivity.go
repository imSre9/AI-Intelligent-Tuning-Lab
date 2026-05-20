package modules

import (
	"fmt"
	"keentuned/common"
	"strings"

	"github.com/godbus/dbus/v5"
)

var SensiDbusConn *dbus.Conn
var sensiDbusCh = make(chan *dbus.Signal, 1)
var SensiReady = make(chan struct{}, 1)

type Sensitivity struct {
	Algo       string
	IP         string
	Port       string
	Data       string
	Job        string
	trials     int
	ReportIP   string
	ReportPort string
	Header     string
	Result     [][]float64
}

func (brain *Brain) SensitizeDelete(data string) error {
	url := fmt.Sprintf("%s:%s/sensitize_delete", brain.IP, brain.Port)
	req := common.Requester{
		URL:    url,
		Method: "post",
		Body:   map[string]interface{}{"data": data},
	}

	var resp = common.GeneralResp{}

	err := common.RemoteCall(req, &resp)
	if err != nil {
		return fmt.Errorf("call brain 'sensitize_delete' failed: %v", err)
	}

	if !resp.Suc {
		return fmt.Errorf("call brain 'sensitize_delete' failed, msg: %v", resp.Msg)
	}

	return nil
}

func (sensi *Sensitivity) start() error {
	url := fmt.Sprintf("%s:%s/sensitize", sensi.IP, sensi.Port)

	reqInfo := map[string]interface{}{
		"data":      sensi.Data,
		"resp_ip":   sensi.ReportIP,
		"resp_port": sensi.ReportPort,
		"trials":    sensi.trials,
		"explainer": sensi.Algo,
	}

	req := common.Requester{
		URL:    url,
		Method: "post",
		Body:   reqInfo,
	}

	var resp = common.GeneralResp{}
	err := common.RemoteCall(req, &resp)
	if err != nil {
		return fmt.Errorf("call brain '/sensitize' failed, msg: %v", err)
	}

	if !resp.Suc {
		return fmt.Errorf("call brain '/sensitize' failed, msg: %v", resp.Msg)
	}

	common.Infof(common.SensitizeTrain, "\nStep2. Initiate sensitization success.\n")

	return nil
}

func (sensi *Sensitivity) saveAndShow() error {
	// 1. get csv header
	sensiResultCsv := fmt.Sprintf("%v/sensi_result.csv", common.GetSensitizePath(sensi.Job))
	sensiResultHeader := strings.Split(sensi.Header, ",")
	if len(sensi.Result) == 0 || len(sensi.Result[0]) != len(sensiResultHeader) {
		return fmt.Errorf("error msg:Header does not match param")
	}

	// 2. prepare for record results
	var (
		transposeCol   = len(sensi.Result) + 1
		transposeRow   = len(sensiResultHeader) + 1
		showingResults = make([][]string, transposeRow)
		savingResults  = make([][]string, 1)
	)

	savingResults[0] = sensiResultHeader

	var transposeHeader []string
	for i := 0; i < transposeCol; i++ {
		if i == 0 {
			transposeHeader = append(transposeHeader, "param name")
			continue
		}
		transposeHeader = append(transposeHeader, fmt.Sprintf("round %v", i))
	}

	showingResults[0] = transposeHeader

	for row, paramName := range sensiResultHeader {
		showingResults[row+1] = make([]string, transposeCol)
		showingResults[row+1][0] = paramName
	}

	for colIdx, paramSlice := range sensi.Result {
		var record []string
		for rowIdx, param := range paramSlice {
			record = append(record, fmt.Sprint(param))
			if len(paramSlice) != transposeRow-1 {
				continue
			}
			showingResults[rowIdx+1][colIdx+1] = fmt.Sprintf("%.4f", param)
		}

		savingResults = append(savingResults, record)
	}

	// 3. insert records
	sensiFile := &common.CSVFile{
		File: sensiResultCsv,
	}

	if err := sensiFile.MultiInsert(savingResults); err != nil {
		return err
	}

	// 4. show results
	common.Infof(common.SensitizeTrain, "\nStep3. Get sensitive parameter identification results successfully, and the details are as follows.%v", common.FormatInTable(showingResults))
	return nil
}
