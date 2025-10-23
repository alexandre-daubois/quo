package ibm

import (
	"fmt"
	"math"
	"time"

	"qo"
)

const (
	// Default polling interval for job status checks
	defaultPollInterval = 2 * time.Second
	// Default timeout for job completion
	defaultTimeout = 5 * time.Minute
)

// Job represents a quantum job submitted to IBM Quantum.
type Job struct {
	id        string
	client    *client
	numQubits int
}

// ID returns the unique identifier for this job.
func (j *Job) ID() string {
	return j.id
}

// Status returns the current status of the job.
func (j *Job) Status() (quo.JobStatus, error) {
	jobResp, err := j.client.getJob(j.id)
	if err != nil {
		return "", fmt.Errorf("failed to get job status: %w", err)
	}

	return mapJobStatus(jobResp.Status), nil
}

// Wait blocks until the job completes and returns the result.
// Uses default timeout of 5 minutes.
func (j *Job) Wait() (*quo.Result, error) {
	return j.WaitWithTimeout(defaultTimeout)
}

// WaitWithTimeout blocks until the job completes or the timeout expires.
func (j *Job) WaitWithTimeout(timeout time.Duration) (*quo.Result, error) {
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(defaultPollInterval)
	defer ticker.Stop()

	for {
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("job %s timed out after %v", j.id, timeout)
		}

		jobResp, err := j.client.getJob(j.id)
		if err != nil {
			return nil, fmt.Errorf("failed to get job status: %w", err)
		}

		status := mapJobStatus(jobResp.Status)

		switch status {
		case quo.JobStatusCompleted:
			results, err := j.client.getJobResults(j.id)
			if err != nil {
				return nil, fmt.Errorf("failed to get job results: %w", err)
			}
			return j.parseResults(results)

		case quo.JobStatusFailed:
			errorMsg := "unknown error"
			if results, ok := jobResp.Results["errors"]; ok {
				errorMsg = fmt.Sprintf("%v", results)
			}
			return nil, fmt.Errorf("job %s failed: %s", j.id, errorMsg)

		case quo.JobStatusCancelled:
			return nil, fmt.Errorf("job %s was cancelled", j.id)

		case quo.JobStatusQueued, quo.JobStatusRunning:
			select {
			case <-ticker.C:
				continue
			case <-time.After(time.Until(deadline)):
				return nil, fmt.Errorf("job %s timed out after %v", j.id, timeout)
			}

		default:
			return nil, fmt.Errorf("unknown job status: %s", jobResp.Status)
		}
	}
}

// Cancel attempts to cancel the job if it's still queued or running.
func (j *Job) Cancel() error {
	return j.client.cancelJob(j.id)
}

// parseResults converts IBM Quantum job results to quo.Result format.
func (j *Job) parseResults(results map[string]interface{}) (*quo.Result, error) {
	var counts map[string]interface{}

	if resultsArray, ok := results["results"].([]interface{}); ok && len(resultsArray) > 0 {
		if resultObj, ok := resultsArray[0].(map[string]interface{}); ok {
			if data, ok := resultObj["data"].(map[string]interface{}); ok {
				// Look for classical register data with samples
				for key, value := range data {
					if regData, ok := value.(map[string]interface{}); ok {
						if samples, ok := regData["samples"].([]interface{}); ok {
							counts = make(map[string]interface{})
							for _, sample := range samples {
								if sampleStr, ok := sample.(string); ok {
									if _, exists := counts[sampleStr]; !exists {
										counts[sampleStr] = 0
									}
									counts[sampleStr] = counts[sampleStr].(int) + 1
								}
							}
							if len(counts) > 0 {
								break
							}
						}
					}
					if c, ok := value.(map[string]interface{}); ok {
						if _, hasCount := c["counts"]; hasCount {
							counts = c
							break
						}
					}
					_ = key
				}
			}
		}
	}

	if counts == nil {
		return nil, fmt.Errorf("unable to extract measurement counts from job results")
	}

	// IBM returns counts as {"00": 512, "11": 512} or {"0x0": 512, "0x3": 512}
	stateSize := 1 << j.numQubits
	stateVector := make([]complex128, stateSize)
	measurements := make(map[quo.Qubit]int)

	totalShots := 0.0
	for bitString, countVal := range counts {
		var count float64
		switch v := countVal.(type) {
		case float64:
			count = v
		case int:
			count = float64(v)
		default:
			continue
		}
		totalShots += count

		// Parse bit string (could be "00", "11", "0x0", "0x3", etc.)
		stateIndex, err := parseBitString(bitString, j.numQubits)
		if err != nil {
			continue
		}

		if stateIndex < stateSize {
			stateVector[stateIndex] = complex(count, 0)
		}
	}

	if totalShots > 0 {
		norm := complex(totalShots, 0)
		for i := range stateVector {
			if stateVector[i] != 0 {
				stateVector[i] = complex(real(stateVector[i])/real(norm), 0)
				prob := real(stateVector[i])
				if prob > 0 {
					amp := complex(math.Sqrt(prob), 0)
					stateVector[i] = amp
				}
			}
		}
	}

	return &quo.Result{
		StateVector:  stateVector,
		Measurements: measurements,
	}, nil
}

// parseBitString converts various bit string formats to a state index.
// Supports formats like: "00", "11", "101", "0x0", "0x3", etc.
func parseBitString(s string, numQubits int) (int, error) {
	if len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		var val int
		_, err := fmt.Sscanf(s, "0x%x", &val)
		return val, err
	}

	val := 0
	for i, ch := range s {
		if ch == '1' {
			bitPos := len(s) - 1 - i
			val |= (1 << bitPos)
		} else if ch != '0' {
			return 0, fmt.Errorf("invalid bit string: %s", s)
		}
	}

	return val, nil
}

// mapJobStatus converts IBM job status strings to quo.JobStatus.
func mapJobStatus(ibmStatus string) quo.JobStatus {
	switch ibmStatus {
	case "Queued", "queued":
		return quo.JobStatusQueued
	case "Running", "running":
		return quo.JobStatusRunning
	case "Completed", "completed":
		return quo.JobStatusCompleted
	case "Failed", "failed":
		return quo.JobStatusFailed
	case "Cancelled", "cancelled", "Canceled", "canceled":
		return quo.JobStatusCancelled
	default:
		// Unknown status, treat as queued
		return quo.JobStatusQueued
	}
}
