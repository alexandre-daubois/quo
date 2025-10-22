package quo

import (
	"fmt"
	"math"
	"math/cmplx"
	"strings"
)

// Qubit represents a quantum bit index in a circuit.
type Qubit int

// GateType represents the type of quantum gate.
type GateType string

const (
	GateH     GateType = "H"     // Hadamard
	GateX     GateType = "X"     // Pauli-X (NOT)
	GateY     GateType = "Y"     // Pauli-Y
	GateZ     GateType = "Z"     // Pauli-Z
	GateS     GateType = "S"     // Phase gate
	GateT     GateType = "T"     // T gate
	GateRx    GateType = "Rx"    // Rotation around X
	GateRy    GateType = "Ry"    // Rotation around Y
	GateRz    GateType = "Rz"    // Rotation around Z
	GatePhase GateType = "Phase" // Phase gate with parameter

	GateCX   GateType = "CX"   // Controlled-X (CNOT)
	GateCZ   GateType = "CZ"   // Controlled-Z
	GateCRz  GateType = "CRz"  // Controlled-Rz
	GateSWAP GateType = "SWAP" // SWAP gate
	GateMCZ  GateType = "MCZ"  // Multi-Controlled Z

	GateMeasure GateType = "Measure"
)

// Gate represents a quantum gate with its unitary matrix and target qubits.
type Gate struct {
	Type    GateType
	Targets []Qubit
	Matrix  []complex128 // Flattened matrix (row-major order)
	Params  []float64    // Parameters for parametric gates (Rx, Ry, Rz)
}

// Circuit represents a quantum circuit.
type Circuit struct {
	QubitCount int
	Gates      []Gate
	Metadata   map[string]string
}

// NewCircuit creates a new quantum circuit with the specified number of qubits.
func NewCircuit(qubitCount int) *Circuit {
	if qubitCount < 1 || qubitCount > 25 {
		panic("qubit count must be between 1 and 25")
	}
	return &Circuit{
		QubitCount: qubitCount,
		Gates:      make([]Gate, 0),
		Metadata:   make(map[string]string),
	}
}

// Result represents the result of a quantum circuit simulation.
type Result struct {
	// StateVector is the final quantum state (amplitudes)
	StateVector []complex128
	// Measurements maps qubit indices to measured values (0 or 1)
	Measurements map[Qubit]int
}

// Probabilities returns the probability of measuring each basis state.
// The returned slice has 2^n entries where n is the number of qubits.
func (r *Result) Probabilities() []float64 {
	probs := make([]float64, len(r.StateVector))
	for i, amp := range r.StateVector {
		probs[i] = cmplx.Abs(amp) * cmplx.Abs(amp)
	}
	return probs
}

// PrettyPrintProbabilities prints the quantum state in ket notation with probabilities.
// Only displays states with non-zero probability (>1e-10).
func (r *Result) PrettyPrintProbabilities() {
	probs := r.Probabilities()
	numQubits := int(math.Log2(float64(len(r.StateVector))))

	fmt.Println("Quantum State:")
	fmt.Println(strings.Repeat("=", 50))

	hasNonZero := false
	for i, prob := range probs {
		if prob > 1e-10 { // ignore very low probabilities
			hasNonZero = true

			ket := formatKet(i, numQubits)
			amp := r.StateVector[i]

			fmt.Printf("  |%s⟩  ", ket)
			fmt.Printf("Probability: %6.2f%%  ", prob*100)
			fmt.Printf("Amplitude: %+.4f\n", amp)
		}
	}

	if !hasNonZero {
		fmt.Println("  (No non-zero probabilities)")
	}
	fmt.Println(strings.Repeat("=", 50))
}

// formatKet converts a state index to ket notation (binary string).
// Example: formatKet(5, 3) returns "101" for |101⟩
func formatKet(state, numQubits int) string {
	ket := ""
	for i := numQubits - 1; i >= 0; i-- {
		if (state>>i)&1 == 1 {
			ket += "1"
		} else {
			ket += "0"
		}
	}
	return ket
}

// Amplitude returns the complex amplitude of a specific basis state.
func (r *Result) Amplitude(state int) complex128 {
	if state < 0 || state >= len(r.StateVector) {
		return 0
	}
	return r.StateVector[state]
}
