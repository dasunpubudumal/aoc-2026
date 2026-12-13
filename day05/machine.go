package day05

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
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
	Value string
}

func NewMachine() *Machine {
	return &Machine{
		Value: "0",
	}
}

func (m *Machine) PerformAll(operations []*Operation) {
	for _, op := range operations {
		m.Perform(op)
	}
}

func (m *Machine) Perform(operation *Operation) string {
	switch code := operation.Code; code {
	case Append:
		val := m.append(operation.Digit)
		m.Value = val
		return val
	case Mutliply:
		val := m.multiply(operation.Digit)
		m.Value = val
		return val
	case Divide:
		val := m.divide(operation.Digit)
		m.Value = val
		return val
	case Replace:
		d := operation.Digit
		split := strings.Split(d, ",")
		one, two := split[0], split[1]
		val := m.replace(one, two)
		m.Value = val
		return val
	case Oct:
		val := m.octal()
		m.Value = val
		return val
	case Backspace:
		val := m.backspace()
		m.Value = val
		return val
	default:
		return ""
	}
}

func (m *Machine) append(digit string) string {
	if m.Value == "0" {
		m.Value = digit
		return digit
	}
	return fmt.Sprintf("%s%s", m.Value, digit)
}

func (m *Machine) multiply(digit string) string {
	value, _ := strconv.Atoi(m.Value)
	intDigit, _ := strconv.Atoi(digit)
	return strconv.Itoa(value * intDigit)
}

func (m *Machine) divide(digit string) string {
	value, _ := strconv.Atoi(m.Value)
	intDigit, _ := strconv.Atoi(digit)
	return strconv.Itoa(value / intDigit)
}

func (m *Machine) replace(from string, to string) string {
	return strings.ReplaceAll(m.Value, from, to)
}

func (m *Machine) octal() string {
	value, _ := strconv.Atoi(m.Value)
	return strconv.FormatInt(int64(value), 8)
}

func (m *Machine) backspace() string {
	if len(m.Value) == 1 {
		return "0"
	}
	return m.Value[:len(m.Value)-1]
}

func (m *Machine) GetOperations(operations string) ([]*Operation, error) {
	operationsSplit := strings.Fields(operations)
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

func (m *Machine) GetValue() string {
	return m.Value
}

func (m *Machine) DetectOperation(operation string) (*Operation, error) {

	appendPattern := regexp.MustCompile(`\[(\d)\]`)
	multiplyPattern := regexp.MustCompile(`\[\*(\d)\]`)
	dividePattern := regexp.MustCompile(`\[/(\d)\]`)
	replacePattern := regexp.MustCompile(`\[(\d+)->(\d+)\]`)
	octalPattern := regexp.MustCompile(`\[(oct)\]`)
	backspacePattern := regexp.MustCompile(`\[(bksp)\]`)

	if appendPattern.Match([]byte(operation)) {
		digit := string(appendPattern.FindStringSubmatch(operation)[1])
		return &Operation{
			Code:  Append,
			Digit: digit,
		}, nil
	}

	if multiplyPattern.Match([]byte(operation)) {
		digit := string(multiplyPattern.FindStringSubmatch(operation)[1])
		return &Operation{
			Code:  Mutliply,
			Digit: digit,
		}, nil
	}

	if dividePattern.Match([]byte(operation)) {
		digit := string(dividePattern.FindStringSubmatch(operation)[1])
		return &Operation{
			Code:  Divide,
			Digit: digit,
		}, nil
	}

	if replacePattern.Match([]byte(operation)) {
		matches := replacePattern.FindStringSubmatch(operation)
		return &Operation{
			Code:  Replace,
			Digit: fmt.Sprintf("%s,%s", matches[1], matches[2]),
		}, nil
	}

	if octalPattern.Match([]byte(operation)) {
		return &Operation{
			Code:  Oct,
			Digit: "oct",
		}, nil
	}

	if backspacePattern.Match([]byte(operation)) {
		return &Operation{
			Code:  Backspace,
			Digit: "bksp",
		}, nil
	}

	return nil, errors.New("Invalid operation")
}
