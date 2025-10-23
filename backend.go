package quo

import "time"

// Backend represents a quantum computing backend that can execute circuits.
// Implementations include simulators (local) and remote quantum processors (IBM, AWS, etc.).
type Backend interface {
	// Submit submits a circuit for execution on the specified backend device.
	// The backendName parameter specifies the target device (e.g., "ibm_brisbane", "simulator", etc.).
	// Returns a Job handle to track execution status and retrieve results.
	Submit(circuit *Circuit, backendName string) (Job, error)

	// ListBackends returns information about all available backend devices.
	ListBackends() ([]BackendInfo, error)
}

// Job represents a submitted quantum job on a backend.
type Job interface {
	// ID returns the unique identifier for this job.
	ID() string

	// Status returns the current status of the job (e.g., "queued", "running", "completed", "failed").
	Status() (JobStatus, error)

	// Wait blocks until the job completes and returns the result.
	// Returns an error if the job fails or times out.
	Wait() (*Result, error)

	// WaitWithTimeout blocks until the job completes or the timeout expires.
	WaitWithTimeout(timeout time.Duration) (*Result, error)

	// Cancel attempts to cancel the job if it's still queued or running.
	Cancel() error
}

// JobStatus represents the execution status of a quantum job.
type JobStatus string

const (
	JobStatusQueued    JobStatus = "queued"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
	JobStatusCancelled JobStatus = "cancelled"
)

// BackendInfo contains information about a quantum backend device.
type BackendInfo struct {
	// Name is the unique identifier for the backend (e.g., "ibm_brisbane").
	Name string

	// Type indicates whether this is a simulator or real quantum hardware.
	Type BackendType

	// Status indicates if the backend is currently available.
	Status BackendStatus

	// NumQubits is the number of qubits available on this backend.
	NumQubits int

	// Version is the backend version or calibration date.
	Version string

	// Provider is the service provider (e.g., "IBM Quantum", "AWS Braket").
	Provider string
}

// BackendType indicates whether a backend is a simulator or real hardware.
type BackendType string

const (
	BackendTypeSimulator BackendType = "simulator"
	BackendTypeReal      BackendType = "real"
)

// BackendStatus indicates the availability of a backend.
type BackendStatus string

const (
	BackendStatusOnline  BackendStatus = "online"
	BackendStatusOffline BackendStatus = "offline"
	BackendStatusBusy    BackendStatus = "busy"
)
