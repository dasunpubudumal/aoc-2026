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

var operationName = map[OperationCode]string{
	Append:    "Append",
	Mutliply:  "Multiply",
	Divide:    "Divide",
	Replace:   "Replace",
	Oct:       "Oct",
	Backspace: "Backspace",
}

func (oc OperationCode) String() string {
	return operationName[oc]
}

type Machine struct {
	value string
}

func NewMachine() *Machine {
	return &Machine{
		value: "0",
	}
}

func (m *Machine) SetValue(value string) {
	m.value = value
}

func (m *Machine) ResetValue() {
	m.value = "0"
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
		m.SetValue(val)
		return val
	case Mutliply:
		val := m.multiply(operation.Digit)
		m.SetValue(val)
		return val
	case Divide:
		val := m.divide(operation.Digit)
		m.SetValue(val)
		return val
	case Replace:
		d := operation.Digit
		split := strings.Split(d, ",")
		one, two := split[0], split[1]
		val := m.replace(one, two)
		m.SetValue(val)
		return val
	case Oct:
		val := m.octal()
		m.SetValue(val)
		return val
	case Backspace:
		val := m.backspace()
		m.SetValue(val)
		return val
	default:
		return ""
	}
}

func (m *Machine) append(digit string) string {
	if m.GetValue() == "0" {
		m.SetValue(digit)
		return digit
	}
	return fmt.Sprintf("%s%s", m.GetValue(), digit)
}

func (m *Machine) multiply(digit string) string {
	value, _ := strconv.Atoi(m.GetValue())
	intDigit, _ := strconv.Atoi(digit)
	return strconv.Itoa(value * intDigit)
}

func (m *Machine) divide(digit string) string {
	value, _ := strconv.Atoi(m.GetValue())
	intDigit, _ := strconv.Atoi(digit)
	return strconv.Itoa(value / intDigit)
}

func (m *Machine) replace(from string, to string) string {
	return strings.ReplaceAll(m.GetValue(), from, to)
}

func (m *Machine) octal() string {
	value, _ := strconv.Atoi(m.GetValue())
	return strconv.FormatInt(int64(value), 8)
}

func (m *Machine) backspace() string {
	if len(m.GetValue()) == 1 {
		return "0"
	}
	return m.GetValue()[:len(m.GetValue())-1]
}

func (m *Machine) GetRawOperations(operations []*Operation) string {
	var sb strings.Builder
	for _, op := range operations {
		sb.WriteString(m.GetRawOperation(op))
	}
	return sb.String()
}

func (m *Machine) GetRawOperation(operation *Operation) string {
	switch operation.Code {
	case Append:
		return fmt.Sprintf("[%s]", operation.Digit)
	case Mutliply:
		return fmt.Sprintf("[*%s]", operation.Digit)
	case Divide:
		return fmt.Sprintf("[/%s]", operation.Digit)
	case Replace:
		v := strings.Split(operation.Digit, ",")
		l, r := v[0], v[1]
		return fmt.Sprintf("[%s->%s]", l, r)
	case Oct:
		return "[oct]"
	case Backspace:
		return "[bksp]"
	default:
		return ""
	}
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
	return m.value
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
