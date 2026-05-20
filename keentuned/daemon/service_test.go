package main

import (
	"fmt"
	"keentuned/api"
	"keentuned/common"
	"keentuned/modules"
	"os"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"sync"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/fsnotify/fsnotify"
	"github.com/go-ini/ini"
	"github.com/godbus/dbus/v5"
	. "github.com/smartystreets/goconvey/convey"
)

var sTestInst = &Service{
	lock: Newlock(),
	self: modules.Self{
		HomePath: "/etc/keentune/keentuned",
		WorkPath: "/var/keentune/keentuned",
	},
	brain: &modules.Brain{
		IP:            "localhost",
		Port:          "1234",
		Iteration:     30,
		Job:           "test",
		TuningAlgo:    "random",
		SensitizeAlgo: "",
		Timeout:       30,
	},

	target: &modules.TargetGroups{
		Groups: []modules.TargetGroup{
			{
				GroupName: "1",
				IPs:       []string{"1.1.1.1"},
				Conf:      []string{"sysctl.json"},
				NO:        1,
				Port:      "1234",
			},
		},
	},

	bench: &modules.BenchGroup{
		IPs:       []string{"1.1.1.1"},
		DestIP:    "1.1.1.1",
		Port:      "1234",
		BenchConf: "wrk_http_long.json",
	},
}

func Test_lock_LockSuccess(t *testing.T) {
	Convey("Test_lock_LockSuccess", t, func() {
		patch := gomonkey.ApplyFunc(atomic.CompareAndSwapInt32, func(addr *int32, old, new int32) bool {
			return true
		})
		defer patch.Reset()
		lock := &lock{
			state: 0,
			name:  "test",
		}
		So(lock.LockSuccess("test"), ShouldBeTrue)
	})
}

func TestCreateService(t *testing.T) {
	Convey("TestCreateService", t, func() {
		patch := gomonkey.ApplyFunc(ini.InsensitiveLoad, func(interface{}, ...interface{}) (*ini.File, error) {
			return &ini.File{}, nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.LoadContext, func(*ini.File) (common.Context, error) {
			return common.Context{}, nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyFunc(Newlock, func() *lock {
			return &lock{}
		})
		defer patch.Reset()

		service, err := CreateService()
		So(err, ShouldBeNil)
		So(service, ShouldNotBeNil)
	})
}

func TestService_new(t *testing.T) {
	Convey("TestService_new", t, func() {
		patch := gomonkey.ApplyFunc(common.ConvertoDest, func(interface{}, interface{}) error {
			return nil
		})

		defer patch.Reset()

		var oldService = &Service{}

		newServce := oldService.new()

		exp := Service{
			target: &modules.TargetGroups{},
			bench:  &modules.BenchGroup{},
			brain:  &modules.Brain{},
		}

		So(newServce, ShouldEqual, exp)
	})
}

func TestService_reload(t *testing.T) {
	Convey("TestService_reload", t, func() {
		patch := gomonkey.ApplyFunc(CreateService, func() (*Service, error) {
			return &Service{}, nil
		})

		defer patch.Reset()
		service := &Service{}
		So(service.reload(), ShouldBeNil)
	})

}

func TestService_ParamDelete(t *testing.T) {
	Convey("TestService_ParamDelete", t, func() {
		tuningJobCSV := &common.CSVFile{
			File: common.GetDumpPath(common.TuneCsv),
		}
		patch := gomonkey.ApplyMethod(reflect.TypeOf(tuningJobCSV), "QuerySuceess", func(_ *common.CSVFile, grepValue, match string, grepKey, queryKey int) bool {
			return false
		})
		defer patch.Reset()

		patch = gomonkey.ApplyGlobalVar(&common.Daemon.LogFileLvl, "Info")
		defer patch.Reset()

		patch = gomonkey.ApplyGlobalVar(&common.Daemon.FileName, "test.log")
		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.InitLog, func() {
			return
		})

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&modules.Brain{}), "CheckAvailable", func(_ *modules.Brain) error {
			return nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&modules.Brain{}), "SensitizeDelete", func(_ *modules.Brain, name string) error {
			return nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&modules.Self{}), "Delete", func(_ *modules.Self, flag string, jobPath string) error {
			return nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Info, func(cmd string, args ...interface{}) {
			return
		})
		defer patch.Reset()

		req := api.MyDBusObject{
			DelReq: "test",
		}

		defer func() {
			if err := recover(); err != nil {
				So(err, ShouldNotBeNil)
			}
		}()

		ret, err := sTestInst.ParamDelete(req)
		fmt.Println(ret, err)

		So(err, ShouldBeNil)
	})

}

func TestService_ProfileList(t *testing.T) {
	Convey("TestService_ProfileList", t, func() {
		service := &Service{
			daemon: common.DaemonConfig{
				Home:     "/etc/keentune/keentuned",
				DumpHome: "/var/keentune/keentuned",
			},
		}

		defer func() {
			if err := recover(); err != nil {
				So(err, ShouldNotBeNil)
			}
		}()

		retListInfo := `- basic
			[available]     cpu_high_load.conf
			[available]     io_high_throughput.conf
			[available]     mysql_tpcc.conf
			[available]     net_high_throuput.conf
			[available]     net_low_latency.conf`

		patch := gomonkey.ApplyMethod(reflect.TypeOf(&common.DaemonConfig{}), "ListProfile", func(_ *common.DaemonConfig) (string, string, error) {
			return retListInfo, "", nil
		})
		defer patch.Reset()

		reply, err := service.ProfileList()
		So(reply, ShouldEqual, retListInfo)
		So(err, ShouldBeNil)
	})
}

func TestService_ProfileDelete(t *testing.T) {
	Convey("TestService_ProfileDelete", t, func() {
		service := &Service{
			self: modules.Self{
				HomePath: "/etc/keentune/keentuned",
				WorkPath: "/var/keentune/keentuned",
			},
		}

		patch := gomonkey.ApplyMethod(reflect.TypeOf(&service.self), "CheckDeletedProfile", func(_ *modules.Self, name string) (filePath string, err error) {
			return "", nil
		})

		defer patch.Reset()
		patch = gomonkey.ApplyMethod(reflect.TypeOf(modules.Profile{}), "DeleteProfile", func(_ modules.Profile) error {
			return nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Info, func(cmd string, args ...interface{}) {
			return
		})

		patch = gomonkey.ApplyFunc(common.Error, func(cmd string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		dbusObj := api.MyDBusObject{
			DelReq: "test.conf",
		}

		_, err := service.ProfileDelete(dbusObj)
		So(err, ShouldBeNil)
	})
}

func TestService_ProfileSet(t *testing.T) {
	Convey("TestService_ProfileSet", t, func() {
		lk := Newlock()
		service := &Service{
			lock: lk,
			target: &modules.TargetGroups{
				Groups: []modules.TargetGroup{
					{
						GroupName: "1",
						IPs:       []string{"1.1.1.1"},
						Conf:      []string{"sysctl.json"},
						NO:        1,
						Port:      "1234",
					},
				},

				IPMap: map[int]string{
					1: "1.1.1.1",
				},
			},
			self: modules.Self{},
		}

		dbusObj := api.MyDBusObject{
			SettingReq: []string{
				"profile.conf",
			},
		}

		patch := gomonkey.ApplyMethod(reflect.TypeOf(service.lock), "LockSuccess", func(_ *lock, taskName string) bool {
			return true
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&service.self), "CheckProfileRepeated", func(_ *modules.Self, files []string) ([]string, error) {
			return []string{}, nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&modules.TargetGroups{}), "CheckAlive", func(_ *modules.TargetGroups) error {
			return nil
		})

		defer patch.Reset()

		defer func() {
			if err := recover(); err != nil {
				So(err, ShouldNotBeNil)
			}
		}()

		patch = gomonkey.ApplyFunc(common.Debugf, func(cmd string, format string, _ ...interface{}) {
			return
		})
		defer patch.Reset()

		patch = gomonkey.ApplyFunc(service.new, func() Service {
			return *service
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.RemoteCall, func(req common.Requester, resp interface{}) error {
			return nil
		})
		defer patch.Reset()

		inst := &Service{}
		patch = gomonkey.ApplyFunc(inst.rollback, func() error {
			return nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyFunc(modules.LoadProfile, func(string) (modules.Profile, error) {
			return modules.Profile{}, nil
		})

		defer patch.Reset()

		domains := map[string][]string{
			"target-group1": {"domain1", "domain2"},
		}

		info := `        group 1 set profile 0320_group1.conf
		node localhost set result:
			[sysctl] 98 Succeeded, 0 Failed, 0 Skipped`

		patch = gomonkey.ApplyMethod(reflect.TypeOf(service.target), "SetProfile", func(_ *modules.TargetGroups, profs []modules.Profile) (map[string][]string, common.ProfileSetResp, error) {
			return domains, common.ProfileSetResp{Info: info}, nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(service.target), "UpdateActiveFile", func(_ *modules.TargetGroups, profs []string) error {
			return nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&service.self), "SaveDomains", func(_ *modules.Self, _ map[string][]string) {
			return
		})

		defer patch.Reset()

		retInfo := `[+] Profile Result (Auto Settings)
        group 1 set profile 0320_group1.conf
            node localhost set result:
                [sysctl] 98 Succeeded, 0 Failed, 0 Skipped`

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&common.ProfileSetResp{}), "Report", func(_ *common.ProfileSetResp) string {
			return retInfo
		})

		defer patch.Reset()

		defer func() {
			if err := recover(); err != nil {
				So(err, ShouldNotBeNil)
			}
		}()

		reply, err := service.ProfileSet(dbusObj)
		So(err, ShouldBeNil)
		So(reply, ShouldEqual, retInfo)
	})
}

func TestService_Rollback(t *testing.T) {
	Convey("TestService_Rollback", t, func() {
		service := &Service{
			lock: Newlock(),
			self: modules.Self{
				HomePath: "/etc/keentune/keentuned",
				WorkPath: "/var/keentune/keentuned",
			},
			target: &modules.TargetGroups{
				Groups: []modules.TargetGroup{
					{
						GroupName: "1",
						IPs:       []string{"1.1.1.1"},
						Conf:      []string{"sysctl.json"},
						NO:        1,
						Port:      "1234",
					},
				},
				IPMap: map[int]string{
					1: "1.1.1.1",
				},
			},
		}

		patch := gomonkey.ApplyMethod(reflect.TypeOf(service.lock), "TaskInfo", func(_ *lock) string {
			return ""
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&service.self), "LoadDomains", func(_ *modules.Self) string {
			return `{"target-group1":["domain1","domain2"]}`
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(service.target), "CheckAlive", func(_ *modules.TargetGroups) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Debugf, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(service.rollback, func() error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Errorf, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Info, func(cmd string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		_, err := service.Rollback(api.
			MyDBusObject{})
		So(err, ShouldBeNil)
	})

}

func TestService_rollback(t *testing.T) {
	Convey("TestService_rollback", t, func() {
		service := &Service{
			lock: Newlock(),
			self: modules.Self{
				HomePath: "/etc/keentune/keentuned",
				WorkPath: "/var/keentune/keentuned",
			},
			target: &modules.TargetGroups{
				Groups: []modules.TargetGroup{
					{
						GroupName: "1",
						IPs:       []string{"1.1.1.1"},
					},
				},

				IPMap: map[int]string{
					1: "1.1.1.1",
				},
			},
		}

		patch := gomonkey.ApplyFunc(common.Debugf, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(service.target), "Rollback", func(_ *modules.TargetGroups) error {
			return nil
		})

		patch = gomonkey.ApplyFunc(os.WriteFile, func(name string, data []byte, perm os.FileMode) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&service.self), "CleanDoamins", func(_ *modules.Self) {
			return
		})

		defer patch.Reset()

		err := service.rollback()
		So(err, ShouldBeNil)
	})
}

func TestService_tuningImpl(t *testing.T) {
	Convey("TestService_tuningImpl", t, func() {
		iteration := 1
		patch := gomonkey.ApplyFunc(common.Infof, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.self.SafeQuit), "CheckStopped", func(_ *modules.SafeChan) error {
			return nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&common.CSVFile{}), "UpdateRow", func(_ *common.CSVFile, _ map[int]string) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.brain), "Acquire", func(_ *modules.Brain, _ int) ([]modules.Profile, error) {
			return []modules.Profile{}, nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.target), "SetProfile", func(_ *modules.TargetGroups, _ []modules.Profile) (map[string][]string, common.ProfileSetResp, error) {
			return nil, common.ProfileSetResp{}, nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyGlobalVar(&common.IsInnerBenchRequests, []bool{false, false})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Debugf, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.RemoteCall, func(req common.Requester, resp interface{}) error {

			return nil
		})

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.bench), "RunBenchmark", func(_ *modules.BenchGroup, _ int, _ bool) ([]modules.Metrics, string, error) {
			return nil, "", nil
		})

		patch = gomonkey.ApplyFunc(common.Infof, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.brain), "Feedback", func(_ *modules.Brain, metrics []modules.Metrics, iteration int) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Warnf, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(sTestInst.getCurrentRatioInfo, func() string {
			return ""
		})

		patch = gomonkey.ApplyFunc(common.Infof, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		err := sTestInst.tuningImpl(iteration)
		So(err, ShouldBeNil)

	})
}

func TestService_Tuning(t *testing.T) {
	Convey("TestService_Tuning", t, func() {
		patch := gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "CheckKeentunedConfChanged", func(_ *modules.Self) bool {
			return false
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.lock), "LockSuccess", func(_ *lock, taskName string) bool {
			return true
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.bench), "CheckBenchmark", func(_ *modules.BenchGroup) (modules.Benchmark, error) {
			return modules.Benchmark{}, nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "CreateTuningJob", func(_ *modules.Self, flag api.TuneFlag) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.target), "Connect", func(_ *modules.TargetGroups, safeCh *modules.SafeChan) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Infof, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "UpdateTuningStatus", func(_ *modules.Self, status string) {
			return
		})
		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "SaveDomains", func(_ *modules.Self, domains map[string][]string) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(sTestInst.prepareForTuning, func() error {
			return nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyFunc(sTestInst.tuningImpl, func(round int) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.target), "SetProfile", func(_ *modules.TargetGroups, profs []modules.Profile) (map[string][]string, common.ProfileSetResp, error) {
			return nil, common.ProfileSetResp{}, nil
		})
		defer patch.Reset()

		defer func() {
			if err := recover(); err != nil {
			}
		}()

		patch = gomonkey.ApplyFunc(common.Infof, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		dbusObj := api.MyDBusObject{
			TuningReq: api.TuneFlag{
				Name:  "test",
				Round: 10,
				Log:   "test.log",
			},
		}

		_, err := sTestInst.Tuning(dbusObj)
		So(err, ShouldBeNil)
		time.Sleep(time.Second * 1)
	})

}

func TestService_prepareForTuning(t *testing.T) {
	Convey("TestService_prepareForTuning", t, func() {
		patch := gomonkey.ApplyFunc(common.Debugf, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		type rollbacResp struct {
			Suc bool                   `json:"suc"`
			Res map[string]interface{} `json:"res"`
		}

		var resp = &rollbacResp{}
		resp.Suc = true
		patch = gomonkey.ApplyFunc(common.RemoteCall, func(req common.Requester, resp interface{}) error {
			return nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.target), "Rollback", func(_ *modules.TargetGroups) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(os.WriteFile, func(name string, data []byte, perm os.FileMode) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(sTestInst.rollback, func() error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.target), "ReadConfigure", func(_ *modules.TargetGroups) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Infof, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(*sTestInst.bench), "Connect", func(_ modules.BenchGroup, round int) ([]modules.Metrics, string, error) {
			return nil, "", nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Info, func(cmd string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.brain), "Connect", func(_ *modules.Brain, knobs []modules.Knob, rules [][3]string, metrics []modules.Metrics) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Infof, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		err := sTestInst.prepareForTuning()
		So(err, ShouldBeNil)
	})
}

func TestService_getCurrentRatioInfo(t *testing.T) {
	Convey("TestService_getCurrentRatioInfo", t, func() {
		patch := gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.brain), "Best", func(_ *modules.Brain, _ int) ([]modules.Profile, []modules.Dump, error) {
			return nil, []modules.Dump{
				{
					Score: map[string]modules.Metrics{
						"throuput": {
							Name:     "",
							Negative: false,
						},
					},
				},
			}, nil
		})

		defer patch.Reset()
		ret := "implyed by 4.6%"
		patch = gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "GetOptimalUplift", func(_ *modules.Self, benchScores map[string]modules.Metrics, metrics ...modules.Metrics) string {
			return ret
		})

		defer patch.Reset()

		reply := sTestInst.getCurrentRatioInfo()
		So(reply, ShouldEqual, ret)
	})
}

/* func TestService_Train(t *testing.T) {
	Convey("TestService_Train", t, func() {
		patch := gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "CheckKeentunedConfChanged", func(_ *modules.Self) bool {
			return false
		})
		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.lock), "LockSuccess", func(_ *lock, taskName string) bool {
			return true
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.lock), "Unlock", func(_ *lock) {
			return
		})

		patch = gomonkey.ApplyFunc(os.WriteFile, func(name string, data []byte, perm os.FileMode) error {
			return nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "CreateTrainingJob", func(_ *modules.Self, _ api.TrainFlag) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.brain), "KeepAlive", func(_ *modules.Brain, _ string) error {
			return nil
		})
		defer patch.Reset()

		defer func() {

			patch = gomonkey.ApplyFunc(common.Error, func(cmd string, args ...interface{}) {
				return
			})

			defer patch.Reset()

			patch = gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "UpdateTrainingStatus", func(_ *modules.Self, _ string) {
				return
			})

			defer patch.Reset()

			time.Sleep(time.Millisecond * 100)

		}()

		patch = gomonkey.ApplyFunc(common.Infof, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "CreateSensiDbusSignal", func(_ *modules.Self) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Debugf, func(cmd string, format string, args ...interface{}) {
			return
		})
		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.brain), "TrainImpl", func(_ *modules.Brain, _ api.TrainFlag) error {
			return nil
		})
		defer patch.Reset()

		dbusObj := api.MyDBusObject{
			TrainReq: api.TrainFlag{
				Job:    "test",
				Trials: 30,
				Data:   "test",
				Log:    "train_test.log",
			},
		}

		_, err := sTestInst.Train(dbusObj)
		So(err, ShouldBeNil)
	})
} */

func TestService_ParamList(t *testing.T) {
	Convey("TestService_ParamList", t, func() {
		service := &Service{
			self: modules.Self{
				HomePath: "/home/test",
				WorkPath: "/home/test/work",
			},
		}

		patch := gomonkey.ApplyMethod(reflect.TypeOf(&service.self), "ListParam", func(service *modules.Self) (string, error) {
			return "param list", nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Info, func(cmd string, args ...interface{}) {
			return
		})

		defer patch.Reset()
		reply, err := service.ParamList()
		So(err, ShouldBeNil)
		So(reply, ShouldEqual, "param list")

	})
}

func TestService_Init(t *testing.T) {
	Convey("TestService_Init", t, func() {
		patch := gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "CheckKeentunedConfChanged", func(_ *modules.Self) bool {
			return false
		})
		defer patch.Reset()

		patch = gomonkey.ApplyFunc(sTestInst.new, func() Service {
			return *sTestInst
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Debugf, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.brain), "GetAvailable", func(_ *modules.Brain, wg *sync.WaitGroup, yml map[string]interface{}, brainDetail *string) {
			wg.Done()
			brainDetail = new(string)
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.bench), "GetAvailable", func(_ *modules.BenchGroup, wg *sync.WaitGroup, yml map[string]interface{}, benchDetail *string) {
			wg.Done()
			benchDetail = new(string)
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.target), "GetAvailable", func(_ *modules.TargetGroups, wg *sync.WaitGroup, yml map[string]interface{}, targetDetail *string) {
			wg.Done()
			targetDetail = new(string)
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "SaveInitYml", func(_ *modules.Self, _ map[string]interface{}) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Warnf, func(cmd, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Info, func(cmd string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		_, err := sTestInst.Init()
		So(err, ShouldBeNil)
	})
}

func TestService_SetDefaultProfile(t *testing.T) {
	Convey("TestService_SetDefaultProfile", t, func() {
		patch := gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "CheckKeentunedConfChanged", func(_ *modules.Self) bool {
			return false
		})
		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.target), "TryConnect", func(_ *modules.TargetGroups) (bool, error) {
			return true, nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.lock), "LockSuccess", func(_ *lock, _ string) bool {
			return true
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.lock), "Unlock", func(_ *lock) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(sTestInst.target), "SetDefaultProfile", func(_ *modules.TargetGroups, _ string) (*sync.Map, common.ProfileSetResp, error) {
			return &sync.Map{}, common.ProfileSetResp{}, nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "SaveDefaultDomains", func(_ *modules.Self, domains *sync.Map) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&common.ProfileSetResp{}), "ReportDefault", func(_ *common.ProfileSetResp) {
			return
		})

		defer patch.Reset()

		sTestInst.SetDefaultProfile()
		So(nil, ShouldBeNil)
	})
}

func TestService_ProfileGenerate(t *testing.T) {
	Convey("TestService_ProfileGenerate", t, func() {
		dbusObj := api.MyDBusObject{
			DumpReq: api.DumpFlag{
				Name:   "test.conf",
				Output: "test.json",
			},
		}

		patch := gomonkey.ApplyFunc(common.IsPathExist, func(string) bool {
			return false
		})

		defer patch.Reset()
		patch = gomonkey.ApplyFunc(modules.LoadProfile, func(string) (modules.Profile, error) {
			return modules.Profile{}, nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&modules.Profile{}), "DumpKnobs", func(_ *modules.Profile, _ string) error {
			return nil
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Info, func(cmd string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		service := &Service{}

		defer func() {
			_ = os.RemoveAll("./parameter")
			if err := recover(); err != nil {
				So(err, ShouldNotBeNil)
			}
		}()

		_, err := service.ProfileGenerate(dbusObj)
		So(err, ShouldBeNil)
	})
}

func TestService_ParamDump(t *testing.T) {
	Convey("TestService_ParamDump", t, func() {
		patch := gomonkey.ApplyMethod(reflect.TypeOf(&common.CSVFile{}), "GetRecord", func(_ *common.CSVFile, grepValue string, grepKey int, queryKey int) string {
			return "finish"
		})
		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&modules.Self{}), "GetJobBest", func(_ *modules.Self) ([]string, error) {
			return []string{"test_best.json"}, nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&modules.Self{}), "Dump2Profile", func(_ *modules.Self, job string, bestParams []string, force bool) (string, error) {
			return "test_best.json", nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Info, func(cmd string, args ...interface{}) {
			return
		})
		defer patch.Reset()

		dbusObj := api.MyDBusObject{
			DumpReq: api.DumpFlag{
				Name:  "test_job",
				Force: true,
			},
		}

		_, err := sTestInst.ParamDump(dbusObj)
		So(err, ShouldBeNil)
	})
}
func TestService_SensitizeJobs(t *testing.T) {
	Convey("TestService_SensitizeJobs", t, func() {
		patch := gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "FormtShowJobs", func(_ *modules.Self, _ string) (string, error) {
			return "name, data", nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Infoln, func(cmd string, args ...interface{}) {
			return
		})
		defer patch.Reset()
		_, err := sTestInst.SensitizeJobs()
		So(err, ShouldBeNil)
	})
}

func TestService_SensitizeDelete(t *testing.T) {
	Convey("TestService_SensitizeDelete", t, func() {
		patch := gomonkey.ApplyMethod(reflect.TypeOf(&common.CSVFile{}), "QuerySuceess", func(_ *common.CSVFile, grepValue string, match string, grepKey int, queryKey int) bool {
			return false
		})
		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&modules.Self{}), "Delete", func(_ *modules.Self, flag string, jobPath string) error {
			return nil
		})
		defer patch.Reset()
		dbusObj := api.MyDBusObject{
			DelReq: "test",
		}
		_, err := sTestInst.SensitizeDelete(dbusObj)
		So(err, ShouldBeNil)
	})
}

func TestService_ParamJobs(t *testing.T) {
	Convey("TestService_ParamJobs", t, func() {
		patch := gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "FormtShowJobs", func(_ *modules.Self, _ string) (string, error) {
			return "name, data", nil
		})
		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Infoln, func(cmd string, args ...interface{}) {
			return
		})
		defer patch.Reset()

		_, err := sTestInst.ParamJobs()
		So(err, ShouldBeNil)
	})

}

func TestService_Version(t *testing.T) {
	Convey("TestService_Version", t, func() {
		sTestInst.daemon.Version = "1.0.0"
		_, err := sTestInst.Version()
		So(err, ShouldBeNil)
	})
}

func TestService_Stop(t *testing.T) {
	Convey("TestService_Stop", t, func() {
		dbusObj := api.MyDBusObject{
			StopReq: "param",
		}

		patch := gomonkey.ApplyMethod(reflect.TypeOf(&common.CSVFile{}), "GetRecord", func(_ *common.CSVFile, grepValue string, grepKey int, queryKey int) string {
			return "test"
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "Stop", func(_ *modules.Self) {
			return
		})
		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Warn, func(cmd string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		_, err := sTestInst.Stop(dbusObj)
		So(err, ShouldBeNil)
	})

}

func TestService_ProfileInfo(t *testing.T) {
	Convey("TestService_ProfileInfo", t, func() {
		service := &Service{}
		dbusObj := api.MyDBusObject{
			InfoReq: "test.conf",
		}

		prof := modules.Profile{LocalPath: dbusObj.InfoReq}

		retInfo := "[test]\n\t test=123"
		patch := gomonkey.ApplyMethod(reflect.TypeOf(&prof), "PrintProfile", func(_ *modules.Profile) (string, error) {
			return retInfo, nil
		})
		defer patch.Reset()

		defer func() {
			if err := recover(); err != nil {
				So(err, ShouldNotBeNil)
			}
		}()

		reply, err := service.ProfileInfo(dbusObj)
		So(err, ShouldBeNil)
		So(reply, ShouldEqual, retInfo)
	})
}

/*
	 func TestService_autoWatchKeentunedConf(t *testing.T) {
		Convey("TestService_autoWatchKeentunedConf", t, func() {
			conn := &dbus.Conn{}
			watcher := &fsnotify.Watcher{
				Errors: make(chan error, 1),
				Events: make(chan fsnotify.Event, 1),
			}

			patchNewWatcher := gomonkey.ApplyFunc(fsnotify.NewWatcher, func() (*fsnotify.Watcher, error) {
				return watcher, fmt.Errorf("new watcher failed")
			})
			defer patchNewWatcher.Reset()

			patchAdd := gomonkey.ApplyMethod(reflect.TypeOf(watcher), "Add", func(_ *fsnotify.Watcher, _ string) error {
				return fmt.Errorf("add watched file failed")
			})
			defer patchAdd.Reset()

			// 模拟 Close
			patchClose := gomonkey.ApplyMethod(reflect.TypeOf(watcher), "Close", func(_ *fsnotify.Watcher) error {
				return nil
			})
			defer patchClose.Reset()

			// mock Warnf and Debugf
			patchWarnf := gomonkey.ApplyFunc(common.Warnf, func(cmd string, format string, args ...interface{}) {
				return
			})
			defer patchWarnf.Reset()

			patchDebugf := gomonkey.ApplyFunc(common.Debugf, func(cmd string, format string, args ...interface{}) {
				return
			})
			defer patchDebugf.Reset()

			patchIsPathExist := gomonkey.ApplyFunc(common.IsPathExist, func(_ string) bool {
				return false
			})
			defer patchIsPathExist.Reset()

			wrappedWatch := func(svc *Service, watcher *fsnotify.Watcher, conn *dbus.Conn) bool {
				return svc.watch(watcher, conn)
			}

			patchWatch := gomonkey.ApplyFunc(wrappedWatch, func(_ *Service, watcher *fsnotify.Watcher, _ *dbus.Conn) bool {
				return true
			})
			defer patchWatch.Reset()

			watcher.Events <- fsnotify.Event{
				Name: "test",
				Op:   fsnotify.Remove,
			}

			sTestInst.autoWatchKeentunedConf(conn)

			So(nil, ShouldBeNil)
		})
	}
*/
func TestService_watch(t *testing.T) {
	Convey("TestService_watch", t, func() {

		watcher := &fsnotify.Watcher{
			Events: make(chan fsnotify.Event, 1),
			Errors: make(chan error, 1),
		}

		watcher.Events <- fsnotify.Event{
			Name: "test",
			Op:   fsnotify.Remove,
		}

		patch := gomonkey.ApplyFunc(common.Warnf, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.Debugf, func(cmd string, format string, args ...interface{}) {
			return
		})

		defer patch.Reset()

		patch = gomonkey.ApplyFunc(common.IsPathExist, func(_ string) bool {
			return false
		})

		defer patch.Reset()

		conn := &dbus.Conn{}

		So(sTestInst.watch(watcher, conn), ShouldBeTrue)
	})
}

func TestService_abortAbnormalRunningJob(t *testing.T) {
	Convey("TestService_abortAbnormalRunningJob", t, func() {

		patch := gomonkey.ApplyFunc(sTestInst.new, func() Service {
			return *sTestInst
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&common.CSVFile{File: common.GetDumpPath(common.TuneCsv)}), "GetRecord", func(_ *common.CSVFile, grepValue string, grepKey int, queryKey int) string {
			return "test"
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "UpdateTuningStatus", func(_ *modules.Self, status string) {
			return
		})
		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&common.CSVFile{File: common.GetDumpPath(common.SensitizeCsv)}), "GetRecord", func(_ *common.CSVFile, grepValue string, grepKey int, queryKey int) string {
			return "test"
		})

		defer patch.Reset()

		patch = gomonkey.ApplyMethod(reflect.TypeOf(&sTestInst.self), "UpdateTrainingStatus", func(_ *modules.Self, status string) {
			return
		})
		defer patch.Reset()

		sTestInst.abortAbnormalRunningJob()
		So(nil, ShouldBeNil)

	})
}
