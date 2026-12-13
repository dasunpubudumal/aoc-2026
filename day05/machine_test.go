package day05

import (
	"testing"
)

func TestMachineAppendOperation(t *testing.T) {
	machine := NewMachine()
	ops, err := machine.GetOperations("[2]")
	if err != nil {
		t.Errorf("Error in getting operations.")
	}
	want := "2"
	got := machine.Perform(ops[0])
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
	machine.Perform(ops[0])
	got := machine.Perform(ops[1])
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
	machine.Perform(ops[0])
	got := machine.Perform(ops[1])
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

func TestMachineShiftOperation(t *testing.T) {
	machine := NewMachine()
	ops, err := machine.GetOperations("[0->9]")
	if err != nil {
		t.Errorf("Error in getting operations.")
	}
	want := "9"
	got := machine.Perform(ops[0])
	if want != got {
		t.Errorf("Want := %s, got := %s\n", want, got)
	}
}
