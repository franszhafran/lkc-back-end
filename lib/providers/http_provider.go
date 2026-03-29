package providers

import "github.com/go-resty/resty/v2"

// HttpProvider wraps resty client for HTTP operations
type HttpProvider struct {
	client *resty.Client
}

// NewHttpProvider creates a new HTTP provider
func NewHttpProvider(client *resty.Client) *HttpProvider {
	return &HttpProvider{
		client: client,
	}
}

// GetClient returns the underlying resty client
func (p *HttpProvider) GetClient() *resty.Client {
	return p.client
}
