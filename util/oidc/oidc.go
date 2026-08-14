package oidc

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

// OIDCConfig holds the configuration for OIDC provider.
type OIDCConfig struct {
	Issuer       string
	ClientID     string
	ClientSecret string
}

// TokenVerifier defines the interface for verifying OIDC tokens.
type TokenVerifier interface {
	Verify(ctx context.Context, token string) (*Claims, error)
}

// Claims represents the claims returned from token verification.
type Claims struct {
	Subject string
	Email   string
}

// Provider defines the interface for OIDC provider.
type Provider interface {
	Verifier() TokenVerifier
}

// Client represents the OIDC client wrapper that supports hot-reloading.
type Client struct {
	providerVal atomic.Value // holds the active Provider
	mu          sync.RWMutex
	config      OIDCConfig
	factory     func(config OIDCConfig) (Provider, error)
}

// NewClient creates a new OIDC Client with the initial configuration.
func NewClient(config OIDCConfig, factory func(config OIDCConfig) (Provider, error)) (*Client, error) {
	if factory == nil {
		return nil, errors.New("factory cannot be nil")
	}
	prov, err := factory(config)
	if err != nil {
		return nil, err
	}
	c := &Client{
		config:  config,
		factory: factory,
	}
	c.providerVal.Store(prov)
	return c, nil
}

// GetProvider returns the active Provider atomically.
func (c *Client) GetProvider() Provider {
	return c.providerVal.Load().(Provider)
}

// UpdateConfig updates the OIDC configuration atomically.
// If the new configuration is invalid, it logs the error and continues using the last-known-good configuration.
func (c *Client) UpdateConfig(newConfig OIDCConfig) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Try to initialize the new provider
	newProv, err := c.factory(newConfig)
	if err != nil {
		// Graceful Fallback: keep the old provider and return the error
		return err
	}

	// Atomic Swap
			c.providerVal.Store(newProv)
	c.config = newConfig
	return nil
}

// GetConfig returns the current configuration in a thread-safe manner.
func (c *Client) GetConfig() OIDCConfig {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.config
}
