package ibm

import (
	"fmt"
	"math"
	"strings"

	"qo"
)

// transpileCircuitLocal transpiles a circuit to IBM native gates locally.
// Native gates for IBM: cx, id, rz, x, sx, measure
func transpileCircuitLocal(circuit *quo.Circuit) string {
	var builder strings.Builder

	builder.WriteString("OPENQASM 3;\n")
	builder.WriteString("include \"stdgates.inc\";\n\n")
	builder.WriteString(fmt.Sprintf("qreg q[%d];\n", circuit.QubitCount))

	measureCount := 0
	for _, gate := range circuit.Gates {
		if gate.Type == quo.GateMeasure {
			measureCount++
		}
	}
	if measureCount > 0 {
		builder.WriteString(fmt.Sprintf("creg c[%d];\n", measureCount))
	}
	builder.WriteString("\n")

	measureIdx := 0
	for _, gate := range circuit.Gates {
		decomposed := decomposeGate(gate)
		for _, nativeGate := range decomposed {
			instruction := gateToQASM(nativeGate, &measureIdx)
			builder.WriteString(instruction)
			builder.WriteString("\n")
		}
	}

	return builder.String()
}

// decomposeGate decomposes a gate into IBM native gates.
func decomposeGate(gate quo.Gate) []quo.Gate {
	switch gate.Type {
	case quo.GateX:
		return []quo.Gate{gate}
	case quo.GateCX:
		return []quo.Gate{gate}
	case quo.GateMeasure:
		return []quo.Gate{gate}

	// H gate: H = Rz(π/2) + Sx + Rz(π/2)
	case quo.GateH:
		q := gate.Targets[0]
		return []quo.Gate{
			{Type: "rz", Targets: []quo.Qubit{q}, Params: []float64{math.Pi / 2}},
			{Type: "sx", Targets: []quo.Qubit{q}},
			{Type: "rz", Targets: []quo.Qubit{q}, Params: []float64{math.Pi / 2}},
		}

	// Y gate: Y = Rz(π) + X
	case quo.GateY:
		q := gate.Targets[0]
		return []quo.Gate{
			{Type: "rz", Targets: []quo.Qubit{q}, Params: []float64{math.Pi}},
			{Type: quo.GateX, Targets: []quo.Qubit{q}},
		}

	// Z gate: Z = Rz(π)
	case quo.GateZ:
		q := gate.Targets[0]
		return []quo.Gate{
			{Type: "rz", Targets: []quo.Qubit{q}, Params: []float64{math.Pi}},
		}

	// S gate: S = Rz(π/2)
	case quo.GateS:
		q := gate.Targets[0]
		return []quo.Gate{
			{Type: "rz", Targets: []quo.Qubit{q}, Params: []float64{math.Pi / 2}},
		}

	// T gate: T = Rz(π/4)
	case quo.GateT:
		q := gate.Targets[0]
		return []quo.Gate{
			{Type: "rz", Targets: []quo.Qubit{q}, Params: []float64{math.Pi / 4}},
		}

	// Rz gate: already native
	case quo.GateRz:
		return []quo.Gate{gate}

	// Phase gate: Phase(θ) = Rz(θ)
	case quo.GatePhase:
		q := gate.Targets[0]
		return []quo.Gate{
			{Type: "rz", Targets: []quo.Qubit{q}, Params: gate.Params},
		}

	// Rx gate: Rx(θ) = Rz(-π/2) + Sx + Rz(θ) + Sx + Rz(π/2)
	case quo.GateRx:
		q := gate.Targets[0]
		theta := gate.Params[0]
		return []quo.Gate{
			{Type: "rz", Targets: []quo.Qubit{q}, Params: []float64{-math.Pi / 2}},
			{Type: "sx", Targets: []quo.Qubit{q}},
			{Type: "rz", Targets: []quo.Qubit{q}, Params: []float64{theta}},
			{Type: "sx", Targets: []quo.Qubit{q}},
			{Type: "rz", Targets: []quo.Qubit{q}, Params: []float64{math.Pi / 2}},
		}

	// Ry gate: Ry(θ) = Sx + Rz(θ) + Sx†
	// Sx† = Rz(-π/2) + Sx + Rz(π/2), mais simplifié: juste Sx + Rz(-θ) fait l'inverse
	case quo.GateRy:
		q := gate.Targets[0]
		theta := gate.Params[0]
		return []quo.Gate{
			{Type: "sx", Targets: []quo.Qubit{q}},
			{Type: "rz", Targets: []quo.Qubit{q}, Params: []float64{theta}},
			{Type: "sx", Targets: []quo.Qubit{q}},
			{Type: "rz", Targets: []quo.Qubit{q}, Params: []float64{math.Pi}}, // correction de phase
		}

	// CZ gate: CZ = H(target) + CX + H(target)
	case quo.GateCZ:
		control := gate.Targets[0]
		target := gate.Targets[1]
		hDecomp := decomposeGate(quo.Gate{Type: quo.GateH, Targets: []quo.Qubit{target}})
		result := make([]quo.Gate, 0)
		result = append(result, hDecomp...)
		result = append(result, quo.Gate{Type: quo.GateCX, Targets: []quo.Qubit{control, target}})
		result = append(result, hDecomp...)
		return result

	// SWAP gate: SWAP = CX(a,b) + CX(b,a) + CX(a,b)
	case quo.GateSWAP:
		a := gate.Targets[0]
		b := gate.Targets[1]
		return []quo.Gate{
			{Type: quo.GateCX, Targets: []quo.Qubit{a, b}},
			{Type: quo.GateCX, Targets: []quo.Qubit{b, a}},
			{Type: quo.GateCX, Targets: []quo.Qubit{a, b}},
		}

	// CRz gate: already decomposed in our QASM export
	// CRz = Rz(θ/2) + CX + Rz(-θ/2) + CX
	case quo.GateCRz:
		control := gate.Targets[0]
		target := gate.Targets[1]
		theta := gate.Params[0]
		return []quo.Gate{
			{Type: "rz", Targets: []quo.Qubit{target}, Params: []float64{theta / 2}},
			{Type: quo.GateCX, Targets: []quo.Qubit{control, target}},
			{Type: "rz", Targets: []quo.Qubit{target}, Params: []float64{-theta / 2}},
			{Type: quo.GateCX, Targets: []quo.Qubit{control, target}},
		}

	// MCZ: for 2 qubits, same as CZ
	case quo.GateMCZ:
		if len(gate.Targets) == 2 {
			return decomposeGate(quo.Gate{Type: quo.GateCZ, Targets: gate.Targets})
		}
		// For more qubits, would need more complex decomposition
		// For now, just handle 2-qubit case
		panic("MCZ with more than 2 qubits not yet supported in transpiler")

	default:
		panic(fmt.Sprintf("unknown gate type in transpiler: %s", gate.Type))
	}
}

// gateToQASM converts a native gate to QASM instruction.
func gateToQASM(gate quo.Gate, mIdx *int) string {
	switch gate.Type {
	case quo.GateMeasure:
		r := fmt.Sprintf("c[%d] = measure q[%d];", *mIdx, gate.Targets[0])
		*mIdx++
		return r
	case "sx":
		return fmt.Sprintf("sx q[%d];", gate.Targets[0])
	case "rz":
		angle := formatAngle(gate.Params[0])
		return fmt.Sprintf("rz(%s) q[%d];", angle, gate.Targets[0])
	case quo.GateX:
		return fmt.Sprintf("x q[%d];", gate.Targets[0])
	case quo.GateCX:
		return fmt.Sprintf("cx q[%d],q[%d];", gate.Targets[0], gate.Targets[1])
	case "id":
		return fmt.Sprintf("id q[%d];", gate.Targets[0])
	default:
		panic(fmt.Sprintf("unexpected gate type in QASM generation: %s", gate.Type))
	}
}

// formatAngle formats an angle for QASM, using pi constant when appropriate.
func formatAngle(angle float64) string {
	const epsilon = 1e-10

	ratio := angle / math.Pi
	if math.Abs(ratio-math.Round(ratio)) < epsilon {
		n := int(math.Round(ratio))
		switch n {
		case 0:
			return "0"
		case 1:
			return "pi"
		case -1:
			return "-pi"
		case 2:
			return "2*pi"
		case -2:
			return "-2*pi"
		default:
			return fmt.Sprintf("%d*pi", n)
		}
	}

	ratio = angle / (math.Pi / 2)
	if math.Abs(ratio-math.Round(ratio)) < epsilon {
		n := int(math.Round(ratio))
		if n == 1 {
			return "pi/2"
		} else if n == -1 {
			return "-pi/2"
		} else if n%2 == 0 {
			return fmt.Sprintf("%d*pi", n/2)
		} else {
			return fmt.Sprintf("%d*pi/2", n)
		}
	}

	ratio = angle / (math.Pi / 4)
	if math.Abs(ratio-math.Round(ratio)) < epsilon {
		n := int(math.Round(ratio))
		if n == 1 {
			return "pi/4"
		} else if n == -1 {
			return "-pi/4"
		} else if n%4 == 0 {
			return fmt.Sprintf("%d*pi", n/4)
		} else {
			return fmt.Sprintf("%d*pi/4", n)
		}
	}

	return fmt.Sprintf("%f", angle)
}
