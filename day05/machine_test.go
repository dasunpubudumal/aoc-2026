package day05

import (
	"testing"
)

func TestMachine(t *testing.T) {
	results := map[string]string{
		"[9] [oct] [bksp]": "1",
		"[9] [/2] [/2]":    "2",
		"[9] [/2]":         "4",
		"[9] [oct] [/2]":   "5",
		"[9] [*9] [bksp]":  "8",
		"[9]":              "9",
		"[9] [oct]":        "11",
		"[9] [oct] [oct]":  "13",
		"[9] [/2] [*9]":    "36",
		"[9] [*9] [/2]":    "40",
		"[9] [9] [/2]":     "49",
		"[9] [*9]":         "81",
		"[9] [*9] [1->9]":  "89",
		"[9] [9]":          "99",
		"[9] [oct] [9]":    "119",
		"[9] [*9] [oct]":   "121",
		"[9] [9] [oct]":    "143",
		"[9] [*9] [*9]":    "729",
		"[9] [*9] [9]":     "819",
		"[9] [9] [*9]":     "891",
		"[9] [9] [9]":      "999",
	}
	for operations, output := range results {
		machine := NewMachine()
		ops, err := machine.GetOperations(operations)
		if err != nil {
			t.Errorf("Error in getting operations.")
		}
		want := output
		machine.PerformAll(ops)
		got := machine.GetValue()
		if want != got {
			t.Errorf("Want := %s, got := %s\n", want, got)
		}
	}
}

func TestMachineAppendOperation(t *testing.T) {
	machine := NewMachine()
	ops, err := machine.GetOperations("[2]")
	if err != nil {
		t.Errorf("Error in getting operations.")
	}
	want := "2"
	got := machine.PerformOperation(ops[0])
	if want != got {
		t.Errorf("Want := %s, got := %s\n", want, got)
	}
}

func TestMachineMultiplyOperation(t *testing.T) {
	machine := NewMachine()
	ops, err := machine.GetOperations("[2] [*2]")
	if err != nil {
		t.Errorf("Error in getting operations.")
	}
	want := "4"
	machine.PerformAll(ops)
	got := machine.GetValue()
	if want != got {
		t.Errorf("Want := %s, got := %s\n", want, got)
	}
}

func TestMachineDivideOperation(t *testing.T) {
	machine := NewMachine()
	ops, err := machine.GetOperations("[2] [/2]")
	if err != nil {
		t.Errorf("Error in getting operations.")
	}
	want := "1"
	machine.PerformOperation(ops[0])
	got := machine.PerformOperation(ops[1])
	if want != got {
		t.Errorf("Want := %s, got := %s\n", want, got)
	}
}

func TestMachineOctalOperation(t *testing.T) {
	machine := NewMachine()
	ops, err := machine.GetOperations("[1] [2] [3] [oct]")
	if err != nil {
		t.Errorf("Error in getting operations.")
	}
	want := "173"
	machine.PerformAll(ops)
	got := machine.GetValue()
	if want != got {
		t.Errorf("Want := %s, got := %s\n", want, got)
	}
}

func TestMachineBackspaceOperation(t *testing.T) {
	machine := NewMachine()
	ops, err := machine.GetOperations("[1] [2] [3] [oct] [bksp]")
	if err != nil {
		t.Errorf("Error in getting operations.")
	}
	want := "17"
	machine.PerformAll(ops)
	got := machine.GetValue()
	if want != got {
		t.Errorf("Want := %s, got := %s\n", want, got)
	}
}

func TestMachineBackspaceOperationWhenValueIsEmpty(t *testing.T) {
	machine := NewMachine()
	ops, err := machine.GetOperations("[bksp] [bksp] [bksp]")
	if err != nil {
		t.Errorf("Error in getting operations.")
	}
	want := "0"
	machine.PerformAll(ops)
	got := machine.GetValue()
	if want != got {
		t.Errorf("Want := %s, got := %s\n", want, got)
	}
}

func TestMachineShiftOperation(t *testing.T) {
	machine := NewMachine()
	ops, err := machine.GetOperations("[0->9]")
	if err != nil {
		t.Errorf("Error in getting operations.")
	}
	want := "9"
	got := machine.PerformOperation(ops[0])
	if want != got {
		t.Errorf("Want := %s, got := %s\n", want, got)
	}
}
