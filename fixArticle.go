package main

import (
	"regexp"
	"strings"
)

func quote(str string) string {
	reg := regexp.MustCompile(`'\s*([^']+?)\s*'`)
	str = reg.ReplaceAllString(str, "'$1'")
	reg1 := regexp.MustCompile(`"\s*([^"]+?)\s*"`)
	str = reg1.ReplaceAllString(str, `"$1"`)
	return str
}

func Article(str string) string {
	punc := "<>/?.,:';!"
	vowels := "aeiouh"

	words := strings.Fields(str)
	onlypunc := regexp.MustCompile(`^[<>/?.,:';!]`)

	for i := 0; i < len(words); i++ {
		nextword := ""
		for j := i + 1; j < len(words); j++ {
			if !onlypunc.MatchString(words[j]) {
				nextword = words[j]
				break
			}
		}
		cleanCurrent := strings.TrimLeft(words[i], punc)
		cleanNext := strings.TrimLeft(nextword, punc)

		if cleanCurrent == "" {
			continue
		}

		if cleanNext == "" {
			continue
		}

		if strings.ToLower(cleanCurrent) == "a" && i+1 < len(words) && strings.ContainsAny(string(cleanNext[0]), vowels) {
			words[i] = strings.Replace(words[i], "a", "an", 1)
			words[i] = strings.Replace(words[i], "A", "An", 1)
		}
		if strings.ToLower(cleanCurrent) == "an" && i+1 < len(words) && !strings.ContainsAny(string(cleanNext[0]), vowels) {
			words[i] = strings.Replace(words[i], "an", "a", 1)
			words[i] = strings.Replace(words[i], "An", "A", 1)
			words[i] = strings.Replace(words[i], "aN", "a", 1)
		}
	}
	return strings.Join(words, " ")
}

// func main() {
// 	fmt.Println(Article(" an ' man is  inportant unlike  an  woman  '"))
// }
