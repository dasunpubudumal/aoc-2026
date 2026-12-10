package day05

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type OperationCode int

type Operation struct {
	Code  OperationCode
	Digit string
}

const (
	Append = iota
	Mutliply
	Divide
	Replace
	Oct
	Backspace
)

type Machine struct {
}

func (m *Machine) GetOperations(operations string) ([]*Operation, error) {
	operationsSplit := strings.Split(operations, " ")
	out := []*Operation{}
	for _, op := range operationsSplit {
		opr, err := m.DetectOperation(op)
		if err != nil {
			return nil, errors.New("Error in detecting operation")
		}
		out = append(out, opr)
	}
	return out, nil
}

func (m *Machine) DetectOperation(operation string) (*Operation, error) {
	appendPattern := regexp.MustCompile(`\[\d\]`)
	multiplyPattern := regexp.MustCompile(`\[\*\d\]`)
	dividePattern := regexp.MustCompile(`\[/\d\]`)
	replacePattern := regexp.MustCompile(`\[\d->\d\]`)
	octalPattern := regexp.MustCompile(`\[oct\]`)
	backspacePattern := regexp.MustCompile(`\[bksp\]`)

	if appendPattern.Match([]byte(operation)) {
		digit := string(appendPattern.FindString(operation))
		return &Operation{
			Code:  Append,
			Digit: digit,
		}, nil
	}

	if multiplyPattern.Match([]byte(operation)) {
		digit := string(multiplyPattern.FindString(operation))
		return &Operation{
			Code:  Mutliply,
			Digit: digit,
		}, nil
	}

	if dividePattern.Match([]byte(operation)) {
		digit := string(dividePattern.FindString(operation))
		return &Operation{
			Code:  Divide,
			Digit: digit,
		}, nil
	}

	if replacePattern.Match([]byte(operation)) {
		matches := dividePattern.FindAllString(operation, -1)
		return &Operation{
			Code:  Replace,
			Digit: fmt.Sprintf("%s,%s", matches[0], matches[1]),
		}, nil
	}

	if octalPattern.Match([]byte(operation)) {
		return &Operation{
			Code:  Oct,
			Digit: "",
		}, nil
	}

	if backspacePattern.Match([]byte(operation)) {
		return &Operation{
			Code:  Backspace,
			Digit: "",
		}, nil
	}

	return nil, errors.New("Invalid operation")
}
