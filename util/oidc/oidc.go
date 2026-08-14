package oidc

import (
	"errors"
	"sync/atomic"
)

type OIDCProvider interface {
	Verify(token string) (string, error)
	GetConfig() OIDCConfig
}

type OIDCConfig struct {
	Issuer       string
	ClientID     string
	ClientSecret string
}

type mockOIDCProvider struct {
	config OIDCConfig
}

func NewOIDCProvider(config OIDCConfig) (OIDCProvider, error) {
	if config.Issuer == "" || config.ClientID == "" {
		return nil, errors.New("invalid OIDC configuration")
	}
	return &mockOIDCProvider{config: config}, nil
}

func (p *mockOIDCProvider) Verify(token string) (string, error) {
	if token == "valid-token-for-" + p.config.ClientSecret {
		return "user", nil
	}
	return "", errors.New("invalid token")
}

func (p *mockOIDCProvider) GetConfig() OIDCConfig {
	return p.config
}

type Client struct {
	provider atomic.Value
}

func NewClient(initial OIDCProvider) *Client {
	c := &Client{}
	c.provider.Store(initial)
	return c
}

func (c *Client) GetProvider() OIDCProvider {
	return c.provider.Load().(OIDCProvider)
}

func (c *Client) UpdateProvider(newProvider OIDCProvider) {
	c.provider.Store(newProvider)
}
