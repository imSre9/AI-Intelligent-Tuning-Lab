package main

import (
	"fmt"
	"keentuned/common"
	"os"
	"os/signal"
	"syscall"

	"github.com/godbus/dbus/v5"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("keentuned daemon panic", r)
		}
	}()

	service, err := CreateService()
	if err != nil {
		fmt.Printf("create service failed, %v\n", err)
		return
	}

	common.InitLog()

	mkWorkDir()

	conn, err := dbus.SystemBus()
	if err != nil {
		common.Errorf("", "create system Bus connection %v\n", err)
		return
	}

	defer conn.Close()

	reply, err := conn.RequestName(uniqueIdentifier, dbus.NameFlagDoNotQueue)
	if err != nil {
		common.Errorf("", "connect keentune service name failed, %v\n", err)
		return
	}

	if reply != dbus.RequestNameReplyPrimaryOwner {
		common.Errorf("", "keentuned process is running, you can manually kill it if necessary")
		return
	}

	conn.Export(service, dbus.ObjectPath(servicePath), uniqueIdentifier)

	// watch keentuned conf changed automatically
	go service.autoWatchKeentunedConf(conn)

	// change job status  when abnormal running
	go service.abortAbnormalRunningJob()

	fmt.Printf("%v keentuned is running, bind port on %v...\n", common.OKFlag, common.Daemon.Port)
	common.Infof("", "keentuned is running, bind port on %v...", common.Daemon.Port)

	go service.SetDefaultProfile()

	go service.ShowStart()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGINT)

	// graceful shutdown
	go func() {
		sig := <-quit
		fmt.Printf("keentuned force quit by '%v' signal\n", sig)
		common.Info("", "keentuned is interrupted")
		_, _, _ = service.brain.End(len(service.target.Groups), true)

		conn.Export(nil, dbus.ObjectPath(servicePath), uniqueIdentifier)

		if sig == syscall.SIGTERM {
			os.Exit(0)
		} else {
			os.Exit(1)
		}
	}()

	serveHTTP()
}

func mkWorkDir() {
	if !common.IsPathExist(common.GetProfileWorkPath("")) {
		os.MkdirAll(common.GetProfileWorkPath(""), os.ModePerm)
	}

	if !common.IsPathExist(common.GetTempPath("")) {
		os.MkdirAll(common.GetTempPath(""), os.ModePerm)
	}
	if !common.IsPathExist(common.GetTuningPath("")) {
		os.MkdirAll(common.GetTuningPath(""), os.ModePerm)
	}

	if !common.IsPathExist(common.GetSensitizePath("")) {
		os.MkdirAll(common.GetSensitizePath(""), os.ModePerm)
	}

	tuningCsv := common.GetDumpPath(common.TuneCsv)
	if !common.IsPathExist(tuningCsv) {
		tuningCF := &common.CSVFile{
			File: tuningCsv,
		}
		err := tuningCF.CreatCSV(common.TuneJobHeader)
		if err != nil {
			fmt.Printf("%v create tuning jobs csv file: %v", common.ErrFlag, err)
			os.Exit(1)
		}
	}

	sensitizeCsv := common.GetDumpPath(common.SensitizeCsv)
	if !common.IsPathExist(sensitizeCsv) {
		sensitivityCF := &common.CSVFile{
			File: sensitizeCsv,
		}
		err := sensitivityCF.CreatCSV(common.SensitizeJobHeader)
		if err != nil {
			fmt.Printf("%v create sensitize jobs csv file: %v", common.ErrFlag, err)
			os.Exit(1)
		}
	}

	activeConf := common.GetProfileWorkPath("active.conf")
	if !common.IsPathExist(activeConf) {
		fp, _ := os.Create(activeConf)
		if fp != nil {
			fp.Close()
		}
	}
}
