package main

import (
	"fmt"
	"strconv"
	"unicode"
)

func unpack(s string) (string, error) {
	if len(s) == 0 {
		return "", nil
	}

	var answer []rune
	sRunes := []rune(s)
	var letterRune rune
	n := len(sRunes)

	if unicode.IsDigit(sRunes[0]) {
		return "", fmt.Errorf("string can't start from number")
	}

	for i := 0; i < n; i++ {
		currentRune := sRunes[i]
		if unicode.IsLetter(currentRune) || currentRune == '\\' {
			letterRune = currentRune
			if currentRune == '\\' {
				if i+1 >= n || unicode.IsLetter(sRunes[i+1]) {
					return "", fmt.Errorf("unknown single symbol: '\\', pos: %d", i+1)
				}
				if unicode.IsDigit(sRunes[i+1]) {
					letterRune = sRunes[i+1]
					i++
				} else {
					return "", fmt.Errorf("unexpected symbol: %s", string(sRunes[i+1]))
				}
			}
			digit := 1
			if i+1 < n && unicode.IsDigit(sRunes[i+1]) {
				i++
				potentialDigit, err := strconv.Atoi(string(sRunes[i]))
				if err != nil {
					return "", fmt.Errorf("error during parsing digit: %s, pos: %d, error: %v", string(sRunes[i]), i+1, err)
				} else {
					digit = potentialDigit
				}
			}
			for j := 0; j < digit; j++ {
				answer = append(answer, letterRune)
			}
		} else {
			return "", fmt.Errorf("unexpected symbol: %s", string(sRunes[i]))
		}
	}

	return string(answer), nil

}

func main() {
	testCases := []string{
		"a4bc2d5e",
		"abcd",
		"45",
		"",
		"qwe\\4\\5",
		"qwe\\45",
	}

	for _, test := range testCases {
		fmt.Printf("Input: %q -> ", test)
		result, err := unpack(test)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			fmt.Printf("Output: %q\n", result)
		}
	}
}
