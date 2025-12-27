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
	// TODO: implement
	_ = value

	return model.NewEnvVar(key, value), nil
}

func isASCIILetter(r rune) bool {
	return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')
}
