package quo

import "math"

// Common quantum gate matrices in row-major order
var (
	// Hadamard gate: creates superposition
	// H = 1/√2 * [[1, 1], [1, -1]]
	matrixH = []complex128{
		complex(1/math.Sqrt2, 0), complex(1/math.Sqrt2, 0),
		complex(1/math.Sqrt2, 0), complex(-1/math.Sqrt2, 0),
	}

	// Pauli-X gate (NOT gate)
	// X = [[0, 1], [1, 0]]
	matrixX = []complex128{
		0, 1,
		1, 0,
	}

	// Pauli-Y gate
	// Y = [[0, -i], [i, 0]]
	matrixY = []complex128{
		0, complex(0, -1),
		complex(0, 1), 0,
	}

	// Pauli-Z gate
	// Z = [[1, 0], [0, -1]]
	matrixZ = []complex128{
		1, 0,
		0, -1,
	}

	// S gate (phase gate)
	// S = [[1, 0], [0, i]]
	matrixS = []complex128{
		1, 0,
		0, complex(0, 1),
	}

	// T gate
	// T = [[1, 0], [0, e^(iπ/4)]]
	matrixT = []complex128{
		1, 0,
		0, complex(math.Cos(math.Pi/4), math.Sin(math.Pi/4)),
	}

	// Identity gate
	// I = [[1, 0], [0, 1]]
	matrixI = []complex128{
		1, 0,
		0, 1,
	}

	// Controlled-X (CNOT) gate
	// CX = [[1, 0, 0, 0], [0, 1, 0, 0], [0, 0, 0, 1], [0, 0, 1, 0]]
	matrixCX = []complex128{
		1, 0, 0, 0,
		0, 1, 0, 0,
		0, 0, 0, 1,
		0, 0, 1, 0,
	}

	// Controlled-Z gate
	// CZ = [[1, 0, 0, 0], [0, 1, 0, 0], [0, 0, 1, 0], [0, 0, 0, -1]]
	matrixCZ = []complex128{
		1, 0, 0, 0,
		0, 1, 0, 0,
		0, 0, 1, 0,
		0, 0, 0, -1,
	}

	// SWAP gate
	// SWAP = [[1, 0, 0, 0], [0, 0, 1, 0], [0, 1, 0, 0], [0, 0, 0, 1]]
	matrixSWAP = []complex128{
		1, 0, 0, 0,
		0, 0, 1, 0,
		0, 1, 0, 0,
		0, 0, 0, 1,
	}
)

// matrixRx creates a rotation matrix around the X axis.
// Rx(θ) = [[cos(θ/2), -i*sin(θ/2)], [-i*sin(θ/2), cos(θ/2)]]
func matrixRx(theta float64) []complex128 {
	c := math.Cos(theta / 2)
	s := math.Sin(theta / 2)
	return []complex128{
		complex(c, 0), complex(0, -s),
		complex(0, -s), complex(c, 0),
	}
}

// matrixRy creates a rotation matrix around the Y axis.
// Ry(θ) = [[cos(θ/2), -sin(θ/2)], [sin(θ/2), cos(θ/2)]]
func matrixRy(theta float64) []complex128 {
	c := math.Cos(theta / 2)
	s := math.Sin(theta / 2)
	return []complex128{
		complex(c, 0), complex(-s, 0),
		complex(s, 0), complex(c, 0),
	}
}

// matrixRz creates a rotation matrix around the Z axis.
// Rz(θ) = [[e^(-iθ/2), 0], [0, e^(iθ/2)]]
func matrixRz(theta float64) []complex128 {
	halfTheta := theta / 2
	return []complex128{
		complex(math.Cos(-halfTheta), math.Sin(-halfTheta)), 0,
		0, complex(math.Cos(halfTheta), math.Sin(halfTheta)),
	}
}

// matrixPhase creates a phase gate matrix.
// Phase(θ) = [[1, 0], [0, e^(iθ)]]
func matrixPhase(theta float64) []complex128 {
	return []complex128{
		1, 0,
		0, complex(math.Cos(theta), math.Sin(theta)),
	}
}

// matrixCRz creates a controlled-Rz gate matrix.
// CRz is a 4x4 matrix that applies Rz when control is |1⟩
func matrixCRz(theta float64) []complex128 {
	halfTheta := theta / 2
	e_minus := complex(math.Cos(-halfTheta), math.Sin(-halfTheta))
	e_plus := complex(math.Cos(halfTheta), math.Sin(halfTheta))

	// [[1, 0, 0, 0],
	//  [0, 1, 0, 0],
	//  [0, 0, e^(-iθ/2), 0],
	//  [0, 0, 0, e^(iθ/2)]]
	return []complex128{
		1, 0, 0, 0,
		0, 1, 0, 0,
		0, 0, e_minus, 0,
		0, 0, 0, e_plus,
	}
}

// getGateMatrix returns the matrix for a given gate.
func getGateMatrix(gate Gate) []complex128 {
	switch gate.Type {
	case GateH:
		return matrixH
	case GateX:
		return matrixX
	case GateY:
		return matrixY
	case GateZ:
		return matrixZ
	case GateS:
		return matrixS
	case GateT:
		return matrixT
	case GateRx:
		if len(gate.Params) > 0 {
			return matrixRx(gate.Params[0])
		}
		return matrixI
	case GateRy:
		if len(gate.Params) > 0 {
			return matrixRy(gate.Params[0])
		}
		return matrixI
	case GateRz:
		if len(gate.Params) > 0 {
			return matrixRz(gate.Params[0])
		}
		return matrixI
	case GatePhase:
		if len(gate.Params) > 0 {
			return matrixPhase(gate.Params[0])
		}
		return matrixI
	case GateCX:
		return matrixCX
	case GateCZ:
		return matrixCZ
	case GateCRz:
		if len(gate.Params) > 0 {
			return matrixCRz(gate.Params[0])
		}
		return matrixI
	case GateSWAP:
		return matrixSWAP
	default:
		return matrixI
	}
}
