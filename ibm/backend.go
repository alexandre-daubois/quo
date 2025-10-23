package ibm

import (
	"fmt"

	"qo"
)

// Backend implements the quo.Backend interface for IBM Quantum Platform.
type Backend struct {
	client *client
}

// NewBackend creates a new IBM Quantum backend with the given configuration.
//
// Example usage:
//
//	backend := ibm.NewBackend(ibm.Config{
//	    APIKey:     "your-api-key",
//	    ServiceCRN: "crn:v1:bluemix:public:quantum-computing:...",
//	    Region:     "us",
//	})
func NewBackend(config Config) (*Backend, error) {
	client, err := newClient(&config)
	if err != nil {
		return nil, fmt.Errorf("failed to create IBM client: %w", err)
	}

	return &Backend{
		client: client,
	}, nil
}

// Submit submits a circuit for execution on the specified IBM Quantum backend.
// The backendName parameter specifies the target device (e.g., "ibm_brisbane", "ibm_kyoto").
//
// The circuit is converted to OpenQASM 3.0 format and submitted using the Sampler primitive,
// which is optimized for sampling measurement outcomes from quantum circuits.
//
// Example:
//
//	circuit := quo.NewCircuit(2)
//	circuit.H(0).CX(0, 1).Measure(0).Measure(1)
//	job, err := backend.Submit(circuit, "ibm_brisbane")
func (b *Backend) Submit(circuit *quo.Circuit, backendName string) (quo.Job, error) {
	// Validate circuit has measurements
	if !hasMinimalMeasurements(circuit) {
		return nil, fmt.Errorf("circuit must have at least one measurement gate for IBM Quantum execution")
	}

	// Transpile circuit locally to IBM native gates
	// This works for free-tier accounts that don't have access to IBM's transpiler service
	transpiledQasm := transpileCircuitLocal(circuit)

	// Debug: print transpiled circuit
	fmt.Println("\n=== Transpiled Circuit (IBM native gates) ===")
	fmt.Println(transpiledQasm)
	fmt.Println("=== End of Transpiled Circuit ===\n")

	// Alternative: Use IBM's cloud transpiler service (requires premium access)
	// transpiledQasm, err := b.client.transpileCircuit(qasmCode, backendName)
	// if err != nil {
	//     return nil, fmt.Errorf("failed to transpile circuit: %w", err)
	// }

	// Submit job using Sampler primitive with transpiled circuit
	// "sampler" is the IBM Quantum primitive for sampling measurement outcomes
	jobResp, err := b.client.submitJob("sampler", backendName, transpiledQasm)
	if err != nil {
		return nil, fmt.Errorf("failed to submit job: %w", err)
	}

	// Create and return Job handle
	job := &Job{
		id:        jobResp.ID,
		client:    b.client,
		numQubits: circuit.QubitCount,
	}

	return job, nil
}

// ListBackends returns information about all available IBM Quantum backends.
//
// This includes both simulators and real quantum hardware devices.
// You can use this information to choose an appropriate backend for your circuit.
//
// Example:
//
//	backends, err := backend.ListBackends()
//	for _, info := range backends {
//	    fmt.Printf("%s: %d qubits, status=%s\n", info.Name, info.NumQubits, info.Status)
//	}
func (b *Backend) ListBackends() ([]quo.BackendInfo, error) {
	backendList, err := b.client.listBackends()
	if err != nil {
		return nil, fmt.Errorf("failed to list backends: %w", err)
	}

	// Convert to quo.BackendInfo format
	result := make([]quo.BackendInfo, 0, len(backendList))
	for _, be := range backendList {
		info := quo.BackendInfo{
			Name:      be.Name,
			Type:      mapBackendType(be.Simulator),
			Status:    mapBackendStatus(be.Status),
			NumQubits: be.NumQubits,
			Version:   be.Version,
			Provider:  "IBM Quantum",
		}
		result = append(result, info)
	}

	return result, nil
}

// hasMinimalMeasurements checks if the circuit has at least one measurement.
func hasMinimalMeasurements(circuit *quo.Circuit) bool {
	for _, gate := range circuit.Gates {
		if gate.Type == quo.GateMeasure {
			return true
		}
	}
	return false
}

// mapBackendType converts IBM simulator flag to quo.BackendType.
func mapBackendType(isSimulator bool) quo.BackendType {
	if isSimulator {
		return quo.BackendTypeSimulator
	}
	return quo.BackendTypeReal
}

// mapBackendStatus converts IBM status string to quo.BackendStatus.
func mapBackendStatus(status string) quo.BackendStatus {
	switch status {
	case "online", "active":
		return quo.BackendStatusOnline
	case "offline", "retired":
		return quo.BackendStatusOffline
	case "busy", "pending":
		return quo.BackendStatusBusy
	default:
		return quo.BackendStatusOffline
	}
}
