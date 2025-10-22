package quo

// addGate adds a gate to the circuit.
func (c *Circuit) addGate(gate Gate) {
	for _, q := range gate.Targets {
		if int(q) < 0 || int(q) >= c.QubitCount {
			panic("qubit index out of range")
		}
	}
	c.Gates = append(c.Gates, gate)
}

// H applies a Hadamard gate to the specified qubit.
func (c *Circuit) H(target Qubit) *Circuit {
	c.addGate(Gate{
		Type:    GateH,
		Targets: []Qubit{target},
		Matrix:  matrixH,
	})
	return c
}

// X applies a Pauli-X (NOT) gate to the specified qubit.
func (c *Circuit) X(target Qubit) *Circuit {
	c.addGate(Gate{
		Type:    GateX,
		Targets: []Qubit{target},
		Matrix:  matrixX,
	})
	return c
}

// Y applies a Pauli-Y gate to the specified qubit.
func (c *Circuit) Y(target Qubit) *Circuit {
	c.addGate(Gate{
		Type:    GateY,
		Targets: []Qubit{target},
		Matrix:  matrixY,
	})
	return c
}

// Z applies a Pauli-Z gate to the specified qubit.
func (c *Circuit) Z(target Qubit) *Circuit {
	c.addGate(Gate{
		Type:    GateZ,
		Targets: []Qubit{target},
		Matrix:  matrixZ,
	})
	return c
}

// S applies an S (phase) gate to the specified qubit.
func (c *Circuit) S(target Qubit) *Circuit {
	c.addGate(Gate{
		Type:    GateS,
		Targets: []Qubit{target},
		Matrix:  matrixS,
	})
	return c
}

// T applies a T gate to the specified qubit.
func (c *Circuit) T(target Qubit) *Circuit {
	c.addGate(Gate{
		Type:    GateT,
		Targets: []Qubit{target},
		Matrix:  matrixT,
	})
	return c
}

// Rx applies a rotation around the X axis to the specified qubit.
func (c *Circuit) Rx(target Qubit, theta float64) *Circuit {
	c.addGate(Gate{
		Type:    GateRx,
		Targets: []Qubit{target},
		Matrix:  matrixRx(theta),
		Params:  []float64{theta},
	})
	return c
}

// Ry applies a rotation around the Y axis to the specified qubit.
func (c *Circuit) Ry(target Qubit, theta float64) *Circuit {
	c.addGate(Gate{
		Type:    GateRy,
		Targets: []Qubit{target},
		Matrix:  matrixRy(theta),
		Params:  []float64{theta},
	})
	return c
}

// Rz applies a rotation around the Z axis to the specified qubit.
func (c *Circuit) Rz(target Qubit, theta float64) *Circuit {
	c.addGate(Gate{
		Type:    GateRz,
		Targets: []Qubit{target},
		Matrix:  matrixRz(theta),
		Params:  []float64{theta},
	})
	return c
}

// Phase applies a phase gate to the specified qubit.
// Phase(θ) = [[1, 0], [0, e^(iθ)]]
func (c *Circuit) Phase(target Qubit, theta float64) *Circuit {
	c.addGate(Gate{
		Type:    GatePhase,
		Targets: []Qubit{target},
		Matrix:  matrixPhase(theta),
		Params:  []float64{theta},
	})
	return c
}

// CX applies a Controlled-X (CNOT) gate.
// control is the control qubit, target is the target qubit.
func (c *Circuit) CX(control, target Qubit) *Circuit {
	c.addGate(Gate{
		Type:    GateCX,
		Targets: []Qubit{control, target},
		Matrix:  matrixCX,
	})
	return c
}

// CZ applies a Controlled-Z gate.
// control is the control qubit, target is the target qubit.
func (c *Circuit) CZ(control, target Qubit) *Circuit {
	c.addGate(Gate{
		Type:    GateCZ,
		Targets: []Qubit{control, target},
		Matrix:  matrixCZ,
	})
	return c
}

// CRz applies a Controlled-Rz gate.
// control is the control qubit, target is the target qubit.
func (c *Circuit) CRz(control, target Qubit, theta float64) *Circuit {
	c.addGate(Gate{
		Type:    GateCRz,
		Targets: []Qubit{control, target},
		Matrix:  matrixCRz(theta),
		Params:  []float64{theta},
	})
	return c
}

// SWAP swaps the states of two qubits.
func (c *Circuit) SWAP(qubit1, qubit2 Qubit) *Circuit {
	c.addGate(Gate{
		Type:    GateSWAP,
		Targets: []Qubit{qubit1, qubit2},
		Matrix:  matrixSWAP,
	})
	return c
}

// MCZ applies a Multi-Controlled Z gate.
// All qubits except the last are controls, the last is the target.
// The Z gate is applied to the target only when all controls are |1⟩.
func (c *Circuit) MCZ(qubits ...Qubit) *Circuit {
	if len(qubits) < 2 {
		panic("MCZ requires at least 2 qubits")
	}
	c.addGate(Gate{
		Type:    GateMCZ,
		Targets: qubits,
	})
	return c
}

// Measure adds a measurement gate to the specified qubit.
// Note: In the current implementation, measurements are symbolic.
// Actual collapse happens during simulation.
func (c *Circuit) Measure(target Qubit) *Circuit {
	c.addGate(Gate{
		Type:    GateMeasure,
		Targets: []Qubit{target},
	})
	return c
}

// GateCount returns the total number of gates in the circuit.
func (c *Circuit) GateCount() int {
	return len(c.Gates)
}

// Depth returns the circuit depth (number of time steps).
// This is a simplified calculation that doesn't account for parallel gates.
func (c *Circuit) Depth() int {
	return len(c.Gates)
}
