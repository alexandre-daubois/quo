package ibm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// IBM API version header value
	apiVersion = "2025-05-01"
	// Transpiler service URL
	transpilerBaseURL = "https://cloud-transpiler.quantum.ibm.com"
)

// client is an HTTP client for the IBM Quantum REST API.
type client struct {
	config       *Config
	tokenManager *tokenManager
	httpClient   *http.Client
}

// newClient creates a new IBM Quantum API client.
func newClient(config *Config) (*client, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &client{
		config:       config,
		tokenManager: newTokenManager(config.APIKey),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// doRequest performs an HTTP request with proper authentication headers.
func (c *client) doRequest(method, path string, body interface{}) ([]byte, error) {
	token, err := c.tokenManager.getToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	var bodyReader io.Reader
	if body != nil {
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	url := c.config.BaseURL() + path
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Service-CRN", c.config.ServiceCRN)
	req.Header.Set("IBM-API-Version", apiVersion)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errorResp struct {
			Message string `json:"message"`
			Error   string `json:"error"`
		}
		if json.Unmarshal(respBody, &errorResp) == nil && errorResp.Message != "" {
			return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, errorResp.Message)
		}
		if json.Unmarshal(respBody, &errorResp) == nil && errorResp.Error != "" {
			return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, errorResp.Error)
		}
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// submitJobRequest represents a job submission request to IBM Quantum.
type submitJobRequest struct {
	ProgramID string                 `json:"program_id"`
	Backend   string                 `json:"backend"`
	Hub       string                 `json:"hub"`
	Group     string                 `json:"group"`
	Project   string                 `json:"project"`
	Params    map[string]interface{} `json:"params"`
	SessionID string                 `json:"session_id,omitempty"`
}

// jobResponse represents a job in the IBM Quantum API.
type jobResponse struct {
	ID      string                 `json:"id"`
	Status  string                 `json:"status"`
	Backend string                 `json:"backend"`
	Created string                 `json:"created"`
	Results map[string]interface{} `json:"results,omitempty"`
}

// backendResponse represents a backend device in the IBM Quantum API.
type backendResponse struct {
	Name      string `json:"name"`
	Simulator bool   `json:"simulator"`
	Status    string `json:"status"`
	NumQubits int    `json:"num_qubits"`
	Version   string `json:"version"`
}

// transpileRequest represents a transpilation request.
type transpileRequest struct {
	QasmCircuits string `json:"qasm_circuits"`
}

// transpileResponse represents the transpilation task response.
type transpileResponse struct {
	TaskID string `json:"task_id"`
	State  string `json:"state"`
	Result []struct {
		Qasm string `json:"qasm"`
	} `json:"result"`
}

// submitJob submits a quantum circuit job to IBM Quantum.
func (c *client) submitJob(programID, backend, qasmCode string) (*jobResponse, error) {
	// Format params according to IBM Quantum Runtime Sampler API V2
	// The Sampler V2 expects "pubs" as an array of pub tuples
	// Each pub is an array with the circuit as first element
	params := map[string]interface{}{
		"pubs": [][]string{
			{qasmCode},
		},
		"version": 2,
	}

	reqBody := submitJobRequest{
		ProgramID: programID,
		Backend:   backend,
		Hub:       "ibm-q",
		Group:     "open",
		Project:   "main",
		Params:    params,
	}

	respBody, err := c.doRequest("POST", "/jobs", reqBody)
	if err != nil {
		return nil, err
	}

	var job jobResponse
	if err := json.Unmarshal(respBody, &job); err != nil {
		return nil, fmt.Errorf("failed to parse job response: %w", err)
	}

	return &job, nil
}

// getJob retrieves the status of a job.
func (c *client) getJob(jobID string) (*jobResponse, error) {
	respBody, err := c.doRequest("GET", "/jobs/"+jobID, nil)
	if err != nil {
		return nil, err
	}

	var job jobResponse
	if err := json.Unmarshal(respBody, &job); err != nil {
		return nil, fmt.Errorf("failed to parse job response: %w", err)
	}

	return &job, nil
}

// getJobResults retrieves the results of a completed job.
func (c *client) getJobResults(jobID string) (map[string]interface{}, error) {
	respBody, err := c.doRequest("GET", "/jobs/"+jobID+"/results", nil)
	if err != nil {
		return nil, err
	}

	var results map[string]interface{}
	if err := json.Unmarshal(respBody, &results); err != nil {
		return nil, fmt.Errorf("failed to parse job results: %w", err)
	}

	return results, nil
}

// cancelJob cancels a running or queued job.
func (c *client) cancelJob(jobID string) error {
	_, err := c.doRequest("DELETE", "/jobs/"+jobID, nil)
	return err
}

// transpileCircuit transpiles a QASM circuit for a specific backend.
func (c *client) transpileCircuit(qasmCode, backend string) (string, error) {
	token, err := c.tokenManager.getToken()
	if err != nil {
		return "", fmt.Errorf("failed to get access token: %w", err)
	}

	reqBody := transpileRequest{
		QasmCircuits: qasmCode,
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/transpile?backend=%s&optimization_level=1&ai=auto", transpilerBaseURL, backend)
	req, err := http.NewRequest("POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("transpile request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("transpile failed (status %d): %s", resp.StatusCode, string(respBody))
	}

	var transpileResp transpileResponse
	if err := json.Unmarshal(respBody, &transpileResp); err != nil {
		return "", fmt.Errorf("failed to parse transpile response: %w", err)
	}

	if transpileResp.State == "SUCCESS" && len(transpileResp.Result) > 0 {
		return transpileResp.Result[0].Qasm, nil
	}

	taskID := transpileResp.TaskID
	if taskID == "" {
		return "", fmt.Errorf("no task ID returned from transpiler")
	}

	for i := 0; i < 30; i++ { // Max 30 attempts
		time.Sleep(1 * time.Second)

		statusURL := fmt.Sprintf("%s/transpile/%s", transpilerBaseURL, taskID)
		statusReq, err := http.NewRequest("GET", statusURL, nil)
		if err != nil {
			return "", fmt.Errorf("failed to create status request: %w", err)
		}

		statusReq.Header.Set("Authorization", "Bearer "+token)
		statusReq.Header.Set("Accept", "application/json")

		statusResp, err := c.httpClient.Do(statusReq)
		if err != nil {
			return "", fmt.Errorf("status request failed: %w", err)
		}
		defer statusResp.Body.Close()

		statusBody, err := io.ReadAll(statusResp.Body)
		if err != nil {
			return "", fmt.Errorf("failed to read status response: %w", err)
		}

		var statusData transpileResponse
		if err := json.Unmarshal(statusBody, &statusData); err != nil {
			return "", fmt.Errorf("failed to parse status response: %w", err)
		}

		if statusData.State == "SUCCESS" && len(statusData.Result) > 0 {
			return statusData.Result[0].Qasm, nil
		}

		if statusData.State == "FAILURE" || statusData.State == "FAILED" {
			return "", fmt.Errorf("transpilation failed")
		}
	}

	return "", fmt.Errorf("transpilation timeout")
}

// listBackends retrieves all available backend devices.
func (c *client) listBackends() ([]backendResponse, error) {
	respBody, err := c.doRequest("GET", "/backends", nil)
	if err != nil {
		return nil, err
	}

	var rawResponse map[string]interface{}
	if err := json.Unmarshal(respBody, &rawResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response as JSON: %w", err)
	}

	backends := make([]backendResponse, 0)

	if devicesRaw, ok := rawResponse["devices"]; ok {
		switch devices := devicesRaw.(type) {
		case []interface{}:
			for _, dev := range devices {
				switch d := dev.(type) {
				case string:
					backends = append(backends, backendResponse{
						Name:      d,
						Simulator: false,
						Status:    "online",
						NumQubits: 0,
						Version:   "unknown",
					})
				case map[string]interface{}:
					if name, ok := d["name"].(string); ok {
						backends = append(backends, backendResponse{
							Name:      name,
							Simulator: false,
							Status:    "online",
							NumQubits: 0,
							Version:   "unknown",
						})
					}
				}
			}
		}
	}

	return backends, nil
}
