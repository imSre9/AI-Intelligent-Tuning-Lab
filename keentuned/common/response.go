// * Copyright (c) 2021-2023 Alibaba Cloud Computing Ltd.
// * SPDX-License-Identifier: MulanPSL-2.0

package common

import (
	"fmt"
	"strings"
)

const MultiSeparator = "*#++#*"

type ProfileSetResp struct {
	// TODO: Define data format for each response
	Warning        string
	Recommendation string
	Error          string
	Info           string
}

type GeneralResp struct {
	Suc bool   `json:"suc"`
	Msg string `json:"msg"`
}

type StatusResp struct {
	Status string `json:"status"`
}

func (resp *ProfileSetResp) Report() string {
	var (
		recommendation string
		warning        string
		info           = fmt.Sprintf("%v\n", ColorString("green", "[+] Profile Result (Auto Settings)"))
	)
	if strings.TrimSpace(resp.Recommendation) != "" {
		recommendation = fmt.Sprintf("%v\n", ColorString("green", "[+] Recommendation (Manual Settings)"))
		recommendation += fmt.Sprintf("\t%v\n\n", strings.TrimSpace(resp.Recommendation))
		Info("", strings.TrimSpace(recommendation))
	}

	if strings.TrimSpace(resp.Warning) != "" {
		if recommendation == "" {
			warning = fmt.Sprintf("%v\n", ColorString("green", "[+] Recommendation (Manual Settings)"))
		}

		Warn("", fmt.Sprintf("%v%v\n", warning, resp.Warning))

		parts := strings.Split(resp.Warning, MultiSeparator)
		for _, part := range parts {
			warning += fmt.Sprintf("%v %v\n", WarningFlag, strings.TrimSpace(part))
		}
	}

	Info("", fmt.Sprintf("%v%v", info, resp.Info))
	info += resp.Info

	return fmt.Sprintf("%v%v%v\n", recommendation, warning, info)
}

func (resp *ProfileSetResp) ReportDefault() {
	var (
		recommendation string
		warning        string
		info           string
	)

	if strings.TrimSpace(resp.Recommendation) != "" {
		recommendation = ColorString("green", "[+] Default Set recommendations:")
		recommendation = fmt.Sprintf("\n%v\n\t%v", recommendation, strings.TrimSpace(resp.Recommendation))
		fmt.Println(recommendation)
		Info("", recommendation)
	}

	if strings.TrimSpace(resp.Warning) != "" {
		warning = ColorString("yellow", "[+] Default Set warnings:")
		Warn("", fmt.Sprintf("\n%v\n%v", warning, resp.Warning))

		parts := strings.Split(resp.Warning, MultiSeparator)
		for _, part := range parts {
			warning += fmt.Sprintf("%v %v\n", WarningFlag, strings.TrimSpace(part))
		}

		fmt.Print(warning)
	}

	info = ColorString("green", "[+] Default Set result:")
	info = fmt.Sprintf("\n%v\n%v", info, resp.Info)

	fmt.Println(info)
	Info("", info)
}
