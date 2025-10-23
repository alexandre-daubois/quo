package quo

import (
	"math"
	"math/cmplx"
	"testing"

	"github.com/stretchr/testify/assert"
)

const epsilon = 1e-10

// isUnitary checks if a 2x2 matrix is unitary (U† U = I).
func isUnitary2x2(matrix []complex128) bool {
	if len(matrix) != 4 {
		return false
	}

	// Compute U† U
	// U = [[a, b], [c, d]]
	// U† = [[a*, c*], [b*, d*]]
	// U† U should be [[1, 0], [0, 1]]

	a, b := matrix[0], matrix[1]
	c, d := matrix[2], matrix[3]

	// First row, first column: a*·a + b*·b
	r00 := cmplx.Conj(a)*a + cmplx.Conj(b)*b
	// First row, second column: a*·c + b*·d
	r01 := cmplx.Conj(a)*c + cmplx.Conj(b)*d
	// Second row, first column: c*·a + d*·b
	r10 := cmplx.Conj(c)*a + cmplx.Conj(d)*b
	// Second row, second column: c*·c + d*·d
	r11 := cmplx.Conj(c)*c + cmplx.Conj(d)*d

	// Check if result is identity matrix
	return cmplx.Abs(r00-1) < epsilon &&
		cmplx.Abs(r01) < epsilon &&
		cmplx.Abs(r10) < epsilon &&
		cmplx.Abs(r11-1) < epsilon
}

// isUnitary4x4 checks if a 4x4 matrix is unitary.
func isUnitary4x4(matrix []complex128) bool {
	if len(matrix) != 16 {
		return false
	}

	// Compute U† U and check if it equals I
	result := make([]complex128, 16)

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			var sum complex128
			for k := 0; k < 4; k++ {
				// result[i][j] = sum of conj(U[k][i]) * U[k][j]
				sum += cmplx.Conj(matrix[k*4+i]) * matrix[k*4+j]
			}
			result[i*4+j] = sum
		}
	}

	// Check if result is identity
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			expected := complex128(0)
			if i == j {
				expected = 1
			}
			if cmplx.Abs(result[i*4+j]-expected) > epsilon {
				return false
			}
		}
	}

	return true
}

func TestHadamardUnitary(t *testing.T) {
	assert.True(t, isUnitary2x2(matrixH), "Hadamard matrix is not unitary")
}

func TestPauliXUnitary(t *testing.T) {
	assert.True(t, isUnitary2x2(matrixX), "Pauli-X matrix is not unitary")
}

func TestPauliYUnitary(t *testing.T) {
	assert.True(t, isUnitary2x2(matrixY), "Pauli-Y matrix is not unitary")
}

func TestPauliZUnitary(t *testing.T) {
	assert.True(t, isUnitary2x2(matrixZ), "Pauli-Z matrix is not unitary")
}

func TestSGateUnitary(t *testing.T) {
	assert.True(t, isUnitary2x2(matrixS), "S gate matrix is not unitary")
}

func TestTGateUnitary(t *testing.T) {
	assert.True(t, isUnitary2x2(matrixT), "T gate matrix is not unitary")
}

func TestRotationGatesUnitary(t *testing.T) {
	angles := []float64{0, math.Pi / 4, math.Pi / 2, math.Pi, 2 * math.Pi}

	for _, theta := range angles {
		assert.True(t, isUnitary2x2(matrixRx(theta)), "Rx(%v) is not unitary", theta)
		assert.True(t, isUnitary2x2(matrixRy(theta)), "Ry(%v) is not unitary", theta)
		assert.True(t, isUnitary2x2(matrixRz(theta)), "Rz(%v) is not unitary", theta)
	}
}

func TestCNOTUnitary(t *testing.T) {
	assert.True(t, isUnitary4x4(matrixCX), "CNOT matrix is not unitary")
}

func TestCZUnitary(t *testing.T) {
	assert.True(t, isUnitary4x4(matrixCZ), "CZ matrix is not unitary")
}

func TestSWAPUnitary(t *testing.T) {
	assert.True(t, isUnitary4x4(matrixSWAP), "SWAP matrix is not unitary")
}

// Test that Pauli-X is indeed a NOT gate
func TestPauliXFlipsState(t *testing.T) {
	c := NewCircuit(1)
	c.X(0)

	backend := NewSimulatorBackend()
	job, _ := backend.Submit(c, "simulator")
	result, _ := job.Wait()

	// After X on |0⟩, we should have |1⟩
	probs := result.Probabilities()
	assert.InDelta(t, 0.0, probs[0], epsilon, "Expected |0⟩ probability to be 0")
	assert.InDelta(t, 1.0, probs[1], epsilon, "Expected |1⟩ probability to be 1")
}

// Test Hadamard creates superposition
func TestHadamardSuperposition(t *testing.T) {
	c := NewCircuit(1)
	c.H(0)

	backend := NewSimulatorBackend()
	job, _ := backend.Submit(c, "simulator")
	result, _ := job.Wait()

	// After H on |0⟩, we should have equal superposition
	probs := result.Probabilities()
	expected := 0.5
	assert.InDelta(t, expected, probs[0], epsilon, "Expected |0⟩ probability to be %v", expected)
	assert.InDelta(t, expected, probs[1], epsilon, "Expected |1⟩ probability to be %v", expected)
}

// Test that H·H = I (applying Hadamard twice returns to original state)
func TestHadamardInvolution(t *testing.T) {
	c := NewCircuit(1)
	c.H(0).H(0)

	backend := NewSimulatorBackend()
	job, _ := backend.Submit(c, "simulator")
	result, _ := job.Wait()

	// After H·H on |0⟩, we should be back to |0⟩
	probs := result.Probabilities()
	assert.InDelta(t, 1.0, probs[0], epsilon, "Expected |0⟩ probability to be 1")
	assert.InDelta(t, 0.0, probs[1], epsilon, "Expected |1⟩ probability to be 0")
}
