package main

import (
	"fmt"
	"regexp"
)

// confirm Interactive reply on terminal: [true] same as yes; false same as no.
func confirm() bool {
	var inputInfo string
	var faildCount int
	for {
		fmt.Scanln(&inputInfo)

		if faildCount == 5 {
			fmt.Printf("\tinvalid input for 5 times, expect y(yes) or n(no), please retry after confirming the usage rules")
			return false
		}

		if inputInfo != "y" && inputInfo != "n" && inputInfo != "yes" && inputInfo != "no" && inputInfo != "Y" && inputInfo != "N" {
			fmt.Printf("\tplease input y(yes) or n(no)-->")
			faildCount++
			continue
		}

		if inputInfo == "y" || inputInfo == "yes" || inputInfo == "Y" {
			return true
		}

		return false
	}
}

func matchProfileRegex(name string) bool {
	confRegex := "^(/(etc|var)/)?(keentune/)?(keentuned/)?(profile/)?((profile|custom|application|basic|ecs|tuned)/)?[A-Za-z0-9_-]+.conf$"
	match, err := regexp.MatchString(confRegex, name)
	if err != nil || !match {
		return false
	}

	return true
}
