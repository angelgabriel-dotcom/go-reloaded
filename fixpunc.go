package main

import (
	"regexp"
)

func fixpunc(str string) string {
	re := regexp.MustCompile(`\s+([.,!?:;])`)
	str = re.ReplaceAllString(str, "$1")

	re1 := regexp.MustCompile(`([.,!?:;])([^\str.,!?:;])`)
	str = re1.ReplaceAllString(str, "$1 $2")
	return str
}
