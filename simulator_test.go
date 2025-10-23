package quo

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSimulatorInitialState(t *testing.T) {
	c := NewCircuit(2)
	backend := NewSimulatorBackend()
	job, err := backend.Submit(c, "simulator")
	assert.NoError(t, err)

	result, err := job.Wait()
	assert.NoError(t, err)

	probs := result.Probabilities()

	assert.InDelta(t, 1.0, probs[0], epsilon, "Expected |00⟩ probability to be 1")
	for i := 1; i < len(probs); i++ {
		assert.InDelta(t, 0.0, probs[i], epsilon, "Expected state %d probability to be 0", i)
	}
}

func TestSimulatorSingleQubitX(t *testing.T) {
	c := NewCircuit(1)
	c.X(0)

	backend := NewSimulatorBackend()
	job, err := backend.Submit(c, "simulator")
	assert.NoError(t, err)

	result, err := job.Wait()
	assert.NoError(t, err)

	probs := result.Probabilities()

	assert.InDelta(t, 0.0, probs[0], epsilon, "Expected |0⟩ probability to be 0")
	assert.InDelta(t, 1.0, probs[1], epsilon, "Expected |1⟩ probability to be 1")
}

func TestSimulatorHadamard(t *testing.T) {
	c := NewCircuit(1)
	c.H(0)

	backend := NewSimulatorBackend()
	job, err := backend.Submit(c, "simulator")
	assert.NoError(t, err)

	result, err := job.Wait()
	assert.NoError(t, err)

	probs := result.Probabilities()

	expected := 0.5
	assert.InDelta(t, expected, probs[0], epsilon, "Expected |0⟩ probability to be %v", expected)
	assert.InDelta(t, expected, probs[1], epsilon, "Expected |1⟩ probability to be %v", expected)
}

func TestSimulatorCNOT(t *testing.T) {
	c := NewCircuit(2)
	c.X(0)     // Set control to |1⟩
	c.CX(0, 1) // CNOT: should flip target

	backend := NewSimulatorBackend()
	job, err := backend.Submit(c, "simulator")
	assert.NoError(t, err)

	result, err := job.Wait()
	assert.NoError(t, err)

	probs := result.Probabilities()

	assert.InDelta(t, 1.0, probs[3], epsilon, "Expected |11⟩ probability to be 1")
	for i := 0; i < 3; i++ {
		assert.InDelta(t, 0.0, probs[i], epsilon, "Expected state %d probability to be 0", i)
	}
}

// TestBellState tests the creation of a Bell state (maximal entanglement)
// Bell state: (|00⟩ + |11⟩) / √2
func TestBellState(t *testing.T) {
	c := NewCircuit(2)
	c.H(0)     // Create superposition on qubit 0
	c.CX(0, 1) // Entangle qubit 1 with qubit 0

	backend := NewSimulatorBackend()
	job, err := backend.Submit(c, "simulator")
	assert.NoError(t, err)

	result, err := job.Wait()
	assert.NoError(t, err)

	probs := result.Probabilities()

	expected := 0.5

	assert.InDelta(t, expected, probs[0], epsilon, "Expected |00⟩ probability to be %v", expected)
	assert.InDelta(t, 0.0, probs[1], epsilon, "Expected |01⟩ probability to be 0")
	assert.InDelta(t, 0.0, probs[2], epsilon, "Expected |10⟩ probability to be 0")
	assert.InDelta(t, expected, probs[3], epsilon, "Expected |11⟩ probability to be %v", expected)

	state := result.StateVector
	expectedAmp := complex(1/math.Sqrt2, 0)

	assert.InDelta(t, real(expectedAmp), real(state[0]), epsilon, "Expected amplitude for |00⟩")
	assert.InDelta(t, imag(expectedAmp), imag(state[0]), epsilon, "Expected amplitude for |00⟩")
	assert.InDelta(t, real(expectedAmp), real(state[3]), epsilon, "Expected amplitude for |11⟩")
	assert.InDelta(t, imag(expectedAmp), imag(state[3]), epsilon, "Expected amplitude for |11⟩")
}

func TestThreeQubitGHZState(t *testing.T) {
	// GHZ state: (|000⟩ + |111⟩) / √2
	c := NewCircuit(3)
	c.H(0)
	c.CX(0, 1)
	c.CX(0, 2)

	backend := NewSimulatorBackend()
	job, err := backend.Submit(c, "simulator")
	assert.NoError(t, err)

	result, err := job.Wait()
	assert.NoError(t, err)

	probs := result.Probabilities()

	expected := 0.5

	assert.InDelta(t, expected, probs[0], epsilon, "Expected |000⟩ probability to be %v", expected)
	assert.InDelta(t, expected, probs[7], epsilon, "Expected |111⟩ probability to be %v", expected)

	for i := 1; i < 7; i++ {
		assert.InDelta(t, 0.0, probs[i], epsilon, "Expected state %d probability to be 0", i)
	}
}

func TestSWAPGate(t *testing.T) {
	c := NewCircuit(2)
	c.X(0)       // Set qubit 0 to |1⟩, giving |01⟩ = state 1
	c.SWAP(0, 1) // Swap qubits 0 and 1

	backend := NewSimulatorBackend()
	job, err := backend.Submit(c, "simulator")
	assert.NoError(t, err)

	result, err := job.Wait()
	assert.NoError(t, err)

	probs := result.Probabilities()

	// After X(0): |01⟩ (qubit 0 = 1, qubit 1 = 0) = state 1
	// After SWAP(0,1): |10⟩ (qubit 0 = 0, qubit 1 = 1) = state 2
	assert.InDelta(t, 1.0, probs[2], epsilon, "Expected |10⟩ probability to be 1")
	for i := 0; i < 4; i++ {
		if i != 2 {
			assert.InDelta(t, 0.0, probs[i], epsilon, "Expected state %d probability to be 0", i)
		}
	}
}

func TestCZGate(t *testing.T) {
	c := NewCircuit(2)
	c.H(0)
	c.H(1)
	c.CZ(0, 1)

	backend := NewSimulatorBackend()
	job, err := backend.Submit(c, "simulator")
	assert.NoError(t, err)

	result, err := job.Wait()
	assert.NoError(t, err)

	probs := result.Probabilities()

	expected := 0.25
	for i := 0; i < 4; i++ {
		assert.InDelta(t, expected, probs[i], epsilon, "Expected state %d probability to be %v", i, expected)
	}
}

func TestRotationGates(t *testing.T) {
	// Test Rx(π) which should be equivalent to -iX
	c := NewCircuit(1)
	c.Rx(0, math.Pi)

	backend := NewSimulatorBackend()
	job, err := backend.Submit(c, "simulator")
	assert.NoError(t, err)

	result, err := job.Wait()
	assert.NoError(t, err)

	probs := result.Probabilities()

	assert.InDelta(t, 1.0, probs[1], epsilon, "Expected |1⟩ probability to be 1 after Rx(π)")
}

func TestNormalize(t *testing.T) {
	c := NewCircuit(2)
	c.H(0).H(1)

	backend := NewSimulatorBackend()
	job, err := backend.Submit(c, "simulator")
	assert.NoError(t, err)

	result, err := job.Wait()
	assert.NoError(t, err)

	var norm float64
	for _, amp := range result.StateVector {
		norm += real(amp)*real(amp) + imag(amp)*imag(amp)
	}

	assert.InDelta(t, 1.0, norm, epsilon, "Expected state to be normalized (norm=1)")
}

func TestLargerCircuit(t *testing.T) {
	c := NewCircuit(5)
	c.H(0).H(1).H(2).H(3).H(4)

	backend := NewSimulatorBackend()
	job, err := backend.Submit(c, "simulator")
	assert.NoError(t, err)

	result, err := job.Wait()
	assert.NoError(t, err)

	probs := result.Probabilities()

	expected := 1.0 / 32.0
	for i := 0; i < 32; i++ {
		assert.InDelta(t, expected, probs[i], epsilon, "Expected state %d probability to be %v", i, expected)
	}
}

func TestGetStateAndAmplitude(t *testing.T) {
	c := NewCircuit(2)
	c.H(0).CX(0, 1)

	backend := NewSimulatorBackend()
	job, err := backend.Submit(c, "simulator")
	assert.NoError(t, err)

	result, err := job.Wait()
	assert.NoError(t, err)

	amp0 := result.Amplitude(0)
	amp3 := result.Amplitude(3)

	expectedAmp := 1 / math.Sqrt2
	assert.InDelta(t, expectedAmp, real(amp0), epsilon, "Expected amplitude for |00⟩")
	assert.InDelta(t, expectedAmp, real(amp3), epsilon, "Expected amplitude for |11⟩")

	amp := result.Amplitude(-1)
	assert.Equal(t, complex128(0), amp, "Expected 0 for out of bounds amplitude")
	amp = result.Amplitude(100)
	assert.Equal(t, complex128(0), amp, "Expected 0 for out of bounds amplitude")
}

func TestJobInterface(t *testing.T) {
	c := NewCircuit(1)
	c.H(0)

	backend := NewSimulatorBackend()
	job, err := backend.Submit(c, "simulator")
	assert.NoError(t, err)
	assert.NotNil(t, job)

	assert.NotEmpty(t, job.ID())

	status, err := job.Status()
	assert.NoError(t, err)
	assert.Equal(t, JobStatusCompleted, status)

	result, err := job.WaitWithTimeout(0)
	assert.NoError(t, err)
	assert.NotNil(t, result)

	err = job.Cancel()
	assert.Error(t, err)
}

func TestBackendInterface(t *testing.T) {
	backend := NewSimulatorBackend()
	assert.NotNil(t, backend)

	backends, err := backend.ListBackends()
	assert.NoError(t, err)
	assert.Len(t, backends, 1)
	assert.Equal(t, "simulator", backends[0].Name)
	assert.Equal(t, BackendTypeSimulator, backends[0].Type)
	assert.Equal(t, BackendStatusOnline, backends[0].Status)
	assert.Equal(t, 25, backends[0].NumQubits)
	assert.Equal(t, "quo", backends[0].Provider)
}

// BenchmarkBellState benchmarks Bell state creation
func BenchmarkBellState(b *testing.B) {
	for i := 0; i < b.N; i++ {
		c := NewCircuit(2)
		c.H(0).CX(0, 1)
		backend := NewSimulatorBackend()
		job, _ := backend.Submit(c, "simulator")
		job.Wait()
	}
}

// BenchmarkLargeCircuit benchmarks a larger circuit
func BenchmarkLargeCircuit(b *testing.B) {
	for i := 0; i < b.N; i++ {
		c := NewCircuit(10)
		for j := 0; j < 10; j++ {
			c.H(Qubit(j))
		}
		for j := 0; j < 9; j++ {
			c.CX(Qubit(j), Qubit(j+1))
		}
		backend := NewSimulatorBackend()
		job, _ := backend.Submit(c, "simulator")
		job.Wait()
	}
}
