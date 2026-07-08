package main

import (
	"strings"
)

func calling(str string) string {
	words := strings.Split(str, "\n")
	var res []string
	for _, call := range words {
		call = LastN(call)
		call = capitalize(call)
		call = convertToBase(call)
		call = fixpunc(call)
		call = Article(call)
		call = quote(call)
		res = append(res, call)
	}
	return strings.Join(res, "\n")
}
