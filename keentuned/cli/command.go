package main

import (
	"fmt"
	"keentuned/api"
	"keentuned/common"
	"os"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

const (
	egTrain         = "\tkeentune sensitize train --data tune_test --job train_test --trials 3"
	egDelete        = "\tkeentune sensitize delete --job tune_test"
	egSensitiveJobs = "\tkeentune sensitize jobs"
	egSensitiveStop = "\tkeentune sensitize stop"
	egBenchmark     = "\tkeentune benchmark --job bench_test --bench benchmark/wrk/bench_wrk_nginx_long.json -i 10"
	egTune          = "\tkeentune param tune --job tune_test --iteration 10" +
		"\n\tkeentune param tune --job tune_test"
	egDump = "\tkeentune param dump --job tune_test" +
		"\tkeentune param dump --job tune_test -f"
	egParamDel      = "\tkeentune param delete --job tune_test"
	egParamList     = "\tkeentune param list"
	egParamRollback = "\tkeentune param rollback"
	egJobs          = "\tkeentune param jobs"
	egParamStop     = "\tkeentune param stop"

	exampleInfo = "\tkeentune profile info cpu_high_load.conf"
	exampleSet  = "\tkeentune profile set --group1 cpu_high_load.conf\n" +
		"\tkeentune profile set cpu_high_load.conf"
	exampleGenerate = "\tkeentune profile generate --name tune_test.conf --output gen_param_test.json" +
		"\n\tkeentune profile generate --name tune_test.conf" +
		"\n\tkeentune profile generate --name tune_test.conf -f"
	exampleProfDelete   = "\tkeentune profile delete --name tune_test.conf"
	exampleProfList     = "\tkeentune profile list"
	exampleProfRollback = "\tkeentune profile rollback"
)

const (
	deleteTips        = "Are you sure you want to permanently delete job data"
	irregularNameTips = "irregular profile name '%v' is not allowed"
)

func decorateCmd(cmd *cobra.Command) *cobra.Command {
	var help bool
	cmd.Flags().BoolVarP(&help, "help", "h", false, "help message")
	return cmd
}

func newRootCmd() *cobra.Command {
	var isCatVersion bool
	cmd := &cobra.Command{
		Use:   "keentune [command]",
		Short: "KeenTune is an AI tuning tool for Linux system and cloud applications",
		Long:  "KeenTune is an AI tuning tool for Linux system and cloud applications",
		Example: "\tkeentune init -h" +
			"\n\tkeentune param -h\n\tkeentune profile -h" +
			"\n\tkeentune sensitize -h", // \n\tkeentune rollbackall -h
		RunE: func(cmd *cobra.Command, args []string) error {
			if isCatVersion {
				api.ShowVersion()
				return nil
			}

			return cmd.Help()
		},
	}

	cmd.Flags().BoolVarP(&isCatVersion, "version", "v", false, "version message")
	return cmd
}

func subCommands() []*cobra.Command {
	var subCmds []*cobra.Command
	subCmds = append(subCmds, decorateCmd(createSensitizeCmds()))
	subCmds = append(subCmds, decorateCmd(createParamCmds()))
	subCmds = append(subCmds, decorateCmd(createProfileCmds()))
	subCmds = append(subCmds, decorateCmd(benchCmd()))
	// subCmds = append(subCmds, decorateCmd(createRollbackAllCmd()))
	subCmds = append(subCmds, decorateCmd(initCmd()))

	return subCmds
}

func initCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "init",
		Short:   "Initialize configuration",
		Long:    "Initialize configuration, Ping connectivity between nodes",
		Example: "\tkeentune init",
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) != 0 {
				fmt.Printf("%v Incomplete or Unmatched command.\n\n", common.ErrFlag)
				cmd.Help()
				os.Exit(1)
			}

			api.RunInitRemote()
			return
		},
	}

	return cmd
}

func createSensitizeCmds() *cobra.Command {
	sensitizeCmd := &cobra.Command{
		Use:     "sensitize [command]",
		Short:   "Sensitive parameter identification and explanation with AI algorithms",
		Long:    "Sensitive parameter identification and explanation with AI algorithms",
		Example: fmt.Sprintf("%s\n%s\n%s\n%s", egDelete, egSensitiveJobs, egSensitiveStop, egTrain),
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("%v Incomplete or Unmatched command.\n\n", common.ErrFlag)
			cmd.Usage()
			os.Exit(1)
		},
	}

	var sesiCmds []*cobra.Command

	sesiCmds = append(sesiCmds, decorateCmd(jobSensitivityCmd()))
	sesiCmds = append(sesiCmds, decorateCmd(trainCmd()))
	sesiCmds = append(sesiCmds, decorateCmd(deleteSensitivityCmd()))
	sesiCmds = append(sesiCmds, decorateCmd(stopCmd("sensitize")))

	sensitizeCmd.AddCommand(sesiCmds...)

	return sensitizeCmd
}

func jobSensitivityCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "jobs",
		Short:   "List available sensitivity identification jobs",
		Long:    "List available sensitivity identification jobs",
		Example: egSensitiveJobs,
		Run: func(cmd *cobra.Command, args []string) {
			api.RunSensitizeJobs()
			return
		},
	}

	return cmd
}

func trainCmd() *cobra.Command {
	var trainflags api.TrainFlag
	cmd := &cobra.Command{
		Use:     "train",
		Short:   "Deploy and start a sensitivity identification job",
		Long:    "Deploy and start a sensitivity identification job",
		Example: egTrain,
		Run: func(cmd *cobra.Command, args []string) {
			if strings.TrimSpace(trainflags.Data) == "" {
				fmt.Printf("%v Incomplete or Unmatched command.\n\n", common.ErrFlag)
				cmd.Usage()
				os.Exit(1)
			}

			if err := matchRegular(trainflags.Data); err != nil {
				fmt.Printf("%v check input data: %v\n", common.ErrFlag, err)
				os.Exit(1)
			}

			if strings.TrimSpace(trainflags.Job) == "" {
				trainflags.Job = trainflags.Data
			}

			if err := matchRegular(trainflags.Job); err != nil {
				fmt.Printf("%v check input job: %v\n", common.ErrFlag, err)
				os.Exit(1)
			}

			if trainflags.Trials > 10 || trainflags.Trials < 3 {
				fmt.Printf("%v invalid value in trials=%v, expected range [3,10]", common.ErrFlag, trainflags.Trials)
				os.Exit(1)
			}

			trainflags.Log = fmt.Sprintf("%v/%v-%v.log", "/var/log/keentune", "keentuned-sensitize-train", trainflags.Job)
			api.RunTrainRemote(trainflags)
		},
	}

	flags := cmd.Flags()
	flags.StringVarP(&trainflags.Data, "data", "d", "", "available sensitivity identification data, query by \"keentune sensitize jobs\"")
	flags.IntVarP(&trainflags.Trials, "trials", "t", 3, "sensitize trials, range [3,10]")
	flags.StringVarP(&trainflags.Job, "job", "j", "", "job file of sensitive parameter identification and explanation")

	return cmd
}

func deleteSensitivityCmd() *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use:     "delete",
		Short:   "Delete the sensitivity identification job",
		Long:    "Delete the sensitivity identification job",
		Example: egDelete,
		Run: func(cmd *cobra.Command, args []string) {
			if strings.Trim(name, " ") == "" {
				fmt.Printf("%v Incomplete or Unmatched command.\n\n", common.ErrFlag)
				cmd.Usage()
				os.Exit(1)
			}

			fmt.Printf("%s %s '%s' ?Y(yes)/N(no)", common.WarningFlag, deleteTips, name)
			if !confirm() {
				fmt.Println("[-] Give Up Delete")
				return
			}

			if err := matchRegular(name); err != nil {
				fmt.Printf("%v check input job: %v\n", common.ErrFlag, err)
				os.Exit(1)
			}

			api.RunSensitizeDelete(name)
			return
		},
	}

	cmd.Flags().StringVarP(&name, "job", "j", "", "available sensitivity identification data, query by \"keentune sensitize jobs\"")

	return cmd
}

func stopCmd(jobType string) *cobra.Command {
	var description string
	if jobType == "param" {
		description = "Terminate a parameter tuning job"
	} else {
		description = "Terminate a sensitivity identification job"
	}
	var cmd = &cobra.Command{
		Use:     "stop",
		Short:   description,
		Long:    description,
		Example: fmt.Sprintf("\tkeentune %v stop", jobType),
		Run: func(cmd *cobra.Command, args []string) {
			api.Stop(jobType)
			return
		},
	}

	return cmd
}

func createParamCmds() *cobra.Command {
	var paramCmd = &cobra.Command{
		Use:   "param [command]",
		Short: "Dynamic parameter tuning with AI algorithms",
		Long:  "Dynamic parameter tuning with AI algorithms",
		Example: fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s\n%s", egParamDel, egDump,
			egJobs, egParamList, egParamRollback, egParamStop, egTune),
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("%v Incomplete or Unmatched command.\n\n",
				common.ErrFlag)
			cmd.Usage()
			os.Exit(1)
		},
	}

	var paramCommands []*cobra.Command
	paramCommands = append(paramCommands, decorateCmd(tuneCmd()))
	paramCommands = append(paramCommands, decorateCmd(dumpCmd()))
	paramCommands = append(paramCommands, decorateCmd(listParamCmd()))
	paramCommands = append(paramCommands, decorateCmd(rollbackCmd("param")))
	paramCommands = append(paramCommands, decorateCmd(deleteParamJobCmd()))
	paramCommands = append(paramCommands, decorateCmd(stopCmd("param")))
	paramCommands = append(paramCommands, decorateCmd(jobCmd()))
	paramCmd.AddCommand(paramCommands...)

	return paramCmd
}

func tuneCmd() *cobra.Command {
	var flag api.TuneFlag
	cmd := &cobra.Command{
		Use:     "tune",
		Short:   "Deploy and start a parameter tuning job",
		Long:    "Deploy and start a parameter tuning job",
		Example: egTune,
		Run: func(cmd *cobra.Command, args []string) {
			if strings.Trim(flag.Name, " ") == "" {
				fmt.Printf("%v Incomplete or Unmatched command.\n\n", common.ErrFlag)
				cmd.Usage()
				os.Exit(1)
			}

			if err := matchRegular(flag.Name); err != nil {
				fmt.Printf("%v check input job: %v\n", common.ErrFlag, err)
				os.Exit(1)
			}

			if flag.Round < 10 {
				fmt.Printf("%v invalid value: iteration = %v, Restriction: iteration >= 10\n", common.ErrFlag, flag.Round)
				os.Exit(1)
			}

			flag.Log = fmt.Sprintf("%v/%v.log", "/var/log/keentune", flag.Name)

			api.RunTuneRemote(flag)
		},
	}

	flags := cmd.Flags()
	flags.StringVarP(&flag.Name, "job", "j", "", "Name of new knob auto-tuning job")
	flags.IntVarP(&flag.Round, "iteration", "i", 100, "MAX-iteration of knob auto-tuning")

	flags.BoolVar(&flag.Verbose, "debug", false, "debug mode")
	return cmd
}

func listParamCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List parameter and benchmark configuration files",
		Long:    "List parameter and benchmark configuration files",
		Example: egParamList,
		Run: func(cmd *cobra.Command, args []string) {
			api.RunListRemote("param")
			return
		},
	}

	return cmd
}

func rollbackCmd(parentCmd string) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "rollback",
		Short:   "Restore initial state",
		Long:    "Restore initial state",
		Example: fmt.Sprintf("\tkeentune %v rollback", parentCmd),
		Run: func(cmd *cobra.Command, args []string) {
			api.Rollback(parentCmd)
			return
		},
	}

	return cmd
}

func jobCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "jobs",
		Short:   "List parameter optimizing jobs",
		Long:    "List parameter optimizing jobs",
		Example: egJobs,
		Run: func(cmd *cobra.Command, args []string) {
			api.RunParamJobs()
			return
		},
	}

	return cmd
}

func deleteParamJobCmd() *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use:     "delete",
		Short:   "Delete the dynamic parameter tuning job",
		Long:    "Delete the dynamic parameter tuning job",
		Example: egParamDel,
		Run: func(cmd *cobra.Command, args []string) {
			if strings.TrimSpace(name) == "" {
				fmt.Printf("%v Incomplete or Unmatched command.\n\n", common.ErrFlag)
				cmd.Usage()
				os.Exit(1)
			}

			fmt.Printf("%s %s '%s' ?Y(yes)/N(no)", common.WarningFlag, deleteTips, name)
			if !confirm() {
				fmt.Println("[-] Give Up Delete")
				return
			}

			if err := matchRegular(name); err != nil {
				fmt.Printf("%v check input job: %v\n", common.ErrFlag, err)
				os.Exit(1)
			}

			api.RunParamDeleteRemote(name)
		},
	}

	cmd.Flags().StringVarP(&name, "job", "j", "", "dynamic parameter tuning job name, query by command \"keentune param jobs\"")

	return cmd
}

func dumpCmd() *cobra.Command {
	var dump api.DumpFlag
	cmd := &cobra.Command{
		Use:     "dump",
		Short:   "Dump the parameter tuning result to a profile",
		Long:    "Dump the parameter tuning result to a profile",
		Example: egDump,
		Run: func(cmd *cobra.Command, args []string) {
			if strings.Trim(dump.Name, " ") == "" {
				fmt.Printf("%v Incomplete or Unmatched command.\n\n", common.ErrFlag)
				cmd.Usage()
				os.Exit(1)
			}

			if err := matchRegular(dump.Name); err != nil {
				fmt.Printf("%v check input job: %v\n", common.ErrFlag, err)
				os.Exit(1)
			}

			api.RunParamDump(dump)
			return
		},
	}

	flags := cmd.Flags()
	flags.StringVarP(&dump.Name, "job", "j", "", "dynamic parameter tuning job name, query by command \"keentune param jobs\"")
	flags.BoolVarP(&dump.Force, "force", "f", false, "force dump if the same operation has already taken")
	return cmd
}

// createProfileCmds ...
func createProfileCmds() *cobra.Command {
	var profCmd = &cobra.Command{
		Use:   "profile [command]",
		Short: "Static tuning with expert profiles",
		Long:  "Static tuning with expert profiles",
		Example: fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s",
			exampleProfDelete,
			exampleGenerate,
			exampleInfo,
			exampleProfList,
			exampleProfRollback,
			exampleSet,
		),
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("%v Incomplete or Unmatched command.\n\n", common.ErrFlag)
			cmd.Usage()
			os.Exit(1)
		},
	}

	var profileCommands []*cobra.Command
	profileCommands = append(profileCommands, decorateCmd(infoCmd()))
	profileCommands = append(profileCommands, decorateCmd(setCmd()))
	profileCommands = append(profileCommands, decorateCmd(deleteProfileCmd()))
	profileCommands = append(profileCommands, decorateCmd(listProfileCmd()))
	profileCommands = append(profileCommands, decorateCmd(rollbackCmd("profile")))
	profileCommands = append(profileCommands, decorateCmd(generateCmd()))

	profCmd.AddCommand(profileCommands...)
	return profCmd
}

// keentune profile info
func infoCmd() *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use:     "info",
		Short:   "Show information of the specified profile",
		Long:    "Show information of the specified profile",
		Example: exampleInfo,
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
				fmt.Printf("%v Incomplete or Unmatched command.\n\n", common.ErrFlag)
				cmd.Usage()
				os.Exit(1)
			}

			if len(args) > 1 {
				fmt.Printf("%v Too many arguments provided; only the first one will be considered valid.\n\n", common.WarningFlag)
			}

			name = strings.TrimSpace(args[0])
			name = strings.TrimSuffix(name, ".conf") + ".conf"

			if !matchProfileRegex(name) {
				fmt.Printf("%v %s\n", common.ErrFlag, fmt.Sprintf(irregularNameTips, name))
				os.Exit(1)
			}

			api.RunProfileInfo(name)
		},
	}

	return cmd
}

// keentune profile list
func listProfileCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List all profiles",
		Long:    "List all profiles",
		Example: exampleProfList,
		Run: func(cmd *cobra.Command, args []string) {
			api.RunListRemote("profile")
		},
	}
	return cmd
}

func setCmd() *cobra.Command {
	var confFile []string
	const GroupNum int = 5
	cmd := &cobra.Command{
		Use:     "set",
		Short:   "Apply a profile to the target machine",
		Long:    "Apply a profile to the target machine",
		Example: exampleSet,
		Run: func(cmd *cobra.Command, args []string) {
			if (len(args) == 0 && setWithoutAnyGroup(confFile)) ||
				(len(args) > 0 && len(strings.Trim(args[0], " ")) == 0) {
				fmt.Printf("%v Incomplete or Unmatched command.\n\n", common.ErrFlag)
				cmd.Usage()
				os.Exit(1)
			}

			// bind conf file to all the groups when args is specified
			if len(args) > 0 {
				if !strings.HasSuffix(strings.Trim(args[0], " "), ".conf") {
					fmt.Printf("%v Invalid value: '%v' is not with '.conf' suffix.\n", common.ErrFlag, args[0])
					os.Exit(1)
				}

				for idx := range confFile {
					confFile[idx] = args[0]
				}
			}

			for _, name := range confFile {
				if !matchProfileRegex(name) {
					fmt.Printf("%v %s\n", common.ErrFlag, fmt.Sprintf(irregularNameTips, name))
					os.Exit(1)
				}
			}

			api.RunSetRemote(confFile)
		},
	}

	var group string
	groupCount := common.GetTargetGroupCount()
	if groupCount <= 0 {
		confFile = make([]string, GroupNum)
		for index := 0; index < GroupNum; index++ {
			group = fmt.Sprintf("group%d", index)
			cmd.Flags().StringVar(&confFile[index], group, "", "profile name, query by command \"keentune profile list\"")
		}
	} else {
		confFile = make([]string, groupCount)
		for i := 0; i < groupCount; i++ {
			group = fmt.Sprintf("group%d", i+1)
			cmd.Flags().StringVar(&confFile[i], group, "", "profile name, query by command \"keentune profile list\"")
		}
	}

	return cmd
}

func setWithoutAnyGroup(groupFiles []string) bool {
	for _, fileName := range groupFiles {
		if len(strings.Trim(fileName, " ")) != 0 {
			return false
		}
	}

	return true
}

func deleteProfileCmd() *cobra.Command {
	var name string
	cmd := &cobra.Command{
		Use:     "delete",
		Short:   "Delete a profile",
		Long:    "Delete a profile",
		Example: exampleProfDelete,
		Run: func(cmd *cobra.Command, args []string) {
			if strings.Trim(name, " ") == "" {
				fmt.Printf("%v Incomplete or Unmatched command.\n\n", common.ErrFlag)
				cmd.Usage()
				os.Exit(1)
			}

			name = strings.TrimSuffix(name, ".conf") + ".conf"

			fmt.Printf("%s %s '%s' ?Y(yes)/N(no)", common.WarningFlag, deleteTips, name)
			if !confirm() {
				fmt.Println("[-] Give Up Delete")
				return
			}

			if !matchProfileRegex(name) {
				fmt.Printf("%v %s\n", common.ErrFlag, fmt.Sprintf(irregularNameTips, name))
				os.Exit(1)
			}

			api.RunProfileDelete(name)
			return
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "profile name, query by command \"keentune profile list\"")

	return cmd
}

func generateCmd() *cobra.Command {
	var genFlag api.DumpFlag
	cmd := &cobra.Command{
		Use:     "generate",
		Short:   "Generate a parameter configuration file from profile",
		Long:    "Generate a parameter configuration file from profile",
		Example: exampleGenerate,
		Run: func(cmd *cobra.Command, args []string) {
			if strings.Trim(genFlag.Name, " ") == "" {
				fmt.Printf("%v Incomplete or Unmatched command.\n\n", common.ErrFlag)
				cmd.Usage()
				os.Exit(1)
			}

			// Name may have extensions or not
			genFlag.Name = strings.TrimSuffix(genFlag.Name, ".conf") + ".conf"
			if strings.TrimSpace(genFlag.Output) == "" {
				genFlag.Output = strings.TrimSuffix(genFlag.Name, ".conf") + ".json"
			} else {
				// Output may have extensions or not
				genFlag.Output = strings.TrimSuffix(genFlag.Output, ".json") + ".json"
			}

			if !matchProfileRegex(genFlag.Name) {
				fmt.Printf("%v %s\n", common.ErrFlag, fmt.Sprintf(irregularNameTips, genFlag.Name))
				os.Exit(1)
			}

			api.RunProfileGenerate(genFlag)

			return
		},
	}

	flags := cmd.Flags()
	flags.StringVarP(&genFlag.Name, "name", "n", "", "profile name, query by command \"keentune profile list\"")
	flags.StringVarP(&genFlag.Output, "output", "o", "", "output parameter configuration file name, default with suffix \".json\"")
	flags.BoolVarP(&genFlag.Force, "force", "f", false, "force generate if the same operation has already taken")

	return cmd
}

func benchCmd() *cobra.Command {
	var flag api.BenchmarkFlag
	var cmd = &cobra.Command{
		Use:     "benchmark",
		Short:   "Automatic benchmark pressure test",
		Long:    "Automatic benchmark pressure test",
		Example: egBenchmark,
		Run: func(cmd *cobra.Command, args []string) {
			if strings.Trim(flag.Name, " ") == "" || strings.Trim(flag.BenchConf, " ") == "" {
				fmt.Printf("%v Incomplete or Unmatched command.\n\n", common.ErrFlag)
				cmd.Usage()
				os.Exit(1)
			}

			// RunBenchRemote(flag)
		},
		Hidden: true,
	}
	flags := cmd.Flags()
	flags.StringVarP(&flag.Name, "job", "j", "", "benchmark job name")
	flags.IntVarP(&flag.Round, "iteration", "i", 100, "benchmark execution iterations of pressure test")
	flags.StringVar(&flag.BenchConf, "bench", "", "benchmark configure infomation")
	return cmd
}

func matchRegular(content string) error {
	re := regexp.MustCompile("[^A-Za-z0-9_]+")

	var unexpectStr string
	for _, value := range re.FindAllString(content, -1) {
		for _, v := range value {
			unexpectStr += fmt.Sprintf("%q ", v)
		}
	}

	if len(unexpectStr) != 0 {
		return fmt.Errorf("find unexpected characters %v. Only \"a-z\", \"A-Z\", \"0-9\" and \"_\" are supported", unexpectStr)
	}
	return nil
}
