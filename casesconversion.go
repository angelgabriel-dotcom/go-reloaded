package main

import (
	"fmt"
	"strconv"
	"strings"
)

func capitalize(data string) string {
	words := strings.Fields(data)
	for i := 0; i < len(words); i++ {
		if words[i] == "(cap)" && i > 0 {
			words[i-1] = strings.ToUpper(words[i-1][:1]) + strings.ToLower(words[i-1][1:])
			words = append(words[:i], words[i+1:]...)
			i--
		} else if words[i] == "(up)" && i > 0 {
			words[i-1] = strings.ToUpper(words[i-1])
			words = append(words[:i], words[i+1:]...)
			i--
		} else if words[i] == "(low)" && i > 0 {
			words[i-1] = strings.ToLower(words[i-1])
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return strings.Join(words, " ")
}

func LastN(str string) string {
	words := strings.Fields(str)
	for i := 0; i < len(words); i++ {
		if words[i] == "(cap," && i > 0 && i+1 < len(words) {
			v := strings.Trim(words[i+1], ")")
			data, err := strconv.Atoi(v)
			if err != nil {
				fmt.Println("Error: check ")
			}
			for j := 1; j <= data && i-j >= 0; j++ {
				words[i-j] = strings.ToUpper(words[i-j][:1]) + strings.ToLower(words[i-j][1:])
			}
			words = append(words[:i], words[i+2:]...)
			i--
		}
		if words[i] == "(up," && i > 0 && i+1 < len(words) {
			w := strings.Trim(words[i+1], ")")
			v, err := strconv.Atoi(w)
			if err != nil {
				fmt.Println("Error: check conversion well")
			}
			for f := 1; f <= v && i-f >= 0; f++ {
				words[i-f] = strings.ToUpper(words[i-f])

			}
			words = append(words[:i], words[i+2:]...)
			i--
		}
		if words[i] == "(low," && i > 0 && i+1 < len(words) {
			r := strings.Trim(words[i+1], ")")
			num, err := strconv.Atoi(r)
			if err != nil {
				fmt.Println("Error: check conversion ")
			}
			for k := 1; k <= num && i-k >= 0; k++ {
				words[i-k] = strings.ToLower(words[i-k])
			}
			words = append(words[:i], words[i+2:]...)
			i--
		}
	}

	return strings.Join(words, " ")
}

// func main() {
// 	fmt.Println(LastN("those love of life (cap, 4) wake up to reality (up, 4) THIS A DISGRACE WHEN YOU SEE THIS GRACE (low, 7)"))
// }
