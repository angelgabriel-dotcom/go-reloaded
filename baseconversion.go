package main

import (
	"strconv"
	"strings"
)

func convertToBase(str string) string {
	words := strings.Fields(str)
	for i := 0; i < len(words); i++ {
		if words[i] == "(hex)" && i > 0 {
			data, err := strconv.ParseInt(words[i-1], 16, 64)
			if err == nil {
				words[i-1] = strconv.FormatInt(data, 10)
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
		if words[i] == "(bin)" && i > 0 {
			num, err := strconv.ParseInt(words[i-1], 2, 64)
			if err == nil {
				words[i-1] = strconv.FormatInt(num, 10)
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return strings.Join(words, " ")
}
