package ibm

import "errors"

// Config holds the configuration for connecting to IBM Quantum Platform.
type Config struct {
	// APIKey is your IBM Cloud API key used for authentication.
	// Generate one at: https://cloud.ibm.com/iam/apikeys
	APIKey string

	// ServiceCRN is the Cloud Resource Name for your IBM Quantum service instance.
	// Format: crn:v1:bluemix:public:quantum-computing:...
	ServiceCRN string

	// Region specifies the IBM Quantum API region.
	// Valid values: "us" (default) or "eu-de" (European region).
	Region string
}

// Validate checks if the configuration is valid and returns an error if not.
func (c *Config) Validate() error {
	if c.APIKey == "" {
		return errors.New("APIKey is required")
	}
	if c.ServiceCRN == "" {
		return errors.New("ServiceCRN is required")
	}
	if c.Region == "" {
		c.Region = "us" // Default to US region
	}
	if c.Region != "us" && c.Region != "eu-de" {
		return errors.New("Region must be 'us' or 'eu-de'")
	}
	return nil
}

// BaseURL returns the IBM Quantum API base URL for the configured region.
func (c *Config) BaseURL() string {
	if c.Region == "eu-de" {
		return "https://eu-de.quantum.cloud.ibm.com/api/v1"
	}
	return "https://quantum.cloud.ibm.com/api/v1"
}
