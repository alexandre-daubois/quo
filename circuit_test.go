package qo

import (
	"testing"
)

func TestNewCircuit(t *testing.T) {
	c := NewCircuit(5)
	if c.QubitCount != 5 {
		t.Errorf("Expected qubit count 5, got %d", c.QubitCount)
	}
	if len(c.Gates) != 0 {
		t.Errorf("Expected 0 gates, got %d", len(c.Gates))
	}
}

func TestNewCircuitPanicsOnInvalidQubitCount(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic for 0 qubits")
		}
	}()
	NewCircuit(0)
}

func TestNewCircuitPanicsOnTooManyQubits(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic for >25 qubits")
		}
	}()
	NewCircuit(26)
}

func TestAddSingleQubitGate(t *testing.T) {
	c := NewCircuit(3)
	c.H(0)

	if len(c.Gates) != 1 {
		t.Errorf("Expected 1 gate, got %d", len(c.Gates))
	}
	if c.Gates[0].Type != GateH {
		t.Errorf("Expected Hadamard gate, got %s", c.Gates[0].Type)
	}
	if len(c.Gates[0].Targets) != 1 || c.Gates[0].Targets[0] != 0 {
		t.Error("Expected target qubit 0")
	}
}

func TestAddTwoQubitGate(t *testing.T) {
	c := NewCircuit(3)
	c.CX(0, 1)

	if len(c.Gates) != 1 {
		t.Errorf("Expected 1 gate, got %d", len(c.Gates))
	}
	if c.Gates[0].Type != GateCX {
		t.Errorf("Expected CNOT gate, got %s", c.Gates[0].Type)
	}
	if len(c.Gates[0].Targets) != 2 {
		t.Error("Expected 2 target qubits")
	}
	if c.Gates[0].Targets[0] != 0 || c.Gates[0].Targets[1] != 1 {
		t.Error("Expected target qubits 0 and 1")
	}
}

func TestFluentAPI(t *testing.T) {
	c := NewCircuit(3)
	c.H(0).CX(0, 1).X(2).Z(1)

	if len(c.Gates) != 4 {
		t.Errorf("Expected 4 gates, got %d", len(c.Gates))
	}
}

func TestGateCountAndDepth(t *testing.T) {
	c := NewCircuit(2)
	c.H(0).CX(0, 1).X(1)

	if c.GateCount() != 3 {
		t.Errorf("Expected gate count 3, got %d", c.GateCount())
	}
	if c.Depth() != 3 {
		t.Errorf("Expected depth 3, got %d", c.Depth())
	}
}

func TestInvalidQubitIndexPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic for invalid qubit index")
		}
	}()

	c := NewCircuit(2)
	c.H(5) // Invalid: only qubits 0 and 1 exist
}

func TestParametricGates(t *testing.T) {
	c := NewCircuit(1)
	c.Rx(0, 1.57).Ry(0, 3.14).Rz(0, 0.785)

	if len(c.Gates) != 3 {
		t.Errorf("Expected 3 gates, got %d", len(c.Gates))
	}

	// Check that parameters are stored
	if len(c.Gates[0].Params) == 0 || c.Gates[0].Params[0] != 1.57 {
		t.Error("Rx parameter not stored correctly")
	}
	if len(c.Gates[1].Params) == 0 || c.Gates[1].Params[0] != 3.14 {
		t.Error("Ry parameter not stored correctly")
	}
	if len(c.Gates[2].Params) == 0 || c.Gates[2].Params[0] != 0.785 {
		t.Error("Rz parameter not stored correctly")
	}
}

func TestAllSingleQubitGates(t *testing.T) {
	c := NewCircuit(1)
	c.H(0).X(0).Y(0).Z(0).S(0).T(0)

	expected := []GateType{GateH, GateX, GateY, GateZ, GateS, GateT}
	for i, gate := range c.Gates {
		if gate.Type != expected[i] {
			t.Errorf("Gate %d: expected %s, got %s", i, expected[i], gate.Type)
		}
	}
}

func TestAllTwoQubitGates(t *testing.T) {
	c := NewCircuit(2)
	c.CX(0, 1).CZ(0, 1).SWAP(0, 1)

	expected := []GateType{GateCX, GateCZ, GateSWAP}
	for i, gate := range c.Gates {
		if gate.Type != expected[i] {
			t.Errorf("Gate %d: expected %s, got %s", i, expected[i], gate.Type)
		}
	}
}

func TestMeasure(t *testing.T) {
	c := NewCircuit(2)
	c.H(0).Measure(0).Measure(1)

	if len(c.Gates) != 3 {
		t.Errorf("Expected 3 gates, got %d", len(c.Gates))
	}
	if c.Gates[1].Type != GateMeasure || c.Gates[2].Type != GateMeasure {
		t.Error("Expected measurement gates")
	}
}

func TestMetadata(t *testing.T) {
	c := NewCircuit(2)
	c.Metadata["author"] = "test"
	c.Metadata["version"] = "1.0"

	if c.Metadata["author"] != "test" {
		t.Error("Metadata not stored correctly")
	}
	if c.Metadata["version"] != "1.0" {
		t.Error("Metadata not stored correctly")
	}
}
