package utils

import (
	"a-leu/envman/model"
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode"
)

var (
	ErrFirstCharMustBeASCIILetter = errors.New("first letter must be a letter")
	ErrInvalidVarName             = errors.New("invalid variable name")
)

func ParseFile(filename string) (*model.EnvSet, error) {

	// Open file
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	envSet := model.NewEnvSet()

	// Scanner
	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan() {
		lineNum++

		line := strings.TrimSpace(scanner.Text())
		if line == "" || line[0] == '#' {
			continue
		}

		envVar, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("❌ parse error on line %d: %s\n%s", lineNum, err.Error(), line)
		}

		envSet.Set(envVar)
	}

	return envSet, nil
}

func parseLine(line string) (*model.EnvVar, error) {

	if !strings.Contains(line, "=") {
		return nil, fmt.Errorf("missing '='")
	}

	parts := strings.SplitN(line, "=", 2)
	key := parts[0]
	value := parts[1]

	// Validate key
	if key == "" {
		return nil, fmt.Errorf("key is empty")
	}

	if strings.Contains(key, " ") {
		return nil, fmt.Errorf("key has spaces")
	}

	firstLet := rune(key[0])
	if (!isASCIILetter(firstLet) || unicode.IsNumber(firstLet)) && firstLet != '_' {
		return nil, fmt.Errorf("invalid first symbol in key")
	}

	for _, r := range key {
		if !(isASCIILetter(r) || unicode.IsNumber(r)) && r != '_' {
			return nil, fmt.Errorf("invalid key format")
		}
	}

	// Validate value
	hasQuotes, err := isValueWithQuotes(value)
	if err != nil {
		return nil, err
	}

	if !hasQuotes {
		// can be no spaces here
		if strings.Contains(value, " ") {
			return nil, fmt.Errorf("spaces without quotes in value")
		}
	}

	return model.NewEnvVar(key, value), nil
}

func isASCIILetter(r rune) bool {
	return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')
}

func isValueWithQuotes(value string) (bool, error) {
	if len(value) == 0 {
		return false, nil
	}

	// Count unescaped quotes
	unescapedQuoteCount := countUnescapedQuotes(value)

	if unescapedQuoteCount%2 != 0 {
		return false, fmt.Errorf("unclosed quote")
	}

	hasQuotes := false
	if unescapedQuoteCount > 0 {
		// Check if first char is quote
		if value[0] != '"' {
			return false, fmt.Errorf("quotes must be at start and end")
		}
		// Check if last char is unescaped quote
		if !isUnescapedQuoteAt(value, len(value)-1) {
			return false, fmt.Errorf("quotes must be at start and end")
		}
		hasQuotes = true
	}

	return hasQuotes, nil
}

// countUnescapedQuotes counts quotes that are not escaped with backslash
func countUnescapedQuotes(s string) int {
	count := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '"' && !isEscaped(s, i) {
			count++
		}
	}
	return count
}

// isUnescapedQuoteAt checks if there's an unescaped quote at position i
func isUnescapedQuoteAt(s string, i int) bool {
	if i < 0 || i >= len(s) {
		return false
	}
	return s[i] == '"' && !isEscaped(s, i)
}

// isEscaped checks if char at position i is escaped (preceded by odd number of backslashes)
func isEscaped(s string, i int) bool {
	backslashCount := 0
	for j := i - 1; j >= 0 && s[j] == '\\'; j-- {
		backslashCount++
	}
	return backslashCount%2 == 1
}
