package quo

import (
	"math"
)

// Simulator simulates a quantum circuit using state vector simulation.
type Simulator struct {
	circuit *Circuit
	state   []complex128
}

// NewSimulator creates a new simulator for the given circuit.
func NewSimulator(circuit *Circuit) *Simulator {
	stateSize := 1 << circuit.QubitCount
	state := make([]complex128, stateSize)
	// Initialize to |0...0⟩ state
	state[0] = 1.0
	return &Simulator{
		circuit: circuit,
		state:   state,
	}
}

// Run executes the circuit and returns the result.
func (s *Simulator) Run() *Result {
	for _, gate := range s.circuit.Gates {
		if gate.Type == GateMeasure {
			// Skip measurement gates in this simple implementation
			// Measurements would collapse the state, but we just compute probabilities
			continue
		}
		s.applyGate(gate)
	}

	return &Result{
		StateVector:  s.state,
		Measurements: make(map[Qubit]int),
	}
}

// applyGate applies a gate to the current state vector.
func (s *Simulator) applyGate(gate Gate) {
	if len(gate.Targets) == 1 {
		s.applySingleQubitGate(gate)
	} else if len(gate.Targets) == 2 {
		s.applyTwoQubitGate(gate)
	} else if gate.Type == GateMCZ {
		s.applyMultiControlledZ(gate)
	}
}

// applySingleQubitGate applies a single-qubit gate.
func (s *Simulator) applySingleQubitGate(gate Gate) {
	target := int(gate.Targets[0])
	stateSize := len(s.state)

	newState := make([]complex128, stateSize)

	for i := 0; i < stateSize; i++ {
		// Extract the bit value of the target qubit in state i
		targetBit := (i >> target) & 1

		// Determine the paired state (with target qubit flipped)
		pairedState := i ^ (1 << target)

		if targetBit == 0 {
			newState[i] += gate.Matrix[0]*s.state[i] + gate.Matrix[1]*s.state[pairedState]
		} else {
			newState[i] += gate.Matrix[2]*s.state[pairedState] + gate.Matrix[3]*s.state[i]
		}
	}

	s.state = newState
}

// applyTwoQubitGate applies a two-qubit gate.
func (s *Simulator) applyTwoQubitGate(gate Gate) {
	q0 := int(gate.Targets[0]) // control for cnot
	q1 := int(gate.Targets[1]) // target for cnot
	stateSize := len(s.state)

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
			newState[i] += matrixElement * s.state[srcState]
		}
	}

	s.state = newState
}

// setBit sets the bit at position pos to value (0 or 1) in num.
func setBit(num, pos, value int) int {
	if value == 0 {
		return num &^ (1 << pos) // Clear bit
	}
	return num | (1 << pos)
}

// GetState returns a copy of the current state vector.
func (s *Simulator) GetState() []complex128 {
	state := make([]complex128, len(s.state))
	copy(state, s.state)
	return state
}

// GetProbability returns the probability of measuring a specific basis state.
func (s *Simulator) GetProbability(state int) float64 {
	if state < 0 || state >= len(s.state) {
		return 0
	}
	amp := s.state[state]
	return real(amp)*real(amp) + imag(amp)*imag(amp)
}

// GetProbabilities returns probabilities for all basis states.
func (s *Simulator) GetProbabilities() []float64 {
	probs := make([]float64, len(s.state))
	for i, amp := range s.state {
		probs[i] = real(amp)*real(amp) + imag(amp)*imag(amp)
	}
	return probs
}

// Normalize ensures the state vector is normalized (for numerical stability).
func (s *Simulator) Normalize() {
	var norm float64
	for _, amp := range s.state {
		norm += real(amp)*real(amp) + imag(amp)*imag(amp)
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range s.state {
			s.state[i] /= complex(norm, 0)
		}
	}
}

// applyMultiControlledZ applies a multi-controlled Z gate.
// All qubits except the last are controls, the last is the target.
// The phase is flipped only when all control qubits are |1⟩.
func (s *Simulator) applyMultiControlledZ(gate Gate) {
	qubits := gate.Targets
	stateSize := len(s.state)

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
			s.state[i] = -s.state[i]
		}
	}
}
