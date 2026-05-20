package main

import (
	"fmt"
	"keentuned/api"
	"keentuned/common"
	"keentuned/modules"
	"os"
	"path"
	"strings"

	"sync"

	"sync/atomic"

	"net"

	"github.com/fsnotify/fsnotify"
	"github.com/go-ini/ini"
	"github.com/godbus/dbus/v5"
)

var service *Service

const (
	uniqueIdentifier = "com.keentune.Service"
	servicePath      = "/com/keentune/Service/Service"
)

type Service struct {
	daemon common.DaemonConfig
	brain  *modules.Brain
	target *modules.TargetGroups
	bench  *modules.BenchGroup
	self   modules.Self
	lock   *lock
}

type lock struct {
	state int32      // store lock state, 0:unlocked, 1:locked
	mu    sync.Mutex //
	name  string     // store taskName
}

// Newlock create a lock
func Newlock() *lock {
	return &lock{}
}

// Lock try to lock and store taskName
func (l *lock) LockSuccess(taskName string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if atomic.CompareAndSwapInt32(&l.state, 0, 1) {
		l.name = taskName
		return true
	}

	return false
}

// Unlock freee lock and clear taskName
func (l *lock) Unlock() {
	l.mu.Lock()
	defer l.mu.Unlock()
	atomic.StoreInt32(&l.state, 0)
	l.name = ""
}

// TaskInfo ...
func (l *lock) TaskInfo() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.name
}

// load keentuned.conf, return Service object
func CreateService() (*Service, error) {
	service = &Service{}
	cfg, err := ini.InsensitiveLoad(common.KeentunedConfigFile)
	if err != nil {
		return service, err
	}

	cxt, err := common.LoadContext(cfg)
	if err != nil {
		return service, err
	}

	service.daemon = cxt.DaemonConfig

	brainConf := cxt.BrainConfig
	brainInst := modules.Brain{
		IP:            brainConf.IP,
		Port:          brainConf.Port,
		TuningAlgo:    brainConf.Algorithm,
		SensitizeAlgo: brainConf.Explainer,
		HeartbeatTime: int(service.daemon.HeartbeatTime),
		Timeout:       int(service.daemon.SensTimeout),
	}

	tagetConf := cxt.TarGrpConfig
	targetInst := modules.TargetGroups{}
	targetInst.IPMap = map[int]string{}
	ipIdx := 1
	targetInst.HeartbeatTime = int(service.daemon.HeartbeatTime)

	for _, group := range tagetConf.Groups {
		targetInst.Groups = append(targetInst.Groups, modules.TargetGroup{
			IPs:       group.IPs,
			Port:      group.Port,
			NO:        group.ID,
			GroupName: group.GroupName,
			Conf:      strings.Split(group.ParamConf, ","),
		})

		for _, ip := range group.IPs {
			targetInst.IPMap[ipIdx] = ip
			ipIdx++
		}
	}

	benchConfig := cxt.BenchGrpConfig
	benchInst := modules.BenchGroup{}

	benchInst.IPs = benchConfig.SrcIPs // set multi bench ips
	benchInst.DestIP = benchConfig.DestIP
	benchInst.Port = benchConfig.SrcPort
	benchInst.HeartbeatTime = int(service.daemon.HeartbeatTime)
	benchInst.Timeout = int(service.daemon.BenchTimeout)
	benchInst.BenchConf = benchConfig.BenchConf
	benchInst.Benchmark.ScriptPath = benchConfig.Benchmark.FilePath

	service.bench = &benchInst
	service.brain = &brainInst
	service.target = &targetInst

	service.lock = Newlock()

	service.self.StoreKeenTunedConfMD5()

	return service, nil
}

func (service *Service) new() Service {
	inst := Service{}
	inst.bench = &modules.BenchGroup{}
	inst.brain = &modules.Brain{}
	inst.target = &modules.TargetGroups{}

	inst.daemon = service.daemon

	var wg = sync.WaitGroup{}

	wg.Add(3)
	go func() {
		defer wg.Done()
		_ = common.ConvertoDest(service.bench, inst.bench)
	}()

	go func() {
		defer wg.Done()
		_ = common.ConvertoDest(service.brain, inst.brain)
	}()

	go func() {
		defer wg.Done()
		_ = common.ConvertoDest(service.target, inst.target)
	}()

	wg.Wait()

	return inst
}

func (service *Service) reload() error {
	var err error
	service, err = CreateService()
	if err != nil {
		return fmt.Errorf("reload keentuned.conf err, %v", err)
	}

	return nil
}

func (service *Service) ParamDelete(dbusObj api.MyDBusObject) (string, *dbus.Error) {
	name := dbusObj.DelReq
	var retMsg string

	tuningJobCSV := &common.CSVFile{
		File: common.GetDumpPath(common.TuneCsv),
	}

	if tuningJobCSV.QuerySuceess(name, common.Run, common.TuneNameIdx, common.TuneStatusIdx) {
		retMsg = fmt.Sprintf("Auto-tuning job %v is running, use 'keentune param stop' to shutdown.\n", name)

		common.Warn("", retMsg)

		retMsg = fmt.Sprintf("%v %v\n", common.WarningFlag, retMsg)
		return retMsg, nil
	}

	inst := service.new()

	err := inst.brain.CheckAvailable()
	if err != nil {
		retMsg = "brain client is offline, please get it ready"
		common.Error("", retMsg)
		retMsg = fmt.Sprintf("%v %v\n", common.ErrFlag, retMsg)
		return retMsg, nil
	}

	err = inst.brain.SensitizeDelete(name)
	if err != nil {
		common.Error("", err.Error())
		retMsg = fmt.Sprintf("%v %v\n", common.ErrFlag, err.Error())
		return retMsg, nil
	}

	err = inst.self.Delete("param", common.GetTuningPath(name))
	if err != nil {
		common.Error("", err.Error())
		return fmt.Sprintf("%v Delete job '%v' failed, %v\n", common.ErrFlag, name, err), nil
	}

	retMsg = fmt.Sprintf("%v %v delete successfully", common.OKFlag, name)
	common.Info("", retMsg)
	return fmt.Sprintln(retMsg), nil
}

// ProfileList run profile list
func (service *Service) ProfileList() (string, *dbus.Error) {
	var replyInfo string
	daemon := &common.DaemonConfig{
		Home:     service.daemon.Home,
		DumpHome: service.daemon.DumpHome,
	}

	listInfo, warningInfo, err := daemon.ListProfile()
	if err != nil {
		common.Error("", err)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, err), nil
	}

	replyInfo = listInfo
	common.Info("", strings.TrimSuffix(listInfo, "\n"))

	if warningInfo != "" {
		common.Warn("", warningInfo)
		replyInfo += fmt.Sprintf("\n%v%v", common.WarningFlag, strings.TrimPrefix(warningInfo, "\t"))
	}

	return replyInfo, nil
}

func (service *Service) ProfileDelete(dbusObj api.MyDBusObject) (string, *dbus.Error) {
	name := dbusObj.DelReq
	self := &modules.Self{
		HomePath: service.daemon.Home,
		WorkPath: service.daemon.DumpHome,
	}

	filePath, err := self.CheckDeletedProfile(name)
	if err != nil {
		common.Error("", err)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, strings.TrimPrefix(err.Error(), "\t")), nil
	}

	prof := modules.Profile{LocalPath: filePath}
	err = prof.DeleteProfile()
	if err != nil {
		common.Error("", err)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, err), nil
	}

	msg := fmt.Sprintf("%v %v delete successfully", common.OKFlag, name)
	common.Info("", msg)
	return fmt.Sprintln(msg), nil
}

// runing in goroutine
func (service *Service) ProfileSet(dbusObj api.MyDBusObject) (string, *dbus.Error) {
	var msg string
	needLock := true
	if !service.lock.LockSuccess("profile set") {
		jobName := service.lock.TaskInfo()
		if !strings.Contains(jobName, "sensitivity") {
			msg = fmt.Sprintf("another task '%v' is running, please wait for it to complete or stop it.", service.lock.TaskInfo())
			common.Error("", msg)
			return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
		}

		needLock = false
	}

	if needLock {
		defer service.lock.Unlock()
	}

	profilenames := dbusObj.SettingReq
	inst := service.new()

	if len(inst.target.Groups) != len(profilenames) {
		msg = fmt.Sprintf("setted profiles does not match the count of groups, get %v, expected %v", len(profilenames), len(inst.target.Groups))
		common.Error("", msg)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
	}

	if _, err := inst.self.CheckProfileRepeated(profilenames); err != nil {
		msg = fmt.Sprintf("profile repeated and please specify a more accurate path, details:\n%v", err)
		common.Error("", msg)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
	}

	if err := inst.target.CheckAlive(); err != nil {
		msg := fmt.Sprintf("check agent alive failed, %v", err)
		common.Error("", msg)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
	}

	if err := inst.rollback(); err != nil {
		msg := fmt.Sprintf("rollback before setting failed, %v", err)
		common.Error("", msg)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
	}

	var profiles = make([]modules.Profile, len(profilenames))

	for idx, profilename := range profilenames {
		if profilename != "" {
			profile, err := modules.LoadProfile(profilename)
			if err != nil {
				common.Error("", err)
				return fmt.Sprintf("%v Load Profile %v failed, %v\n", common.ErrFlag, profilename, err), nil
			}

			profiles[idx] = profile
		}
	}

	domains, resp, err := inst.target.SetProfile(profiles)
	if err != nil {
		common.Infof("", "[-] Profile Result (Auto Settings)\n%v", err)
		return fmt.Sprintf("%v\n%v\n", common.ColorString("red", "[-] Profile Result (Auto Settings)"), strings.TrimSuffix(err.Error(), "\n")), nil
	}

	err = inst.target.UpdateActiveFile(profilenames)
	if err != nil {
		common.Error("", err)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, err), nil
	}

	inst.self.SaveDomains(domains)

	return resp.Report(), nil
}

// Rollback ...
func (service *Service) Rollback(dbusObj api.MyDBusObject) (string, *dbus.Error) {
	runningJob := service.lock.TaskInfo()
	hasSettingJob := strings.Contains(runningJob, "tuning") || strings.Contains(runningJob, "set")

	if hasSettingJob {
		msg := fmt.Sprintf("rollback operation does not support, job %v is running", runningJob)
		common.Error("", msg)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
	}

	parentCmd := dbusObj.RollbackReq
	inst := service.new()

	if inst.self.LoadDomains() == "" {
		common.Warnf("", "All Targets No Need to Rollback")
		return fmt.Sprintf("%v %v\n", common.WarningFlag, "All Targets No Need to Rollback"), nil
	}

	if err := inst.target.CheckAlive(); err != nil {
		common.Errorf("", "check target alive failed, %v", err)
		return fmt.Sprintf("%v check target alive failed, %v\n", common.ErrFlag, err), nil
	}

	err := inst.rollback()
	if err != nil {
		common.Errorf("", "%v rollback failed, %v", parentCmd, err)
		return fmt.Sprintf("%v %v rollback failed, %v\n", common.ErrFlag, parentCmd, err), nil
	}

	msg := fmt.Sprintf("%v %v rollback finished.", common.OKFlag, parentCmd)
	common.Info("", msg)
	return fmt.Sprintln(msg), nil
}

func (service *Service) rollback() error {
	err := service.target.Rollback()
	if err != nil {
		return fmt.Errorf("rollback failed, %v", err)
	}

	fileName := common.GetProfileWorkPath("active.conf")
	err = os.WriteFile(fileName, []byte{}, os.ModePerm)
	if err != nil {
		return fmt.Errorf("Update active file failed, err:%v", err)
	}

	service.self.CleanDoamins()
	return nil
}

func (service *Service) tuningImpl(iteration int) error {
	common.Infof(common.ParamTune, "\nStep%v. Start tuning, total iteration is %v.\n\n", service.self.IncreaseStep(), iteration)

	updateInfo := map[int]string{
		common.TuneNameIdx: service.brain.Job,
	}

	for i := 0; i < iteration; i++ {
		err := service.self.SafeQuit.CheckStopped()
		if err != nil {
			return fmt.Errorf("tuning ahead stopped at '%v' iteration", i+1)
		}

		updateInfo[common.TuneCurRoundIdx] = fmt.Sprint(i + 1)

		tuningCSV := &common.CSVFile{
			File: common.GetDumpPath(common.TuneCsv),
		}

		err = tuningCSV.UpdateRow(updateInfo)
		if err != nil {
			common.Warnf(common.ParamTune, "update tuning iteration %v record failed: %v", i+1, err)
		}

		profiles, err := service.brain.Acquire(len(service.target.Groups))
		if err != nil {
			return err
		}

		// No need to call rollback and backup api explicitly
		// KeenTune-target will rollback before setting new profile in 3.0
		if _, _, err := service.target.SetProfile(profiles); err != nil {
			return err
		}

		// common.Debugf(common.ParamTune, "Step%v. loop %vth set commonuration details: %v", service.self.Step, i+1, applySummary)

		metrics, benchSummary, err := service.bench.RunBenchmark(int(service.daemon.TuningRound), false)
		if err != nil {
			return err
		}

		// benchmark result
		common.Infof(common.ParamTune, "[Iteration %v] Benchmark result: %v", i+1, benchSummary)

		if err := service.brain.Feedback(metrics, i); err != nil {
			return err
		}

		// analyze the result
		common.Infof(common.ParamTune, "\tCurrent optimal iteration: %v\n", service.getCurrentRatioInfo())
	}

	return nil
}

// Tuning ...
func (service *Service) Tuning(dbusObj api.MyDBusObject) (string, *dbus.Error) {
	flag := dbusObj.TuningReq
	errPreffix := common.ErrFlag + " "
	InfoPrefix := common.OKFlag + " "

	if err := service.self.CheckTuningJobRepeated(flag); err != nil {
		common.Error("", err)
		return fmt.Sprintln(errPreffix + err.Error()), nil
	}

	// 1. check and reload service if keentuned.conf changed
	if service.self.CheckKeentunedConfChanged() {
		if service.lock.TaskInfo() != "" {
			msg := fmt.Sprintf("find configuration file have changed, but another task '%v' is running, please wait for it to complete or stop it.", service.lock.TaskInfo())
			common.Error("", msg)
			return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
		}

		err := service.reload()
		if err != nil {
			common.Error("", err)
			return fmt.Sprintln(errPreffix + err.Error()), nil
		}
	}

	// 2. try lock
	if !service.lock.LockSuccess("tuning " + flag.Name) {
		// Confirm that there is indeed a task running by csv file
		taskInfo := service.lock.TaskInfo()
		if service.self.HasJobRunning(taskInfo) {
			msg := fmt.Sprintf("another task '%v' is running, please wait for it to complete or stop it.", taskInfo)
			common.Error("", msg)
			return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
		}

		// Release fake lock and try lock again
		service.lock.Unlock()
		if !service.lock.LockSuccess("tuning " + flag.Name) {
			common.Errorf("", "try lock failed by second time, another job '%v' is running", service.lock.TaskInfo())
			return fmt.Sprintf("%v try lock failed by second time, another job '%v' is running\n", common.ErrFlag, service.lock.TaskInfo()), nil
		}
	}

	var err error
	inst := service.new()

	defer func() {
		if err != nil {
			service.lock.Unlock()
			inst.self.UpdateTuningStatus(common.Err)
		}
	}()

	inst.brain.Job = flag.Name
	inst.brain.Iteration = flag.Round
	inst.self.TuningAlgo = inst.brain.TuningAlgo
	inst.self.Job = flag.Name
	inst.self.Verbose = flag.Verbose
	common.ParamTune = "param tune" + ":" + flag.Log

	// 3. get and check benchmark.json
	inst.bench.Benchmark, err = inst.bench.CheckBenchmark()
	if err != nil {
		common.Errorf("", "check benchmark script failed, %v", err)
		return fmt.Sprintf("%v check benchmark script failed, %v", common.ErrFlag, err.Error()), nil
	}

	// 4. create tuning job by self
	err = inst.self.CreateTuningJob(flag)
	if err != nil {
		common.Errorf("", "create tuning job failed, %v", err)
		return fmt.Sprintln(errPreffix + err.Error()), nil
	}

	safeCh := modules.NewSafeChan()
	inst.bench.SafeQuit = safeCh
	inst.brain.SafeQuit = safeCh
	inst.self.SafeQuit = safeCh

	// 5. connect to target and get its configure
	err = inst.target.Connect(safeCh)
	if err != nil {
		common.Error(common.ParamTune, err)
		return fmt.Sprintln(errPreffix + err.Error()), nil
	}

	common.Infof(common.ParamTune, "Step1. Parameter auto tuning start, using algorithm = %v.\n", inst.brain.TuningAlgo)

	// 6. runing in goroutine
	go func() {
		var err error
		defer func() {
			defer service.lock.Unlock()
			common.TuningServiceFinish <- true
			if err != nil {
				_ = inst.target.Rollback()
				if strings.Contains(err.Error(), "ahead stopped") {
					inst.self.UpdateTuningStatus(common.Stop)
					common.Info(common.ParamTune, "parameter optimization job abort!")
					return
				}

				common.Error(common.ParamTune, err)
				inst.self.UpdateTuningStatus(common.Err)
				return
			}
			inst.self.UpdateTuningStatus(common.Finish)
			inst.self.SaveDomains(inst.target.Domains)
		}()

		err = inst.prepareForTuning()
		if err != nil {
			err = fmt.Errorf("prepare for tuning failed %v", err)
			return
		}

		if err = inst.tuningImpl(flag.Round); err != nil {
			err = fmt.Errorf("tuning imply failed %v", err)
			return
		}

		bestProfiles, dumps, err := inst.brain.End(len(inst.target.Groups), false)
		if err != nil {
			err = fmt.Errorf("end brain failed %v", err)
			return
		}

		inst.self.DumpBest(flag.Name, dumps)

		if _, _, err = inst.target.SetProfile(bestProfiles); err != nil {
			err = fmt.Errorf("set best profile failed %v", err)
			return
		}

		common.Infof(common.ParamTune, "\nStep%v. Tuning is finished, checking benchmark score of best commonuration.\n\n", inst.self.IncreaseStep())

		metrics, benchSummary, err := inst.bench.RunBenchmark(int(inst.daemon.TuningRound), false)
		if err != nil {
			err = fmt.Errorf("run benchmark after best configuration setted failed %v", err)
			return
		}

		common.Infof(common.ParamTune, "[BEST] Benchmark result: %v\n", benchSummary)

		common.Infof(common.ParamTune, "[BEST] Tuning improvement: %v\n", inst.self.GetOptimalUplift(dumps[0].Score, metrics...))

	}()

	okInfo := fmt.Sprintln(InfoPrefix + "Running Param Tune Success.")
	return okInfo, nil
}

func (service *Service) prepareForTuning() error {
	err := service.rollback()
	if err != nil {
		return fmt.Errorf("rollback target before tuning failed, %v", err)
	}

	// get configure in the environment
	err = service.target.ReadConfigure()
	if err != nil {
		return fmt.Errorf("read target configure failed, %v", err)
	}

	common.Infof(common.ParamTune, "\nStep%v. Run benchmark as baseline:", service.self.IncreaseStep(1))

	// connect to bench and get baseline
	metrics, benchSummary, err := service.bench.Connect(int(service.daemon.BaselineRound))
	if err != nil {
		return err
	}

	common.Info(common.ParamTune, benchSummary)

	// connect to brain and initialize tuning
	knobs := service.target.Knob
	rules := service.target.Rules
	if err := service.brain.Connect(knobs, rules, metrics); err != nil {
		common.Errorf(common.ParamTune, "connect brain failed %v", err)
		_, _, err = service.brain.End(len(service.target.Groups), true)
		if err != nil {
			common.Errorf(common.ParamTune, "end brain failed %v", err)
		}

		return fmt.Errorf("connect brain failed %v", err)
	}

	common.Infof(common.ParamTune, "\nStep%v. AI Engine is ready.", service.self.IncreaseStep())

	return nil
}

func (service *Service) getCurrentRatioInfo() string {
	_, dumps, err := service.brain.Best(len(service.target.Groups))
	if err != nil {
		common.Warnf(common.ParamTune, "get best profile failed %v", err)
		return ""
	}

	return service.self.GetOptimalUplift(dumps[0].Score)
}

// Train ...
func (service *Service) Train(dbusObj api.MyDBusObject) (string, *dbus.Error) {
	var retMsg string
	flag := dbusObj.TrainReq

	if err := service.self.CheckTrainingJobRepeated(flag); err != nil {
		common.Error("", err)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, err.Error()), nil
	}

	// check keentuned.conf changed and reload service
	if service.self.CheckKeentunedConfChanged() {
		if service.lock.TaskInfo() != "" {
			msg := fmt.Sprintf("find configuration file have changed, but another task '%v' is running, please wait for it to complete or stop it.", service.lock.TaskInfo())
			common.Error("", msg)
			return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
		}

		err := service.reload()
		if err != nil {
			common.Error("", err)
			return fmt.Sprintf("%v %v\n", common.ErrFlag, err.Error()), nil
		}
	}

	// set task mutex lock
	if !service.lock.LockSuccess("sensitivity " + flag.Job) {
		// Confirm that there is indeed a task running by csv file
		taskInfo := service.lock.TaskInfo()
		if service.self.HasJobRunning(taskInfo) {
			msg := fmt.Sprintf("another task '%v' is running, please wait for it to complete or stop it.", taskInfo)
			common.Error("", msg)
			return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
		}

		// Release fake lock and try lock again
		service.lock.Unlock()
		if !service.lock.LockSuccess("sensitivity " + flag.Job) {
			common.Errorf("", "try lock failed by second time, another job '%v' is running", service.lock.TaskInfo())
			return fmt.Sprintf("%v try lock failed by second time, another job '%v' is running\n", common.ErrFlag, service.lock.TaskInfo()), nil
		}
	}

	var err error
	inst := service.new()

	defer func() {
		if err != nil {
			service.lock.Unlock()
			inst.self.UpdateTrainingStatus(common.Err)
		}
	}()

	safeCh := modules.NewSafeChan()
	inst.self.SafeQuit = safeCh
	inst.brain.SafeQuit = safeCh
	inst.self.Job = flag.Job
	inst.self.TrainingAlgo = inst.brain.SensitizeAlgo
	common.SensitizeTrain = "sensitize train" + ":" + flag.Log

	// check data
	if err = inst.self.CreateTrainingJob(flag); err != nil {
		common.Errorf("", "create training job failed, %v", err)
		retMsg = fmt.Sprintf("%v %v\n", common.ErrFlag, err.Error())
		return retMsg, nil
	}

	// check brain keep alive and data is ready
	if err = inst.brain.KeepAlive(flag.Data); err != nil {
		common.Error(common.SensitizeTrain, err)
		retMsg = fmt.Sprintf("%v %v\n", common.ErrFlag, err.Error())
		return retMsg, nil
	}

	defer func() {
		if err != nil {
			common.TrainingServiceFinish <- true
			common.Errorf(common.SensitizeTrain, retMsg)
		}
	}()

	// do training by goroutine
	go func() {
		var err error
		defer func() {
			defer service.lock.Unlock()
			common.TrainingServiceFinish <- true
			if err != nil {
				if strings.Contains(err.Error(), "ahead stopped") {
					inst.self.UpdateTrainingStatus(common.Stop)
					common.Info(common.SensitizeTrain, "sensibility identification job abort!")
					return
				}

				inst.self.UpdateTrainingStatus(common.Err)
				common.Error(common.SensitizeTrain, err.Error())
				return
			}
			inst.self.UpdateTrainingStatus(common.Finish)
		}()

		common.Infof(common.SensitizeTrain, "Step1. Sensitize train data '%v' start, and algorithm is %v.", flag.Data, inst.brain.SensitizeAlgo)

		if err = inst.brain.TrainImpl(flag); err != nil {
			return
		}

	}()

	retMsg = fmt.Sprintf("%v Running Sensitize Train Success.\n", common.OKFlag)
	return retMsg, nil
}

// ParamList ... run param list
func (service *Service) ParamList() (string, *dbus.Error) {
	self := &modules.Self{
		HomePath: service.daemon.Home,
		WorkPath: service.daemon.DumpHome,
	}

	result, err := self.ListParam()

	if err != nil {
		if result == "" {
			common.Error("", err)
			return fmt.Sprintf("%v %v", common.ErrFlag, err), nil
		}

		common.Errorf("", "%v\n%v", result, err)
		return fmt.Sprintf("%v %v\n%v\n", common.ErrFlag, result, err), nil
	}

	common.Info("", result)

	return result, nil
}

func (service *Service) Init() (string, *dbus.Error) {
	// check keentuned.conf changed and reload service
	if service.self.CheckKeentunedConfChanged() {
		if service.lock.TaskInfo() != "" {
			msg := fmt.Sprintf("find configuration file have changed, but another task '%v' is running, please wait for it to complete or stop it.", service.lock.TaskInfo())
			common.Error("", msg)
			return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
		}

		err := service.reload()
		if err != nil {
			common.Error("", err)
			return fmt.Sprintf("%v %v\n", common.ErrFlag, err.Error()), nil
		}
	}

	var keentuneYml = map[string]interface{}{}
	var (
		brainDetail  = new(string)
		targetDetail = new(string)
		benchDetail  = new(string)
	)

	wg := sync.WaitGroup{}
	inst := service.new()

	// 1. connect brain
	wg.Add(1)
	go inst.brain.GetAvailable(&wg, keentuneYml, brainDetail)
	// 2. connect target
	wg.Add(1)
	go inst.target.GetAvailable(&wg, keentuneYml, targetDetail)

	// 3. connect bench
	wg.Add(1)
	go inst.bench.GetAvailable(&wg, keentuneYml, benchDetail)

	wg.Wait()

	var result string
	result = *brainDetail + *benchDetail + *targetDetail

	// 4. save yaml
	inst.self.HomePath = inst.daemon.Home
	err := inst.self.SaveInitYml(keentuneYml)
	if err != nil {
		result += err.Error()
	}

	if result != "" {
		common.Warnf("", "keentune init: %v", result)
		result = fmt.Sprintf("%v  Connection failure Details:\n%v\n", common.WarningFlag, result)
		return result, nil
	}

	result = fmt.Sprintf("%v KeenTune Init success\n", common.OKFlag)
	common.Info("", "KeenTune Init success")
	return result, nil
}

func (service *Service) SetDefaultProfile() {
	disabled := os.Getenv("KEENTUNE_DISABLE_DEFAULT_PROFILE")
	if strings.ToUpper(disabled) == "TRUE" {
		common.Warn("", "skip default setting by env 'KEENTUNE_DISABLE_DEFAULT_PROFILE'")
		return
	}

	// check keentuned.conf changed and reload service
	if service.self.CheckKeentunedConfChanged() {
		if service.lock.TaskInfo() != "" {
			msg := fmt.Sprintf("find configuration file have changed, but another task '%v' is running, default set quit", service.lock.TaskInfo())
			common.Error("", msg)
			return
		}

		err := service.reload()
		if err != nil {
			common.Error("", err)
			return
		}
	}

	connected, err := service.target.TryConnect()
	if err != nil || !connected {
		common.Errorf("", "[-] Target connect for default setting failed: %v", err)
		return
	}

	if !service.lock.LockSuccess("default set") {
		msg := fmt.Sprintf("Abandon default setting , another task '%v' is running.", service.lock.TaskInfo())
		common.Warn("", msg)
		return
	}

	defer service.lock.Unlock()

	// 1. get default profile path
	defaultConf := path.Join(service.daemon.Home, "profile/default.conf")

	// 2. set default profile for each target in goroutine
	domains, resp, err := service.target.SetDefaultProfile(defaultConf)
	if err != nil {
		if strings.Contains(err.Error(), "get suitable profile") ||
			strings.Contains(err.Error(), "check profile repeated failed") {
			common.Warnf("", "[-] Default Set failed: %v", err)
			return
		}

		common.Errorf("", "[-] Default Set failed: %v", err)
		return
	}

	service.self.SaveDefaultDomains(domains)

	resp.ReportDefault()
}

func (service *Service) ProfileGenerate(dbusObj api.MyDBusObject) (string, *dbus.Error) {
	genFlag := dbusObj.DumpReq

	// 1. check output file if exist
	generatedFile := common.GetGeneratePath(genFlag.Output)
	if common.IsPathExist(generatedFile) && !genFlag.Force {
		warningMsg := fmt.Sprintf("'%v' already exist, you can try 'keentune profile generate --name %v -f' again or give up", genFlag.Output, genFlag.Name)

		common.Warn("", warningMsg)
		return fmt.Sprintf("%v %v\n", common.WarningFlag, warningMsg), nil
	}

	// 2. load profile
	prof, err := modules.LoadProfile(genFlag.Name)
	if err != nil {
		common.Errorf("", "load profile %v failed %v", genFlag.Name, err)
		return fmt.Sprintf("%v load profile %v failed %v\n", common.ErrFlag, genFlag.Name, err), nil
	}

	// 3. dump profile
	err = prof.DumpKnobs(genFlag.Output)
	if err != nil {
		common.Error("", err)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, err), nil
	}

	msg := fmt.Sprintf("%v '%v' generate successfully", common.OKFlag, common.GetGeneratePath(genFlag.Output))

	common.Info("", msg)

	return fmt.Sprintln(msg), nil
}

func (service *Service) ParamDump(dbusObj api.MyDBusObject) (string, *dbus.Error) {
	jobName := dbusObj.DumpReq.Name
	// 1. check the dumped job is finished
	cf := &common.CSVFile{
		File: common.GetDumpPath(common.TuneCsv),
	}

	status := cf.GetRecord(jobName, common.TuneNameIdx, common.TuneStatusIdx)
	if status == "" {
		msg := fmt.Sprintf("job '%v' does not exist, please perform tuning first or change another tuned job name to dump.", jobName)
		common.Error("", msg)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
	}

	if status != common.Finish {
		msg := fmt.Sprintf("job %v status is %v, dump is not supported", jobName, status)
		common.Error("", msg)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
	}

	// 2. get best json files
	self := &modules.Self{
		HomePath: service.daemon.Home,
		WorkPath: service.daemon.DumpHome,
		Job:      jobName,
	}

	bestFiles, err := self.GetJobBest()
	if err != nil {
		msg := fmt.Sprintf("get '%v' best paramter file failed, %v", jobName, err)
		common.Error("", msg)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
	}

	// 3. dump params to profile
	reply, err := self.Dump2Profile(jobName, bestFiles, dbusObj.DumpReq.Force)
	if err != nil {
		common.Error("", err)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, err), nil
	}

	reply = fmt.Sprintf("%v dump successfully, file list:%v", common.OKFlag, reply)

	common.Info("", reply)
	return fmt.Sprintln(reply), nil
}

func (service *Service) SensitizeJobs() (string, *dbus.Error) {
	fmtInfo, err := service.self.FormtShowJobs("sensitize")
	if err != nil {
		common.Error("", err)
		return fmt.Sprintf("%v %v", common.ErrFlag, err), nil
	}

	fmtInfo = strings.TrimPrefix(fmtInfo, "\n")

	common.Infoln("", fmtInfo)
	return fmt.Sprintln(fmtInfo), nil
}

func (service *Service) SensitizeDelete(dbusObj api.MyDBusObject) (string, *dbus.Error) {
	name := dbusObj.DelReq

	cf := &common.CSVFile{
		File: common.GetDumpPath(common.SensitizeCsv),
	}

	// Determine whether job can be deleted
	if cf.QuerySuceess(name, common.Run, common.TrainNameIdx, common.TrainStatusIdx) {
		msg := fmt.Sprintf("Auto-training job %v is running, use 'keentune sensitize stop' to shutdown.", name)
		common.Warn("", msg)
		return fmt.Sprintf("%v %v\n", common.WarningFlag, msg), nil
	}

	err := service.self.Delete("sensitize", common.GetSensitizePath(name))
	if err != nil {
		msg := fmt.Sprintf("Delete job '%v' failed, %v", name, err)
		common.Error("", msg)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
	}

	return fmt.Sprintf("%v %v delete successfully\n", common.OKFlag, name), nil
}

func (service *Service) ParamJobs() (string, *dbus.Error) {
	fmtInfo, err := service.self.FormtShowJobs("param")
	if err != nil {
		common.Error("", err)
		return fmt.Sprintf("%v %v", common.ErrFlag, err), nil
	}

	fmtInfo = strings.TrimPrefix(fmtInfo, "\n")

	common.Infoln("", fmtInfo)
	return fmt.Sprintln(fmtInfo), nil
}

func (service *Service) Version() (string, *dbus.Error) {
	return fmt.Sprintf("keentune version: keentune/%s\n", service.daemon.Version), nil
}

func (service *Service) Stop(dbusObj api.MyDBusObject) (string, *dbus.Error) {
	var (
		jobType     = dbusObj.StopReq
		description string
		cf          = &common.CSVFile{}
		jobName     string
	)

	switch jobType {
	case "param":
		description = "parameter optimization"

		cf.File = common.GetDumpPath(common.TuneCsv)

		jobName = cf.GetRecord(common.Run, common.TuneStatusIdx, common.TuneNameIdx)

		if jobName == "" {
			msg := fmt.Sprintf("No %v job needs to stop.\n", description)
			common.Info("", msg)
			return common.ColorString("yellow", msg), nil
		}

	case "sensitize":
		description = "sensibility identification"
		cf.File = common.GetDumpPath(common.SensitizeCsv)
		jobName = cf.GetRecord(common.Run, common.TrainStatusIdx, common.TrainNameIdx)

		if jobName == "" {
			msg := fmt.Sprintf("No %v job needs to stop.\n", description)
			common.Info("", msg)
			return common.ColorString("yellow", msg), nil
		}

	default:
		return fmt.Sprintf("%v %v\n", common.ErrFlag, "invalid job type"), nil
	}

	service.self.Stop()

	msg := fmt.Sprintf("Abort %v job '%v'.", description, jobName)
	common.Warn("", msg)
	return fmt.Sprintf("%v %v\n", common.WarningFlag, msg), nil
}

func (service *Service) ProfileInfo(dbusObj api.MyDBusObject) (string, *dbus.Error) {
	prof := modules.Profile{LocalPath: dbusObj.InfoReq}

	self := &modules.Self{
		HomePath: service.daemon.Home,
		WorkPath: service.daemon.DumpHome,
	}

	if _, err := self.CheckProfileRepeated([]string{prof.LocalPath}); err != nil {
		msg := fmt.Sprintf("profile repeated and please specify a more accurate path, details:\n%v", err)
		common.Error("", msg)
		return fmt.Sprintf("%v %v\n", common.ErrFlag, msg), nil
	}

	info, err := prof.PrintProfile()
	if err != nil {
		common.Error("", err)
		return fmt.Sprintf("%v show profile info failed, %v\n", common.ErrFlag, err), nil
	}

	common.Info("", info)
	return fmt.Sprintln(info), nil
}

func (svc *Service) autoWatchKeentunedConf(conn *dbus.Conn) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return
	}

	defer watcher.Close()

	err = watcher.Add(common.KeentunedConfigFile)
	if err != nil {
		return
	}

	for {
		shouldReturn := svc.watch(watcher, conn)
		if shouldReturn {
			return
		}
	}
}

func (*Service) watch(watcher *fsnotify.Watcher, conn *dbus.Conn) bool {
	select {
	case event, ok := <-watcher.Events:
		if !ok {
			common.Warnf("", "auto check event not ok")
			return true
		}

		common.Debugf("", "auto check found event [%v]", event.Op)

		if event.Has(fsnotify.Remove) && !common.IsPathExist(event.Name) {
			common.Warnf("", "auto check found keentuned.conf is removed")
			return true
		}

		if !service.self.CheckKeentunedConfChanged() {
			return false
		}

		err := service.reload()
		if err != nil {
			common.Warnf("", "auto check found reload failed, %v", err)
			return true
		}

		common.Debugf("", "auto reload %p", service)

		conn.Export(nil, dbus.ObjectPath(servicePath), uniqueIdentifier)

		// reload dbus object
		conn.Export(service, dbus.ObjectPath(servicePath), uniqueIdentifier)

		if event.Has(fsnotify.Rename) || event.Has(fsnotify.Chmod) {
			watcher.Remove(event.Name)
			// re-add keentuned.conf
			watcher.Add(event.Name)
		}

	case err, ok := <-watcher.Errors:
		if !ok {
			common.Warnf("", "auto check watcher errors not ok")
			return true
		}

		common.Warnf("", "watcher found abnormal error, %v", err)
	}
	return false
}

func (service *Service) abortAbnormalRunningJob() {
	tuneCF := &common.CSVFile{
		File: common.GetDumpPath(common.TuneCsv),
	}

	inst := service.new()

	tunedJob := tuneCF.GetRecord(common.Run, common.TuneStatusIdx, common.TuneNameIdx)
	if tunedJob != "" {
		inst.self.Job = tunedJob
		inst.self.UpdateTuningStatus(common.Kill)
	}

	sensiCF := &common.CSVFile{
		File: common.GetDumpPath(common.SensitizeCsv),
	}

	sensiJob := sensiCF.GetRecord(common.Run, common.TrainStatusIdx, common.TrainNameIdx)
	if sensiJob != "" {
		inst.self.Job = sensiJob
		inst.self.UpdateTrainingStatus(common.Kill)
	}
}

func (service *Service) ShowStart() {
	fmt.Printf("Keentune Home: %v\nKeentune Workspace: %v\n", service.daemon.Home, service.daemon.DumpHome)
	var (
		targetRes struct {
			info    string
			warning string
		}
		benchRes struct {
			info    string
			warning string
		}
		brainRes struct {
			info    string
			warning string
		}
		wg sync.WaitGroup
	)

	wg.Add(1)
	go func() {
		defer wg.Done()
		okInfo, warningInfo := service.target.ShowStart()
		targetRes.info = okInfo
		for _, v := range warningInfo {
			targetRes.warning += fmt.Sprintf("%v %v", common.WarningFlag, v)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		okInfo, warningInfo := service.bench.ShowStart()
		benchRes.info = okInfo
		for _, v := range warningInfo {
			benchRes.warning += fmt.Sprintf("%v %v", common.WarningFlag, v)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		brainRes.info, brainRes.warning = service.brain.ShowStart()
	}()

	wg.Wait()

	okInfo := fmt.Sprint(targetRes.info, benchRes.info, brainRes.info)
	if okInfo != "" {
		fmt.Printf("%v Loading succeeded:\n%v", common.OKFlag, okInfo)
	}

	warningMsg := fmt.Sprint(targetRes.warning, benchRes.warning, brainRes.warning)
	if warningMsg != "" {
		fmt.Print(warningMsg)
	}

	notifySystemd()
}

func notifySystemd() {
	socketAddr := &net.UnixAddr{
		Name: os.Getenv("NOTIFY_SOCKET"),
		Net:  "unixgram",
	}

	if socketAddr.Name == "" {
		return
	}

	conn, err := net.DialUnix(socketAddr.Net, nil, socketAddr)
	if err != nil {
		return
	}

	_, err = conn.Write([]byte("READY=1"))
	if err != nil {
		return
	}
}
