package qo

import (
	"fmt"
	"strings"
)

// ToQasm converts the circuit to OpenQASM 2.0 format.
func (c *Circuit) ToQasm() string {
	var sb strings.Builder

	sb.WriteString("OPENQASM 2.0;\n")
	sb.WriteString("include \"qelib1.inc\";\n\n")

	sb.WriteString(fmt.Sprintf("qreg q[%d];\n", c.QubitCount))

	mc := c.countMeasurements()
	if mc > 0 {
		sb.WriteString(fmt.Sprintf("creg c[%d];\n", mc))
	}

	sb.WriteString("\n")

	midx := 0
	for _, gate := range c.Gates {
		qasmInstr, err := c.gateToQASM(gate, &midx)
		if err != nil {
			panic(err)
		}

		sb.WriteString(qasmInstr)
		sb.WriteString("\n")
	}

	return sb.String()
}

// countMeasurements returns the number of measurement gates in the circuit
func (c *Circuit) countMeasurements() int {
	count := 0
	for _, gate := range c.Gates {
		if gate.Type == GateMeasure {
			count++
		}
	}

	return count
}

func (c *Circuit) gateToQASM(gate Gate, mIdx *int) (string, error) {
	switch gate.Type {
	case GateMeasure:
		r := fmt.Sprintf("measure q[%d] -> c[%d];", gate.Targets[0], *mIdx)
		*mIdx++
		return r, nil
	case GateH:
		return fmt.Sprintf("h q[%d];", gate.Targets[0]), nil
	case GateX:
		return fmt.Sprintf("x q[%d];", gate.Targets[0]), nil
	case GateY:
		return fmt.Sprintf("y q[%d];", gate.Targets[0]), nil
	case GateZ:
		return fmt.Sprintf("z q[%d];", gate.Targets[0]), nil
	case GateS:
		return fmt.Sprintf("s q[%d];", gate.Targets[0]), nil
	case GateT:
		return fmt.Sprintf("t q[%d];", gate.Targets[0]), nil
	case GateRx:
		return fmt.Sprintf("rx(%f) q[%d];", gate.Params[0], gate.Targets[0]), nil
	case GateRy:
		return fmt.Sprintf("ry(%f) q[%d];", gate.Params[0], gate.Targets[0]), nil
	case GateRz:
		return fmt.Sprintf("rz(%f) q[%d];", gate.Params[0], gate.Targets[0]), nil
	case GatePhase:
		return fmt.Sprintf("u1(%f) q[%d];", gate.Params[0], gate.Targets[0]), nil
	case GateCX:
		return fmt.Sprintf("cx q[%d],q[%d];", gate.Targets[0], gate.Targets[1]), nil
	case GateCZ:
		return fmt.Sprintf("cz q[%d],q[%d];", gate.Targets[0], gate.Targets[1]), nil
	case GateSWAP:
		return fmt.Sprintf("swap q[%d],q[%d];", gate.Targets[0], gate.Targets[1]), nil
	case GateCRz:
		return fmt.Sprintf("rz(%f) q[%d];\ncx q[%d],q[%d];\nrz(%f) q[%d];\ncx q[%d],q[%d];", gate.Params[0]/2, gate.Targets[1], gate.Targets[0], gate.Targets[1], -gate.Params[0]/2, gate.Targets[1], gate.Targets[0], gate.Targets[1]), nil
	case GateMCZ:
		if len(gate.Targets) == 2 {
			return fmt.Sprintf("cz q[%d],q[%d];", gate.Targets[0], gate.Targets[1]), nil
		}

		return "", fmt.Errorf("MCZ with more than 2 qubits is not supported in QASM export")
	}

	return "", fmt.Errorf("unknown gate type: %s", gate.Type)
}
