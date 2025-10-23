package ibm

import (
	"testing"

	"qo"

	"github.com/stretchr/testify/assert"
)

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name      string
		config    Config
		expectErr bool
	}{
		{
			name: "valid config",
			config: Config{
				APIKey:     "test-api-key",
				ServiceCRN: "crn:v1:bluemix:public:quantum-computing:us-east:a/abc123::instance-id",
				Region:     "us",
			},
			expectErr: false,
		},
		{
			name: "missing API key",
			config: Config{
				ServiceCRN: "crn:v1:bluemix:public:quantum-computing:us-east:a/abc123::instance-id",
				Region:     "us",
			},
			expectErr: true,
		},
		{
			name: "missing ServiceCRN",
			config: Config{
				APIKey: "test-api-key",
				Region: "us",
			},
			expectErr: true,
		},
		{
			name: "invalid region",
			config: Config{
				APIKey:     "test-api-key",
				ServiceCRN: "crn:v1:bluemix:public:quantum-computing:us-east:a/abc123::instance-id",
				Region:     "invalid",
			},
			expectErr: true,
		},
		{
			name: "default region",
			config: Config{
				APIKey:     "test-api-key",
				ServiceCRN: "crn:v1:bluemix:public:quantum-computing:us-east:a/abc123::instance-id",
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.expectErr {
				assert.Error(t, err, "Expected validation error for %s", tt.name)
			} else {
				assert.NoError(t, err, "Expected no validation error for %s", tt.name)
			}
		})
	}
}

func TestBaseURL(t *testing.T) {
	tests := []struct {
		region      string
		expectedURL string
	}{
		{
			region:      "us",
			expectedURL: "https://quantum.cloud.ibm.com/api/v1",
		},
		{
			region:      "eu-de",
			expectedURL: "https://eu-de.quantum.cloud.ibm.com/api/v1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.region, func(t *testing.T) {
			config := Config{Region: tt.region}
			assert.Equal(t, tt.expectedURL, config.BaseURL())
		})
	}
}

func TestParseBitString(t *testing.T) {
	tests := []struct {
		name      string
		bitString string
		numQubits int
		expected  int
		expectErr bool
	}{
		{
			name:      "binary 00",
			bitString: "00",
			numQubits: 2,
			expected:  0,
			expectErr: false,
		},
		{
			name:      "binary 11",
			bitString: "11",
			numQubits: 2,
			expected:  3,
			expectErr: false,
		},
		{
			name:      "binary 101",
			bitString: "101",
			numQubits: 3,
			expected:  5,
			expectErr: false,
		},
		{
			name:      "hex 0x0",
			bitString: "0x0",
			numQubits: 2,
			expected:  0,
			expectErr: false,
		},
		{
			name:      "hex 0x3",
			bitString: "0x3",
			numQubits: 2,
			expected:  3,
			expectErr: false,
		},
		{
			name:      "hex 0xFF",
			bitString: "0xFF",
			numQubits: 8,
			expected:  255,
			expectErr: false,
		},
		{
			name:      "invalid characters",
			bitString: "012",
			numQubits: 3,
			expected:  0,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseBitString(tt.bitString, tt.numQubits)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestMapJobStatus(t *testing.T) {
	tests := []struct {
		ibmStatus string
		expected  quo.JobStatus
	}{
		{"Queued", quo.JobStatusQueued},
		{"queued", quo.JobStatusQueued},
		{"Running", quo.JobStatusRunning},
		{"running", quo.JobStatusRunning},
		{"Completed", quo.JobStatusCompleted},
		{"completed", quo.JobStatusCompleted},
		{"Failed", quo.JobStatusFailed},
		{"failed", quo.JobStatusFailed},
		{"Cancelled", quo.JobStatusCancelled},
		{"cancelled", quo.JobStatusCancelled},
		{"Canceled", quo.JobStatusCancelled},
		{"canceled", quo.JobStatusCancelled},
		{"unknown", quo.JobStatusQueued}, // Default to queued
	}

	for _, tt := range tests {
		t.Run(tt.ibmStatus, func(t *testing.T) {
			result := mapJobStatus(tt.ibmStatus)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestHasMinimalMeasurements(t *testing.T) {
	t.Run("circuit with measurements", func(t *testing.T) {
		circuit := quo.NewCircuit(2)
		circuit.H(0).CX(0, 1).Measure(0)
		assert.True(t, hasMinimalMeasurements(circuit))
	})

	t.Run("circuit without measurements", func(t *testing.T) {
		circuit := quo.NewCircuit(2)
		circuit.H(0).CX(0, 1)
		assert.False(t, hasMinimalMeasurements(circuit))
	})
}

func TestMapBackendType(t *testing.T) {
	assert.Equal(t, quo.BackendTypeSimulator, mapBackendType(true))
	assert.Equal(t, quo.BackendTypeReal, mapBackendType(false))
}

func TestMapBackendStatus(t *testing.T) {
	tests := []struct {
		ibmStatus string
		expected  quo.BackendStatus
	}{
		{"online", quo.BackendStatusOnline},
		{"active", quo.BackendStatusOnline},
		{"offline", quo.BackendStatusOffline},
		{"retired", quo.BackendStatusOffline},
		{"busy", quo.BackendStatusBusy},
		{"pending", quo.BackendStatusBusy},
		{"unknown", quo.BackendStatusOffline}, // Default
	}

	for _, tt := range tests {
		t.Run(tt.ibmStatus, func(t *testing.T) {
			result := mapBackendStatus(tt.ibmStatus)
			assert.Equal(t, tt.expected, result)
		})
	}
}
