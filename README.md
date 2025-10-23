# quo - Quantum Computing in Go

A pure Go quantum circuit simulator with OpenQASM export. Simple, fast, and easy to use.

```go
c := quo.NewCircuit(2)
c.H(0).CX(0, 1)

backend := quo.NewSimulatorBackend()
job, _ := backend.Submit(c, "simulator")
result, _ := job.Wait()
result.PrettyPrintProbabilities()
```

## Features

- **Pure Go** - No dependencies, works everywhere
- **Unified Backend API** - Local simulator and IBM Quantum use the same interface
- **Simple API** - Chain gates, submit jobs, get results
- **OpenQASM 3.0** - Export circuits to OpenQASM 3.0 format
- **IBM Quantum Backend** - Execute circuits on real quantum hardware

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

    backend := quo.NewSimulatorBackend()
    job, _ := backend.Submit(c, "simulator")
    result, _ := job.Wait()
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

backend := quo.NewSimulatorBackend()
job, _ := backend.Submit(c, "simulator")
result, _ := job.Wait()

probs := result.Probabilities()
fmt.Printf("|0⟩: %.1f%%\n", probs[0]*100)  // 75.0%
fmt.Printf("|1⟩: %.1f%%\n", probs[1]*100)  // 25.0%
```

### Execute on IBM Quantum Platform

```go
import "qo/ibm"

// Create IBM backend
backend, _ := ibm.NewBackend(ibm.Config{
    APIKey:     "your-ibm-api-key",
    ServiceCRN: "crn:v1:...",
    Region:     "us",
})

// Submit circuit to real quantum hardware
c := quo.NewCircuit(2)
c.H(0).CX(0, 1).Measure(0).Measure(1)

job, _ := backend.Submit(c, "ibm_brisbane")
result, _ := job.Wait()
result.PrettyPrintProbabilities()
```

### Export to OpenQASM 3.0

```go
c := quo.NewCircuit(2)
c.H(0).CX(0, 1).Measure(0).Measure(1)

qasm := c.ToQasm()
fmt.Println(qasm)
```

**Output:**
```qasm
OPENQASM 3.0;
include "stdgates.inc";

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

## API Reference

### Creating Circuits

```go
c := quo.NewCircuit(n)

c.H(0).CX(0, 1).X(2).Measure(0)

gates := c.GateCount()    // Number of gates
depth := c.Depth()        // Circuit depth
```

### Running Simulations

```go
backend := quo.NewSimulatorBackend()
job, _ := backend.Submit(c, "simulator")
result, _ := job.Wait()

probs := result.Probabilities()           // []float64
amp := result.Amplitude(stateIndex)       // complex128
state := result.StateVector               // []complex128

result.PrettyPrintProbabilities()
```

### Exporting Circuits

```go
// Export to OpenQASM 3.0
qasm := c.ToQasm()

os.WriteFile("circuit.qasm", []byte(qasm), 0644)

// Use with IBM Quantum, Qiskit, etc.
```

### Using IBM Quantum Backend

```go
// Create backend with credentials
backend, err := ibm.NewBackend(ibm.Config{
    APIKey:     os.Getenv("IBM_QUANTUM_API_KEY"),
    ServiceCRN: os.Getenv("IBM_QUANTUM_SERVICE_CRN"),
    Region:     "us", // or "eu-de"
})

// List available backends
backends, _ := backend.ListBackends()
for _, be := range backends {
    fmt.Printf("%s: %d qubits, %s\n", be.Name, be.NumQubits, be.Status)
}

// Submit and execute
job, _ := backend.Submit(circuit, "ibm_brisbane")
fmt.Printf("Job ID: %s\n", job.ID())

// Wait for completion
result, _ := job.Wait()
result.PrettyPrintProbabilities()
```

## OpenQASM 3.0 Support

All standard gates are supported. Complex gates like `CRz` are automatically decomposed into native QASM gates.

**Supported export features:**
- OpenQASM 3.0 format with `stdgates.inc`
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

## IBM Quantum Platform Integration

Execute circuits on real quantum hardware through IBM Quantum Platform.

**Setup:**
1. Get your IBM Quantum API credentials from [IBM Quantum](https://quantum.cloud.ibm.com/)
2. Create an API key at [IBM Cloud IAM](https://cloud.ibm.com/iam/apikeys)
3. Find your Service CRN in your IBM Quantum instance details

**Features:**
- Submit circuits to IBM quantum processors or simulators
- Real-time job status tracking with automatic polling
- Support for both US and EU regions
- Automatic IAM token management and refresh
- List available backends with qubit count and status

**Example:**
```go
backend, _ := ibm.NewBackend(ibm.Config{
    APIKey:     "your-api-key",
    ServiceCRN: "crn:v1:bluemix:public:quantum-computing:...",
    Region:     "us",
})

job, _ := backend.Submit(circuit, "ibm_brisbane")
result, _ := job.Wait() // Blocks until completion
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
