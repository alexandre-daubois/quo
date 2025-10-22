package quo

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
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
		assert.Contains(t, qasm, exp, "Expected QASM to contain '%s'", exp)
	}
}

func TestToQasm_RotationGates(t *testing.T) {
	c := NewCircuit(1)
	c.Rx(0, math.Pi/4).Ry(0, math.Pi/2).Rz(0, math.Pi).Phase(0, math.Pi/6)

	qasm := c.ToQasm()

	assert.Contains(t, qasm, "rx(", "Expected rx gate in QASM")
	assert.Contains(t, qasm, "ry(", "Expected ry gate in QASM")
	assert.Contains(t, qasm, "rz(", "Expected rz gate in QASM")
	assert.Contains(t, qasm, "u1(", "Expected u1 gate (Phase) in QASM")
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
		assert.Contains(t, qasm, exp, "Expected QASM to contain '%s'", exp)
	}
}

func TestToQasm_Measurements(t *testing.T) {
	c := NewCircuit(2)
	c.H(0).CX(0, 1).Measure(0).Measure(1)

	qasm := c.ToQasm()

	assert.Contains(t, qasm, "creg c[2];", "Expected classical register declaration for 2 measurements")
	assert.Contains(t, qasm, "measure q[0] -> c[0];", "Expected first measurement")
	assert.Contains(t, qasm, "measure q[1] -> c[1];", "Expected second measurement")
}

func TestToQasm_NoMeasurements(t *testing.T) {
	c := NewCircuit(2)
	c.H(0).CX(0, 1)

	qasm := c.ToQasm()

	assert.NotContains(t, qasm, "creg", "Should not have classical register when there are no measurements")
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

	assert.Equal(t, expected, qasm, "Bell state QASM mismatch")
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
		assert.Contains(t, qasm, exp, "Expected CRz decomposition to contain '%s'", exp)
	}

	rzCount := strings.Count(qasm, "rz(")
	cxCount := strings.Count(qasm, "cx q[0],q[1];")

	assert.Equal(t, 2, rzCount, "Expected 2 rz gates in CRz decomposition")
	assert.Equal(t, 2, cxCount, "Expected 2 cx gates in CRz decomposition")
}

func TestToQasm_MCZ_TwoQubits(t *testing.T) {
	c := NewCircuit(2)
	c.MCZ(0, 1)

	qasm := c.ToQasm()

	assert.Contains(t, qasm, "cz q[0],q[1];", "Expected MCZ with 2 qubits to be exported as cz")
}

func TestToQasm_MCZ_MoreThanTwoQubits_Panics(t *testing.T) {
	assert.Panics(t, func() {
		c := NewCircuit(3)
		c.MCZ(0, 1, 2)
		_ = c.ToQasm()
	}, "Expected panic for MCZ with more than 2 qubits")
}

func TestToQasm_MultipleQubits(t *testing.T) {
	c := NewCircuit(5)
	c.H(0).H(1).H(2).H(3).H(4)

	qasm := c.ToQasm()

	assert.Contains(t, qasm, "qreg q[5];", "Expected quantum register with 5 qubits")

	hCount := strings.Count(qasm, "h q[")
	assert.Equal(t, 5, hCount, "Expected 5 Hadamard gates")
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

	assert.Contains(t, qasm, "OPENQASM 2.0;", "Missing QASM version header")
	assert.Contains(t, qasm, "qreg q[3];", "Missing quantum register")
	assert.Contains(t, qasm, "creg c[3];", "Missing classical register")

	gates := []string{"h q[0];", "cx q[0],q[1];", "cx q[1],q[2];", "rx(", "ry(", "cz q[0],q[2];"}
	for _, gate := range gates {
		assert.Contains(t, qasm, gate, "Missing gate '%s' in QASM output", gate)
	}

	measurements := []string{
		"measure q[0] -> c[0];",
		"measure q[1] -> c[1];",
		"measure q[2] -> c[2];",
	}
	for _, meas := range measurements {
		assert.Contains(t, qasm, meas, "Missing measurement '%s' in QASM output", meas)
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
			assert.Equal(t, tt.expected, count, "countMeasurements() mismatch")
		})
	}
}
