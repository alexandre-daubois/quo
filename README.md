# qo - Quantum Computing Simulator in Go

**qo** is a pure Go quantum circuit simulator that allows you to define, manipulate, and simulate quantum circuits with up to 25 qubits.

## Features

- **Pure Go**: No external dependencies, works anywhere Go works
- **Up to 25 qubits**: State vector simulation with efficient memory usage
- **Fluent API**: Chain gate operations for readable circuit construction
- **Standard gates**: All common single and two-qubit gates
- **Fast simulation**: Optimized state vector operations
- **Well tested**: Comprehensive test coverage with quantum correctness verification

## Installation

```bash
go get github.com/yourusername/qo
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/yourusername/qo"
)

func main() {
    // Create a 2-qubit circuit
    c := qo.NewCircuit(2)

    // Build a Bell state (maximally entangled state)
    c.H(0)      // Hadamard on qubit 0
    c.CX(0, 1)  // CNOT with control=0, target=1

    // Simulate the circuit
    sim := qo.NewSimulator(c)
    result := sim.Run()

    // Get probabilities
    probs := result.Probabilities()
    fmt.Printf("Probability of |00⟩: %.2f\n", probs[0])
    fmt.Printf("Probability of |11⟩: %.2f\n", probs[3])
}
```

Output:
```
Probability of |00⟩: 0.50
Probability of |11⟩: 0.50
```

## Supported Quantum Gates

### Single-Qubit Gates

| Gate    | Description              | Usage                |
|---------|--------------------------|----------------------|
| `H`     | Hadamard (superposition) | `c.H(0)`             |
| `X`     | Pauli-X (NOT)            | `c.X(0)`             |
| `Y`     | Pauli-Y                  | `c.Y(0)`             |
| `Z`     | Pauli-Z                  | `c.Z(0)`             |
| `S`     | Phase gate               | `c.S(0)`             |
| `T`     | T gate                   | `c.T(0)`             |
| `Rx(θ)` | Rotation around X-axis   | `c.Rx(0, math.Pi/4)` |
| `Ry(θ)` | Rotation around Y-axis   | `c.Ry(0, math.Pi/2)` |
| `Rz(θ)` | Rotation around Z-axis   | `c.Rz(0, math.Pi)`   |

### Two-Qubit Gates

| Gate   | Description         | Usage          |
|--------|---------------------|----------------|
| `CX`   | Controlled-X (CNOT) | `c.CX(0, 1)`   |
| `CZ`   | Controlled-Z        | `c.CZ(0, 1)`   |
| `SWAP` | Swap two qubits     | `c.SWAP(0, 1)` |

## Examples

### Creating Superposition

```go
c := qo.NewCircuit(1)
c.H(0)  // Apply Hadamard

sim := qo.NewSimulator(c)
result := sim.Run()

// Equal superposition: 50% |0⟩, 50% |1⟩
probs := result.Probabilities()
// probs[0] ≈ 0.5
// probs[1] ≈ 0.5
```

### GHZ State (3-qubit entanglement)

```go
c := qo.NewCircuit(3)
c.H(0)
c.CX(0, 1)
c.CX(0, 2)

sim := qo.NewSimulator(c)
result := sim.Run()

// Result: 50% |000⟩ and 50% |111⟩
```

### Parametric Gates

```go
c := qo.NewCircuit(1)
c.Rx(0, math.Pi/4)  // Rotate π/4 radians around X-axis
c.Ry(0, math.Pi/2)  // Rotate π/2 radians around Y-axis

sim := qo.NewSimulator(c)
result := sim.Run()
```

### Accessing State Information

```go
c := qo.NewCircuit(2)
c.H(0).CX(0, 1)

sim := qo.NewSimulator(c)
result := sim.Run()

// Pretty print the quantum state with ket notation
result.PrettyPrintProbabilities()
// Output:
// Quantum State:
// ==================================================
//   |00⟩  Probability:  50.00%  Amplitude: (+0.7071+0.0000i)
//   |11⟩  Probability:  50.00%  Amplitude: (+0.7071+0.0000i)
// ==================================================

// Get all probabilities
probs := result.Probabilities()

// Get specific amplitude
amp := result.Amplitude(0)  // Amplitude for |00⟩

// Get full state vector
stateVector := result.StateVector
```

## API Reference

### Circuit Construction

```go
// Create a new circuit with n qubits (1 ≤ n ≤ 25)
c := qo.NewCircuit(n)

// Chain gate operations (fluent API)
c.H(0).CX(0, 1).X(2).Z(1)

// Get circuit information
gateCount := c.GateCount()
depth := c.Depth()
```

### Simulation

```go
// Create simulator
sim := qo.NewSimulator(c)

// Run simulation
result := sim.Run()

// Access results
probs := result.Probabilities()     // All basis state probabilities
amp := result.Amplitude(i)          // Amplitude of state i
stateVec := result.StateVector      // Full state vector
```

## Performance

The simulator uses state vector simulation with the following complexity:
- **Memory**: O(2^n) where n is the number of qubits
- **Time per gate**: O(2^n) for single-qubit gates, O(2^n) for two-qubit gates

Approximate performance on modern hardware:
- **1-10 qubits**: Instant (< 1ms)
- **11-15 qubits**: Very fast (< 10ms)
- **16-20 qubits**: Fast (< 100ms)
- **21-25 qubits**: Slower (seconds), ~512 MB RAM for 25 qubits

## Testing

Run the test suite:

```bash
go test -v
```

Run benchmarks:

```bash
go test -bench=.
```

## Limitations

- Maximum 25 qubits due to memory constraints (2^25 complex128 values ≈ 512 MB)
- No noise models (ideal quantum simulation)
- Sequential execution (no parallel/GPU acceleration in this version)
- Circuits and simulators are not thread-safe

## Roadmap

Future versions may include:
- **v1.1**: QASM export for IBM Quantum compatibility
- **v1.2**: IBM Quantum Platform integration
- **v2.0**: Parallel gate execution and SIMD optimizations
- **v3.0**: Optional GPU acceleration

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

## License

MIT License - see LICENSE file for details

## References

- Nielsen & Chuang, "Quantum Computation and Quantum Information"
- [IBM Quantum Documentation](https://quantum-computing.ibm.com/)
- [OpenQASM Specification](https://github.com/Qiskit/openqasm)

## Acknowledgments

Built with inspiration from Qiskit, Cirq, and other quantum computing frameworks.
