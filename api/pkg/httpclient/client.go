package httpclient

import (
	"net"
	"net/http"
	"time"
)

// DefaultTimeout is the default timeout for HTTP requests (2 minutes)
const DefaultTimeout = 2 * time.Minute

// defaultClient is a shared HTTP client with sensible defaults
var defaultClient *http.Client

func init() {
	defaultClient = NewClient(DefaultTimeout)
}

// NewClient creates a new HTTP client with the specified timeout
func NewClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			DialContext: (&net.Dialer{
				Timeout:   30 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   10,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
			ResponseHeaderTimeout: timeout,
		},
	}
}

// Get returns the default shared HTTP client with 2 minute timeout.
// This client is safe for concurrent use and reuses connections efficiently.
func Get() *http.Client {
	return defaultClient
}

// Do performs an HTTP request using the default client
func Do(req *http.Request) (*http.Response, error) {
	return defaultClient.Do(req)
}
