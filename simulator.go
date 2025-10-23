package quo

import (
	"fmt"
	"math"
	"sync/atomic"
	"time"
)

var jobCounter uint64

// SimulatorBackend implements the Backend interface for local quantum circuit simulation.
type SimulatorBackend struct{}

// NewSimulatorBackend creates a new local simulator backend.
func NewSimulatorBackend() *SimulatorBackend {
	return &SimulatorBackend{}
}

// Submit submits a circuit for local simulation.
// The backendName parameter is ignored since there's only one local simulator.
// Returns a Job that completes immediately with the simulation results.
func (sb *SimulatorBackend) Submit(circuit *Circuit, backendName string) (Job, error) {
	if circuit == nil {
		return nil, fmt.Errorf("circuit cannot be nil")
	}

	jobID := fmt.Sprintf("sim-%d-%d", time.Now().Unix(), atomic.AddUint64(&jobCounter, 1))

	result := runSimulation(circuit)

	return &SimulatorJob{
		id:     jobID,
		result: result,
		status: JobStatusCompleted,
	}, nil
}

// ListBackends returns information about the local simulator backend.
func (sb *SimulatorBackend) ListBackends() ([]BackendInfo, error) {
	return []BackendInfo{
		{
			Name:      "simulator",
			Type:      BackendTypeSimulator,
			Status:    BackendStatusOnline,
			NumQubits: 25, // Maximum supported qubits
			Version:   "1.0.0",
			Provider:  "quo",
		},
	}, nil
}

// SimulatorJob represents a completed local simulation job.
type SimulatorJob struct {
	id     string
	result *Result
	status JobStatus
}

// ID returns the unique identifier for this job.
func (sj *SimulatorJob) ID() string {
	return sj.id
}

// Status returns the current status of the job.
// Local simulation jobs complete immediately, so this always returns "completed".
func (sj *SimulatorJob) Status() (JobStatus, error) {
	return sj.status, nil
}

// Wait returns the simulation result immediately.
// Since local simulation is synchronous, the result is already available.
func (sj *SimulatorJob) Wait() (*Result, error) {
	if sj.status == JobStatusFailed {
		return nil, fmt.Errorf("job failed")
	}
	return sj.result, nil
}

// WaitWithTimeout returns the simulation result immediately, ignoring the timeout.
// Since local simulation completes instantly, the timeout is not used.
func (sj *SimulatorJob) WaitWithTimeout(timeout time.Duration) (*Result, error) {
	return sj.Wait()
}

// Cancel attempts to cancel the job.
// Since local simulation completes immediately, cancellation is not possible.
func (sj *SimulatorJob) Cancel() error {
	return fmt.Errorf("cannot cancel completed simulation job")
}

// runSimulation executes a circuit simulation using state vector simulation.
func runSimulation(circuit *Circuit) *Result {
	stateSize := 1 << circuit.QubitCount
	state := make([]complex128, stateSize)
	state[0] = 1.0

	for _, gate := range circuit.Gates {
		if gate.Type == GateMeasure {
			// Skip measurement gates in simulation
			// Measurements would collapse the state, but we just compute probabilities
			continue
		}
		applyGate(state, gate)
	}

	return &Result{
		StateVector:  state,
		Measurements: make(map[Qubit]int),
	}
}

// applyGate applies a gate to the current state vector.
func applyGate(state []complex128, gate Gate) {
	if len(gate.Targets) == 1 {
		applySingleQubitGate(state, gate)
	} else if len(gate.Targets) == 2 {
		applyTwoQubitGate(state, gate)
	} else if gate.Type == GateMCZ {
		applyMultiControlledZ(state, gate)
	}
}

// applySingleQubitGate applies a single-qubit gate.
func applySingleQubitGate(state []complex128, gate Gate) {
	target := int(gate.Targets[0])
	stateSize := len(state)

	newState := make([]complex128, stateSize)

	for i := 0; i < stateSize; i++ {
		targetBit := (i >> target) & 1
		pairedState := i ^ (1 << target)

		if targetBit == 0 {
			newState[i] += gate.Matrix[0]*state[i] + gate.Matrix[1]*state[pairedState]
		} else {
			newState[i] += gate.Matrix[2]*state[pairedState] + gate.Matrix[3]*state[i]
		}
	}

	copy(state, newState)
}

// applyTwoQubitGate applies a two-qubit gate.
func applyTwoQubitGate(state []complex128, gate Gate) {
	q0 := int(gate.Targets[0]) // control for cnot
	q1 := int(gate.Targets[1]) // target for cnot
	stateSize := len(state)

	newState := make([]complex128, stateSize)

	for i := 0; i < stateSize; i++ {
		bit_q0 := (i >> q0) & 1
		bit_q1 := (i >> q1) & 1

		// q0 is the more significant bit (leftmost in |q0 q1⟩)
		rowIdx := (bit_q0 << 1) | bit_q1

		for j := 0; j < 4; j++ {
			col_bit_q0 := (j >> 1) & 1
			col_bit_q1 := j & 1

			srcState := i
			srcState = setBit(srcState, q0, col_bit_q0)
			srcState = setBit(srcState, q1, col_bit_q1)

			matrixElement := gate.Matrix[rowIdx*4+j]
			newState[i] += matrixElement * state[srcState]
		}
	}

	copy(state, newState)
}

// setBit sets the bit at position pos to value (0 or 1) in num.
func setBit(num, pos, value int) int {
	if value == 0 {
		return num &^ (1 << pos) // Clear bit
	}
	return num | (1 << pos)
}

// applyMultiControlledZ applies a multi-controlled Z gate.
// All qubits except the last are controls, the last is the target.
// The phase is flipped only when all control qubits are |1⟩.
func applyMultiControlledZ(state []complex128, gate Gate) {
	qubits := gate.Targets
	stateSize := len(state)

	// For each basis state
	for i := 0; i < stateSize; i++ {
		// Check if all control qubits are |1⟩
		allControlsSet := true
		for _, qubit := range qubits {
			if ((i >> int(qubit)) & 1) == 0 {
				allControlsSet = false
				break
			}
		}

		// If all controls are |1⟩, flip the phase
		if allControlsSet {
			state[i] = -state[i]
		}
	}
}

// GetProbability returns the probability of measuring a specific basis state.
func GetProbability(state []complex128, stateIndex int) float64 {
	if stateIndex < 0 || stateIndex >= len(state) {
		return 0
	}
	amp := state[stateIndex]
	return real(amp)*real(amp) + imag(amp)*imag(amp)
}

// GetProbabilities returns probabilities for all basis states.
func GetProbabilities(state []complex128) []float64 {
	probs := make([]float64, len(state))
	for i, amp := range state {
		probs[i] = real(amp)*real(amp) + imag(amp)*imag(amp)
	}
	return probs
}

// Normalize ensures the state vector is normalized (for numerical stability).
func Normalize(state []complex128) {
	var norm float64
	for _, amp := range state {
		norm += real(amp)*real(amp) + imag(amp)*imag(amp)
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range state {
			state[i] /= complex(norm, 0)
		}
	}
}
