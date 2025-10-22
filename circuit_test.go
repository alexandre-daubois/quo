package quo

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewCircuit(t *testing.T) {
	c := NewCircuit(5)
	assert.Equal(t, 5, c.QubitCount, "Expected qubit count 5")
	assert.Equal(t, 0, len(c.Gates), "Expected 0 gates")
}

func TestNewCircuitPanicsOnInvalidQubitCount(t *testing.T) {
	assert.Panics(t, func() {
		NewCircuit(0)
	}, "Expected panic for 0 qubits")
}

func TestNewCircuitPanicsOnTooManyQubits(t *testing.T) {
	assert.Panics(t, func() {
		NewCircuit(26)
	}, "Expected panic for >25 qubits")
}

func TestAddSingleQubitGate(t *testing.T) {
	c := NewCircuit(3)
	c.H(0)

	assert.Equal(t, 1, len(c.Gates), "Expected 1 gate")
	assert.Equal(t, GateH, c.Gates[0].Type, "Expected Hadamard gate")
	assert.Equal(t, 1, len(c.Gates[0].Targets), "Expected 1 target")
	assert.Equal(t, Qubit(0), c.Gates[0].Targets[0], "Expected target qubit 0")
}

func TestAddTwoQubitGate(t *testing.T) {
	c := NewCircuit(3)
	c.CX(0, 1)

	assert.Equal(t, 1, len(c.Gates), "Expected 1 gate")
	assert.Equal(t, GateCX, c.Gates[0].Type, "Expected CNOT gate")
	assert.Equal(t, 2, len(c.Gates[0].Targets), "Expected 2 target qubits")
	assert.Equal(t, Qubit(0), c.Gates[0].Targets[0], "Expected target qubit 0")
	assert.Equal(t, Qubit(1), c.Gates[0].Targets[1], "Expected target qubit 1")
}

func TestFluentAPI(t *testing.T) {
	c := NewCircuit(3)
	c.H(0).CX(0, 1).X(2).Z(1)

	assert.Equal(t, 4, len(c.Gates), "Expected 4 gates")
}

func TestGateCountAndDepth(t *testing.T) {
	c := NewCircuit(2)
	c.H(0).CX(0, 1).X(1)

	assert.Equal(t, 3, c.GateCount(), "Expected gate count 3")
	assert.Equal(t, 3, c.Depth(), "Expected depth 3")
}

func TestInvalidQubitIndexPanics(t *testing.T) {
	assert.Panics(t, func() {
		c := NewCircuit(2)
		c.H(5) // Invalid: only qubits 0 and 1 exist
	}, "Expected panic for invalid qubit index")
}

func TestParametricGates(t *testing.T) {
	c := NewCircuit(1)
	c.Rx(0, 1.57).Ry(0, 3.14).Rz(0, 0.785)

	assert.Equal(t, 3, len(c.Gates), "Expected 3 gates")

	assert.NotEmpty(t, c.Gates[0].Params, "Rx should have parameters")
	assert.Equal(t, 1.57, c.Gates[0].Params[0], "Rx parameter not stored correctly")

	assert.NotEmpty(t, c.Gates[1].Params, "Ry should have parameters")
	assert.Equal(t, 3.14, c.Gates[1].Params[0], "Ry parameter not stored correctly")

	assert.NotEmpty(t, c.Gates[2].Params, "Rz should have parameters")
	assert.Equal(t, 0.785, c.Gates[2].Params[0], "Rz parameter not stored correctly")
}

func TestAllSingleQubitGates(t *testing.T) {
	c := NewCircuit(1)
	c.H(0).X(0).Y(0).Z(0).S(0).T(0)

	expected := []GateType{GateH, GateX, GateY, GateZ, GateS, GateT}
	for i, gate := range c.Gates {
		assert.Equal(t, expected[i], gate.Type, "Gate %d mismatch", i)
	}
}

func TestAllTwoQubitGates(t *testing.T) {
	c := NewCircuit(2)
	c.CX(0, 1).CZ(0, 1).SWAP(0, 1)

	expected := []GateType{GateCX, GateCZ, GateSWAP}
	for i, gate := range c.Gates {
		assert.Equal(t, expected[i], gate.Type, "Gate %d mismatch", i)
	}
}

func TestMeasure(t *testing.T) {
	c := NewCircuit(2)
	c.H(0).Measure(0).Measure(1)

	assert.Equal(t, 3, len(c.Gates), "Expected 3 gates")
	assert.Equal(t, GateMeasure, c.Gates[1].Type, "Expected measurement gate at index 1")
	assert.Equal(t, GateMeasure, c.Gates[2].Type, "Expected measurement gate at index 2")
}

func TestMetadata(t *testing.T) {
	c := NewCircuit(2)
	c.Metadata["author"] = "test"
	c.Metadata["version"] = "1.0"

	assert.Equal(t, "test", c.Metadata["author"], "Metadata author not stored correctly")
	assert.Equal(t, "1.0", c.Metadata["version"], "Metadata version not stored correctly")
}
