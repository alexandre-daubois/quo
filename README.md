# quo - Quantum Computing in Go

A pure Go quantum circuit simulator with OpenQASM export. Simple, fast, and easy to use.

```go
c := quo.NewCircuit(2)
c.H(0).CX(0, 1)

sim := quo.NewSimulator(c)
result := sim.Run()
result.PrettyPrintProbabilities()
```

## Features

- **Pure Go** - No dependencies, works everywhere
- **Simple API** - Chain gates, run simulations, get results
- **OpenQASM Export** - Export circuits to OpenQASM 2.0 format
- **Fast** - Up to 25 qubits with optimized state vector simulation

## Installation

```bash
go get github.com/alexandre-daubois/quo
```

## Quick Examples

### Bell State (Quantum Entanglement)

```go
package main

import "quo"

func main() {
    c := quo.NewCircuit(2)
    c.H(0).CX(0, 1)

    sim := quo.NewSimulator(c)
    result := sim.Run()
    result.PrettyPrintProbabilities()
}
```

**Output:**
```
Quantum State:
==================================================
  |00⟩  Probability:  50.00%  Amplitude: +0.7071+0.0000i
  |11⟩  Probability:  50.00%  Amplitude: +0.7071+0.0000i
==================================================
```

### Superposition with Rotation

```go
c := quo.NewCircuit(1)
c.H(0).Ry(0, -math.Pi/6)

sim := quo.NewSimulator(c)
result := sim.Run()

probs := result.Probabilities()
fmt.Printf("|0⟩: %.1f%%\n", probs[0]*100)  // 75.0%
fmt.Printf("|1⟩: %.1f%%\n", probs[1]*100)  // 25.0%
```

### Export to OpenQASM

```go
c := quo.NewCircuit(2)
c.H(0).CX(0, 1).Measure(0).Measure(1)

qasm := c.ToQasm()
fmt.Println(qasm)
```

**Output:**
```qasm
OPENQASM 2.0;
include "qelib1.inc";

qreg q[2];
creg c[2];

h q[0];
cx q[0],q[1];
measure q[0] -> c[0];
measure q[1] -> c[1];
```

Use the exported QASM with IBM Quantum, Qiskit, or other quantum platforms!

## Available Gates

### Single-Qubit Gates

```go
c.H(0)              // Hadamard - superposition
c.X(0)              // Pauli-X - bit flip (NOT)
c.Y(0)              // Pauli-Y
c.Z(0)              // Pauli-Z - phase flip
c.S(0)              // S gate (phase)
c.T(0)              // T gate (π/8)
c.Rx(0, θ)          // Rotation around X
c.Ry(0, θ)          // Rotation around Y
c.Rz(0, θ)          // Rotation around Z
c.Phase(0, θ)       // Phase gate
```

### Two-Qubit Gates

```go
c.CX(0, 1)          // Controlled-X (CNOT)
c.CZ(0, 1)          // Controlled-Z
c.CRz(0, 1, θ)      // Controlled-Rz
c.SWAP(0, 1)        // Swap qubits
c.MCZ(0, 1, 2)      // Multi-controlled Z
```

### Measurement

```go
c.Measure(0)        // Measure qubit (for QASM export)
```

## More Examples

### GHZ State (3-Qubit Entanglement)

```go
c := quo.NewCircuit(3)
c.H(0).CX(0, 1).CX(0, 2)

sim := quo.NewSimulator(c)
result := sim.Run()

// Result: 50% |000⟩, 50% |111⟩
probs := result.Probabilities()
fmt.Printf("|000⟩: %.0f%%\n", probs[0]*100)  // 50%
fmt.Printf("|111⟩: %.0f%%\n", probs[7]*100)  // 50%
```

### Quantum Phase Kickback

```go
c := quo.NewCircuit(2)
c.X(1)              // Target in |1⟩
c.H(0).H(1)         // Hadamard on both
c.CZ(0, 1)          // Controlled-Z
c.H(0).H(1)         // Hadamard again

sim := quo.NewSimulator(c)
result := sim.Run()
result.PrettyPrintProbabilities()
```

### Custom Rotations

```go
c := quo.NewCircuit(1)
c.Rx(0, math.Pi/4)
c.Ry(0, math.Pi/2)
c.Rz(0, math.Pi)

sim := quo.NewSimulator(c)
result := sim.Run()

// Get specific amplitude
amp := result.Amplitude(1)
fmt.Printf("Amplitude: %+.4f\n", amp)
```

## API Reference

### Creating Circuits

```go
// Create circuit with n qubits (1-25)
c := quo.NewCircuit(n)

// Chain operations (fluent API)
c.H(0).CX(0, 1).X(2).Measure(0)

// Circuit info
gates := c.GateCount()    // Number of gates
depth := c.Depth()        // Circuit depth
```

### Running Simulations

```go
sim := quo.NewSimulator(c)
result := sim.Run()

probs := result.Probabilities()           // []float64
amp := result.Amplitude(stateIndex)       // complex128
state := result.StateVector               // []complex128

result.PrettyPrintProbabilities()
```

### Exporting Circuits

```go
// Export to OpenQASM 2.0
qasm := c.ToQasm()

os.WriteFile("circuit.qasm", []byte(qasm), 0644)

// Use with IBM Quantum, Qiskit, etc.
```

## Performance

State vector simulation complexity:
- **Memory**: 2^n complex numbers (16 bytes each)
- **Time**: O(2^n) per gate

| Qubits | Memory    | Speed        |
|--------|-----------|--------------|
| 10     | ~16 KB    | < 1ms        |
| 15     | ~512 KB   | < 10ms       |
| 20     | ~16 MB    | < 100ms      |
| 25     | ~512 MB   | ~seconds     |

Run benchmarks:
```bash
go test -bench=. -benchmem
```

## OpenQASM Support

All standard gates are supported. Complex gates like `CRz` are automatically decomposed into native QASM gates.

**Supported export features:**
- All single and two-qubit gates
- Parametric gates (Rx, Ry, Rz, Phase)
- Measurements with classical registers
- Automatic gate decomposition (CRz → rz + cx + rz + cx)

**Example decomposition:**
```go
c.CRz(0, 1, math.Pi)  // In Go
```
Exports as:
```qasm
rz(1.570796) q[1];
cx q[0],q[1];
rz(-1.570796) q[1];
cx q[0],q[1];
```

## Limitations

- Maximum 25 qubits (memory constraint)
- No noise models (ideal simulation only)
- Sequential execution (no GPU support)
- Not thread-safe

## License

MIT License

## References

- [OpenQASM Specification](https://github.com/Qiskit/openqasm)
- [IBM Quantum Documentation](https://quantum-computing.ibm.com/)
