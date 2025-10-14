package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type settings struct {
	columnNumber int
	isNumeric    bool
	isReversed   bool
	isUnique     bool
	separator    string
}

type defaultOptions struct {
	inputFile  string
	outputFile string
}

func main() {
	defaultOptions := defaultOptions{
		inputFile:  "input",
		outputFile: "output",
	}

	settings, err := parseFlags()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error during parsing command arguments: %v\n", err)
		os.Exit(1)
	}
	settings.separator = "\t"

	input, err := os.Open(defaultOptions.inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error during opening the input file: %v\n", err)
		os.Exit(1)
	}
	defer input.Close()

	output, err := os.Create(defaultOptions.outputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error during creating the output file: %v\n", err)
		os.Exit(1)
	}
	defer output.Close()

	if err := sortUtility(input, output, settings); err != nil {
		fmt.Fprintf(os.Stderr, "Error during sorting: %v\n", err)
		os.Exit(1)
	}
}

func parseFlags() (settings, error) {
	var settings settings

	flag.IntVar(&settings.columnNumber, "k", 0, "number of column to sort")

	flag.BoolVar(&settings.isNumeric, "n", false, "")

	flag.BoolVar(&settings.isReversed, "r", false, "")

	flag.BoolVar(&settings.isUnique, "u", false, "")

	flag.Parse()

	if flag.NArg() > 0 {
		return settings, fmt.Errorf("unexpected command arguments")
	}

	return settings, nil
}

func sortUtility(input, output *os.File, settings settings) error {
	var rawStrings []string

	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		rawStrings = append(rawStrings, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error during reading: %v", err)
	}

	sortedStrings, err := sortStrings(rawStrings, settings)
	if err != nil {
		return fmt.Errorf("error during sorting: %v", err)
	}

	for _, line := range sortedStrings {
		if _, err := fmt.Fprintln(output, line); err != nil {
			return fmt.Errorf("error during writing: %v", err)
		}
	}

	return nil
}

func sortStrings(rawStrings []string, settings settings) ([]string, error) {
	sortedStrings := make([]string, len(rawStrings))
	copy(sortedStrings, rawStrings)

	sort.Slice(sortedStrings, func(i, j int) bool {
		res, err := compareStrings(sortedStrings[i], sortedStrings[j], settings)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error during comparing strings: %v\n", err)
		}
		return res < 0
	})

	if settings.isUnique {
		if len(sortedStrings) == 0 {
			return sortedStrings, nil
		}

		answer := []string{sortedStrings[0]}
		for i := 1; i < len(sortedStrings); i++ {
			res, err := compareStrings(sortedStrings[i-1], sortedStrings[i], settings)
			if err != nil {
				return nil, fmt.Errorf("error during comparing strings: %v", err)
			}
			if res != 0 {
				answer = append(answer, sortedStrings[i])
			}
		}
	}

	return sortedStrings, nil
}

func compareStrings(stringFirst, stringSecond string, settings settings) (int, error) {
	var answer int
	stringToParseFirst := stringFirst
	stringToParseSecond := stringSecond

	if settings.columnNumber > 0 {
		columnStringFirst, err := getColumnFromString(stringFirst, settings.columnNumber, settings.separator)
		if err != nil {
			return 0, fmt.Errorf("error during getting column: %v", err)
		}
		columnStringSecond, err := getColumnFromString(stringSecond, settings.columnNumber, settings.separator)
		if err != nil {
			return 0, fmt.Errorf("error during getting column: %v", err)
		}
		stringToParseFirst = columnStringFirst
		stringToParseSecond = columnStringSecond
	}

	if settings.isNumeric {
		numberFirst, err := strconv.ParseFloat(stringToParseFirst, 64)
		if err != nil {
			return 0, fmt.Errorf("error parsing to number: %v", err)
		}
		numberSecond, err := strconv.ParseFloat(stringToParseSecond, 64)
		if err != nil {
			return 0, fmt.Errorf("error parsing to number: %v", err)
		}

		if numberFirst < numberSecond {
			answer = -1
		} else if numberFirst > numberSecond {
			answer = 1
		}
	} else {
		answer = strings.Compare(stringToParseFirst, stringToParseSecond)
	}

	if settings.isReversed {
		return -answer, nil
	}

	return answer, nil
}

func getColumnFromString(str string, column int, separator string) (string, error) {

	columns := strings.Split(str, separator)
	if column > len(columns) {
		return "", fmt.Errorf("amount of columns is less than column number")
	}

	col := columns[column-1]

	return col, nil
}
