package quo

import (
	"bytes"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatKet(t *testing.T) {
	tests := []struct {
		state     int
		numQubits int
		expected  string
	}{
		{0, 1, "0"},
		{1, 1, "1"},
		{0, 2, "00"},
		{1, 2, "01"},
		{2, 2, "10"},
		{3, 2, "11"},
		{5, 3, "101"},
		{7, 3, "111"},
		{0, 3, "000"},
	}

	for _, tt := range tests {
		result := formatKet(tt.state, tt.numQubits)
		assert.Equal(t, tt.expected, result, "formatKet(%d, %d) mismatch", tt.state, tt.numQubits)
	}
}

func TestPrettyPrintProbabilities(t *testing.T) {
	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Create Bell state
	c := NewCircuit(2)
	c.H(0).CX(0, 1)
	sim := NewSimulator(c)
	result := sim.Run()

	// Call PrettyPrint
	result.PrettyPrintProbabilities()

	// Restore stdout
	w.Close()
	os.Stdout = oldStdout

	// Read captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// Verify output contains expected elements
	assert.Contains(t, output, "Quantum State:", "Output should contain 'Quantum State:'")
	assert.Contains(t, output, "|00⟩", "Output should contain '|00⟩'")
	assert.Contains(t, output, "|11⟩", "Output should contain '|11⟩'")
	assert.Contains(t, output, "50.00%", "Output should contain '50.00%'")
	assert.Contains(t, output, "Amplitude:", "Output should contain 'Amplitude:'")

	// Verify it does NOT contain |01⟩ or |10⟩ (zero probability)
	assert.NotContains(t, output, "|01⟩", "Output should NOT contain '|01⟩' (zero probability)")
	assert.NotContains(t, output, "|10⟩", "Output should NOT contain '|10⟩' (zero probability)")
}

func TestPrettyPrintSingleQubit(t *testing.T) {
	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Create simple X gate state
	c := NewCircuit(1)
	c.X(0)
	sim := NewSimulator(c)
	result := sim.Run()

	result.PrettyPrintProbabilities()

	// Restore stdout
	w.Close()
	os.Stdout = oldStdout

	// Read captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// Should only show |1⟩ with 100%
	assert.Contains(t, output, "|1⟩", "Output should contain '|1⟩'")
	assert.Contains(t, output, "100.00%", "Output should contain '100.00%'")
	assert.NotContains(t, output, "|0⟩", "Output should NOT contain '|0⟩' (zero probability)")
}

func TestProbabilitiesMethod(t *testing.T) {
	c := NewCircuit(2)
	c.H(0).CX(0, 1)

	sim := NewSimulator(c)
	result := sim.Run()

	probs := result.Probabilities()

	// Check length
	assert.Equal(t, 4, len(probs), "Expected 4 probabilities")

	// Check Bell state probabilities
	epsilon := 1e-10
	assert.InDelta(t, 0.5, probs[0], epsilon, "Expected probs[0] ≈ 0.5")
	assert.InDelta(t, 0.5, probs[3], epsilon, "Expected probs[3] ≈ 0.5")
	assert.InDelta(t, 0.0, probs[1], epsilon, "Expected probs[1] ≈ 0")
	assert.InDelta(t, 0.0, probs[2], epsilon, "Expected probs[2] ≈ 0")
}

func TestAmplitudeMethod(t *testing.T) {
	c := NewCircuit(1)
	c.H(0)

	sim := NewSimulator(c)
	result := sim.Run()

	// Check amplitude retrieval
	amp0 := result.Amplitude(0)
	amp1 := result.Amplitude(1)

	epsilon := 1e-10
	expectedReal := 0.7071067811865476

	assert.InDelta(t, expectedReal, real(amp0), epsilon, "Expected amplitude real part for |0⟩")
	assert.InDelta(t, expectedReal, real(amp1), epsilon, "Expected amplitude real part for |1⟩")

	// Test out of bounds
	ampOutOfBounds := result.Amplitude(10)
	assert.Equal(t, complex128(0), ampOutOfBounds, "Expected 0 for out of bounds amplitude")

	ampNegative := result.Amplitude(-1)
	assert.Equal(t, complex128(0), ampNegative, "Expected 0 for negative index")
}
