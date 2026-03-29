package services

import (
	"net/url"

	"github.com/franszhafran/lkc-back-end/lib/providers"
)

// AdminServiceConfig holds configuration for admin service
type AdminServiceConfig struct {
	AdminServiceBasePath     string    `json:"ADMIN_SERVICE_BASE_PATH"`
	AdminServiceBasePathUrl  *url.URL  `json:"ADMIN_SERVICE_BASE_PATH_URL"`
	AdminServiceOriginUrl    string    `json:"ADMIN_SERVICE_ORIGIN_URL"`
	AdminServiceAuthorization string   `json:"ADMIN_SERVICE_AUTHORIZATION"`
}

// AdminServiceProvider handles communication with admin service
type AdminServiceProvider struct {
	httpProvider *providers.HttpProvider
	config       AdminServiceConfig
}

// NewAdminServiceProvider creates a new admin service provider
func NewAdminServiceProvider(httpProvider *providers.HttpProvider, config AdminServiceConfig) *AdminServiceProvider {
	return &AdminServiceProvider{
		httpProvider: httpProvider,
		config:       config,
	}
}

// GetHttpProvider returns the underlying HTTP provider
func (p *AdminServiceProvider) GetHttpProvider() *providers.HttpProvider {
	return p.httpProvider
}

// GetConfig returns the admin service configuration
func (p *AdminServiceProvider) GetConfig() AdminServiceConfig {
	return p.config
}
