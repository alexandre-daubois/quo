package qo

import (
	"math"
	"strings"
	"testing"
)

func TestToQasm_SingleQubitGates(t *testing.T) {
	c := NewCircuit(1)
	c.H(0).X(0).Y(0).Z(0).S(0).T(0)

	qasm := c.ToQasm()

	expected := []string{
		"OPENQASM 2.0;",
		"include \"qelib1.inc\";",
		"qreg q[1];",
		"h q[0];",
		"x q[0];",
		"y q[0];",
		"z q[0];",
		"s q[0];",
		"t q[0];",
	}

	for _, exp := range expected {
		if !strings.Contains(qasm, exp) {
			t.Errorf("Expected QASM to contain '%s', but it didn't.\nGot:\n%s", exp, qasm)
		}
	}
}

func TestToQasm_RotationGates(t *testing.T) {
	c := NewCircuit(1)
	c.Rx(0, math.Pi/4).Ry(0, math.Pi/2).Rz(0, math.Pi).Phase(0, math.Pi/6)

	qasm := c.ToQasm()

	if !strings.Contains(qasm, "rx(") {
		t.Error("Expected rx gate in QASM")
	}
	if !strings.Contains(qasm, "ry(") {
		t.Error("Expected ry gate in QASM")
	}
	if !strings.Contains(qasm, "rz(") {
		t.Error("Expected rz gate in QASM")
	}
	// Phase gate should be exported as u1
	if !strings.Contains(qasm, "u1(") {
		t.Error("Expected u1 gate (Phase) in QASM")
	}
}

func TestToQasm_TwoQubitGates(t *testing.T) {
	c := NewCircuit(2)
	c.CX(0, 1).CZ(0, 1).SWAP(0, 1)

	qasm := c.ToQasm()

	expected := []string{
		"qreg q[2];",
		"cx q[0],q[1];",
		"cz q[0],q[1];",
		"swap q[0],q[1];",
	}

	for _, exp := range expected {
		if !strings.Contains(qasm, exp) {
			t.Errorf("Expected QASM to contain '%s', but it didn't.\nGot:\n%s", exp, qasm)
		}
	}
}

func TestToQasm_Measurements(t *testing.T) {
	c := NewCircuit(2)
	c.H(0).CX(0, 1).Measure(0).Measure(1)

	qasm := c.ToQasm()

	if !strings.Contains(qasm, "creg c[2];") {
		t.Error("Expected classical register declaration for 2 measurements")
	}

	if !strings.Contains(qasm, "measure q[0] -> c[0];") {
		t.Error("Expected first measurement: measure q[0] -> c[0];")
	}
	if !strings.Contains(qasm, "measure q[1] -> c[1];") {
		t.Error("Expected second measurement: measure q[1] -> c[1];")
	}
}

func TestToQasm_NoMeasurements(t *testing.T) {
	c := NewCircuit(2)
	c.H(0).CX(0, 1)

	qasm := c.ToQasm()

	if strings.Contains(qasm, "creg") {
		t.Error("Should not have classical register when there are no measurements")
	}
}

func TestToQasm_BellState(t *testing.T) {
	c := NewCircuit(2)
	c.H(0).CX(0, 1)

	qasm := c.ToQasm()

	expected := `OPENQASM 2.0;
include "qelib1.inc";

qreg q[2];

h q[0];
cx q[0],q[1];
`

	if qasm != expected {
		t.Errorf("Bell state QASM mismatch.\nExpected:\n%s\nGot:\n%s", expected, qasm)
	}
}

func TestToQasm_CRzDecomposition(t *testing.T) {
	c := NewCircuit(2)
	c.CRz(0, 1, math.Pi)

	qasm := c.ToQasm()

	expectedSubstrings := []string{
		"rz(",
		"cx q[0],q[1];",
	}

	for _, exp := range expectedSubstrings {
		if !strings.Contains(qasm, exp) {
			t.Errorf("Expected CRz decomposition to contain '%s', but it didn't.\nGot:\n%s", exp, qasm)
		}
	}

	rzCount := strings.Count(qasm, "rz(")
	cxCount := strings.Count(qasm, "cx q[0],q[1];")

	if rzCount != 2 {
		t.Errorf("Expected 2 rz gates in CRz decomposition, got %d", rzCount)
	}
	if cxCount != 2 {
		t.Errorf("Expected 2 cx gates in CRz decomposition, got %d", cxCount)
	}
}

func TestToQasm_MCZ_TwoQubits(t *testing.T) {
	c := NewCircuit(2)
	c.MCZ(0, 1)

	qasm := c.ToQasm()

	if !strings.Contains(qasm, "cz q[0],q[1];") {
		t.Error("Expected MCZ with 2 qubits to be exported as cz")
	}
}

func TestToQasm_MCZ_MoreThanTwoQubits_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic for MCZ with more than 2 qubits")
		}
	}()

	c := NewCircuit(3)
	c.MCZ(0, 1, 2)

	_ = c.ToQasm()
}

func TestToQasm_MultipleQubits(t *testing.T) {
	c := NewCircuit(5)
	c.H(0).H(1).H(2).H(3).H(4)

	qasm := c.ToQasm()

	if !strings.Contains(qasm, "qreg q[5];") {
		t.Error("Expected quantum register with 5 qubits")
	}

	// Count Hadamard gates
	hCount := strings.Count(qasm, "h q[")
	if hCount != 5 {
		t.Errorf("Expected 5 Hadamard gates, got %d", hCount)
	}
}

func TestToQasm_ComplexCircuit(t *testing.T) {
	c := NewCircuit(3)
	c.H(0)
	c.CX(0, 1)
	c.CX(1, 2)
	c.Rx(0, math.Pi/4)
	c.Ry(1, math.Pi/2)
	c.CZ(0, 2)
	c.Measure(0)
	c.Measure(1)
	c.Measure(2)

	qasm := c.ToQasm()

	// Verify structure
	if !strings.Contains(qasm, "OPENQASM 2.0;") {
		t.Error("Missing QASM version header")
	}
	if !strings.Contains(qasm, "qreg q[3];") {
		t.Error("Missing quantum register")
	}
	if !strings.Contains(qasm, "creg c[3];") {
		t.Error("Missing classical register")
	}

	gates := []string{"h q[0];", "cx q[0],q[1];", "cx q[1],q[2];", "rx(", "ry(", "cz q[0],q[2];"}
	for _, gate := range gates {
		if !strings.Contains(qasm, gate) {
			t.Errorf("Missing gate '%s' in QASM output", gate)
		}
	}

	measurements := []string{
		"measure q[0] -> c[0];",
		"measure q[1] -> c[1];",
		"measure q[2] -> c[2];",
	}
	for _, meas := range measurements {
		if !strings.Contains(qasm, meas) {
			t.Errorf("Missing measurement '%s' in QASM output", meas)
		}
	}
}

func TestCountMeasurements(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(*Circuit)
		expected int
	}{
		{
			name:     "no measurements",
			setup:    func(c *Circuit) { c.H(0).X(0) },
			expected: 0,
		},
		{
			name:     "one measurement",
			setup:    func(c *Circuit) { c.H(0).Measure(0) },
			expected: 1,
		},
		{
			name: "multiple measurements",
			setup: func(c *Circuit) {
				c.H(0).H(1).Measure(0).Measure(1)
			},
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewCircuit(2)
			tt.setup(c)
			count := c.countMeasurements()
			if count != tt.expected {
				t.Errorf("countMeasurements() = %d, want %d", count, tt.expected)
			}
		})
	}
}
