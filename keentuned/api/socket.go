package api

import (
	"fmt"
	"os"

	"keentuned/common"
	"strings"

	"github.com/godbus/dbus/v5"
)

// MyDBusObject ...
type MyDBusObject struct {
	TuningReq   TuneFlag
	SettingReq  []string
	DelReq      string
	TrainReq    TrainFlag
	DumpReq     DumpFlag
	StopReq     string
	RollbackReq string
	InfoReq     string
}

type TuneFlag struct {
	Name    string
	Round   int
	Verbose bool
	Log     string
}

// DumpFlag ...
type DumpFlag struct {
	Name   string
	Output string
	Force  bool
}

// BenchmarkFlag ...
type BenchmarkFlag struct {
	Round     int
	BenchConf string
	Name      string
}

// TrainFlag ...
type TrainFlag struct {
	Job    string
	Data   string
	Trials int
	Log    string // log file
}

func callDBus(serviceName string, request *MyDBusObject) {
	conn, err := dbus.SystemBus()
	if err != nil {
		fmt.Printf("%v %v\n", common.ErrFlag, err)
		os.Exit(1)
		return
	}

	defer conn.Close()

	dbusObj := conn.Object("com.keentune.Service", "/com/keentune/Service/Service")
	method := fmt.Sprintf("com.keentune.Service.%s", serviceName)
	var dbusCall *dbus.Call
	if request == nil {
		dbusCall = dbusObj.Call(method, 0)
	} else {
		dbusCall = dbusObj.Call(method, 0, request)
	}

	var reply string
	err = dbusCall.Store(&reply)
	if err != nil {
		if err.Error() == "The name com.keentune.Service was not provided by any .service files" {
			fmt.Printf("%v keentuned service is offline, please start it\n", common.ErrFlag)
			os.Exit(1)
			return
		}

		fmt.Printf("%v store reply error: %v\n", common.ErrFlag, err)
		os.Exit(1)
	}

	fmt.Printf("%v", reply)
	if strings.Contains(strings.ToUpper(reply), "[ERROR]") && !strings.Contains(strings.ToUpper(reply), "[+]") || strings.Contains(reply, "[-]") {
		os.Exit(1)
		return
	}
}

func RunTuneRemote(flag TuneFlag) {
	callDBus("Tuning", &MyDBusObject{TuningReq: flag})
	fmt.Printf("\n\titeration: %v\n\tname: %v\n", flag.Round, flag.Name)
	fmt.Printf("\n\tsee more details by log file: \"%v\"\n", flag.Log)
}

func RunListRemote(name string) {
	switch name {
	case "profile":
		callDBus("ProfileList", nil)
	case "param":
		callDBus("ParamList", nil)
	}
}

func RunSetRemote(profileNames []string) {
	callDBus("ProfileSet", &MyDBusObject{SettingReq: profileNames})
}

func RunParamDeleteRemote(name string) {
	callDBus("ParamDelete", &MyDBusObject{DelReq: name})
}

// RunTrainRemote ...
func RunTrainRemote(flag TrainFlag) {
	callDBus("Train", &MyDBusObject{TrainReq: flag})

	fmt.Printf("\n\ttrials: %v\n\tdata: %v\n\tjob: %v\n", flag.Trials, flag.Data, flag.Job)
	fmt.Printf("\n\tsee more detailsby log file:  \"%v\"\n", flag.Log)
}

// RunInitRemote ...
func RunInitRemote() {
	callDBus("Init", nil)
}

func RunProfileGenerate(falg DumpFlag) {
	callDBus("ProfileGenerate", &MyDBusObject{DumpReq: falg})
}

func RunProfileDelete(name string) {
	callDBus("ProfileDelete", &MyDBusObject{DelReq: name})
}

func RunParamDump(falg DumpFlag) {
	callDBus("ParamDump", &MyDBusObject{DumpReq: falg})
}

func RunSensitizeJobs() {
	callDBus("SensitizeJobs", nil)
}

func RunSensitizeDelete(name string) {
	callDBus("SensitizeDelete", &MyDBusObject{DelReq: name})

}

func RunParamJobs() {
	callDBus("ParamJobs", nil)
}

func ShowVersion() {
	callDBus("Version", nil)
}

func Stop(jobType string) {
	callDBus("Stop", &MyDBusObject{StopReq: jobType})
}

func Rollback(parentCmd string) {
	callDBus("Rollback", &MyDBusObject{RollbackReq: parentCmd})
}

func RunProfileInfo(fileName string) {
	callDBus("ProfileInfo", &MyDBusObject{InfoReq: fileName})
}
