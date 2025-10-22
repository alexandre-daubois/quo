package qo

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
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
		if result != tt.expected {
			t.Errorf("formatKet(%d, %d) = %s, want %s",
				tt.state, tt.numQubits, result, tt.expected)
		}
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
	if !strings.Contains(output, "Quantum State:") {
		t.Error("Output should contain 'Quantum State:'")
	}
	if !strings.Contains(output, "|00⟩") {
		t.Error("Output should contain '|00⟩'")
	}
	if !strings.Contains(output, "|11⟩") {
		t.Error("Output should contain '|11⟩'")
	}
	if !strings.Contains(output, "50.00%") {
		t.Error("Output should contain '50.00%'")
	}
	if !strings.Contains(output, "Amplitude:") {
		t.Error("Output should contain 'Amplitude:'")
	}

	// Verify it does NOT contain |01⟩ or |10⟩ (zero probability)
	if strings.Contains(output, "|01⟩") {
		t.Error("Output should NOT contain '|01⟩' (zero probability)")
	}
	if strings.Contains(output, "|10⟩") {
		t.Error("Output should NOT contain '|10⟩' (zero probability)")
	}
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
	if !strings.Contains(output, "|1⟩") {
		t.Error("Output should contain '|1⟩'")
	}
	if !strings.Contains(output, "100.00%") {
		t.Error("Output should contain '100.00%'")
	}
	if strings.Contains(output, "|0⟩") {
		t.Error("Output should NOT contain '|0⟩' (zero probability)")
	}
}

func TestProbabilitiesMethod(t *testing.T) {
	c := NewCircuit(2)
	c.H(0).CX(0, 1)

	sim := NewSimulator(c)
	result := sim.Run()

	probs := result.Probabilities()

	// Check length
	if len(probs) != 4 {
		t.Errorf("Expected 4 probabilities, got %d", len(probs))
	}

	// Check Bell state probabilities
	epsilon := 1e-10
	if probs[0] < 0.5-epsilon || probs[0] > 0.5+epsilon {
		t.Errorf("Expected probs[0] ≈ 0.5, got %v", probs[0])
	}
	if probs[3] < 0.5-epsilon || probs[3] > 0.5+epsilon {
		t.Errorf("Expected probs[3] ≈ 0.5, got %v", probs[3])
	}
	if probs[1] > epsilon || probs[2] > epsilon {
		t.Errorf("Expected probs[1] and probs[2] ≈ 0, got %v and %v", probs[1], probs[2])
	}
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

	if real(amp0) < expectedReal-epsilon || real(amp0) > expectedReal+epsilon {
		t.Errorf("Expected amplitude real part ≈ %v, got %v", expectedReal, real(amp0))
	}

	if real(amp1) < expectedReal-epsilon || real(amp1) > expectedReal+epsilon {
		t.Errorf("Expected amplitude real part ≈ %v, got %v", expectedReal, real(amp1))
	}

	// Test out of bounds
	ampOutOfBounds := result.Amplitude(10)
	if ampOutOfBounds != 0 {
		t.Errorf("Expected 0 for out of bounds amplitude, got %v", ampOutOfBounds)
	}

	ampNegative := result.Amplitude(-1)
	if ampNegative != 0 {
		t.Errorf("Expected 0 for negative index, got %v", ampNegative)
	}
}
