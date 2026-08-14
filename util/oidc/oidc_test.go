package oidc

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type mockProvider struct {
	config OIDCConfig
}

func (m *mockProvider) Verifier() TokenVerifier {
	return &mockVerifier{config: m.config}
}

type mockVerifier struct {
	config OIDCConfig
}

func (v *mockVerifier) Verify(ctx context.Context, token string) (*Claims, error) {
	time.Sleep(10 * time.Millisecond)
	if token != v.config.ClientSecret {
		return nil, errors.New("invalid token/secret mismatch")
	}
	return &Claims{Subject: "user", Email: "user@example.com"}, nil
}

func TestOIDCManager_HotReloadAndConcurrency(t *testing.T) {
	initialConfig := OIDCConfig{
		Issuer:       "https://issuer.com",
		ClientID:     "client-id",
		ClientSecret: "secret-v1",
	}

	factory := func(config OIDCConfig) (Provider, error) {
		if config.Issuer == "" {
			return nil, errors.New("invalid issuer")
		}
		return &mockProvider{config: config}, nil
	}

	client, err := NewClient(initialConfig, factory)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	prov := client.GetProvider()
	verifier := prov.Verifier()
	_, err = verifier.Verify(context.Background(), "secret-v1")
	if err != nil {
		t.Errorf("expected verification to succeed with secret-v1, got: %v", err)
	}

	var wg sync.WaitGroup
	numRequests := 50
	startChan := make(chan struct{})

	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			<-startChan

			p := client.GetProvider()
			v := p.Verifier()

			_, _ = v.Verify(context.Background(), "secret-v1")
			_, _ = v.Verify(context.Background(), "secret-v2")
		}(i)
	}

	close(startChan)

	newConfig := OIDCConfig{
		Issuer:       "https://issuer.com",
		ClientID:     "client-id",
		ClientSecret: "secret-v2",
	}

	time.Sleep(5 * time.Millisecond)
	err = client.UpdateConfig(newConfig)
	if err != nil {
		t.Fatalf("failed to update config: %v", err)
	}

	wg.Wait()

	postProv := client.GetProvider()
	postVerifier := postProv.Verifier()
	_, err = postVerifier.Verify(context.Background(), "secret-v2")
	if err != nil {
		t.Errorf("expected post-reload verification to succeed with secret-v2, got: %v", err)
	}
	_, err = postVerifier.Verify(context.Background(), "secret-v1")
	if err == nil {
		t.Error("expected post-reload verification to fail with old secret-v1, but it succeeded")
	}
}

func TestOIDCManager_GracefulFallback(t *testing.T) {
	initialConfig := OIDCConfig{
		Issuer:       "https://issuer.com",
		ClientID:     "client-id",
		ClientSecret: "secret-v1",
	}

	factory := func(config OIDCConfig) (Provider, error) {
		if config.Issuer == "" {
			return nil, errors.New("invalid issuer")
		}
		return &mockProvider{config: config}, nil
	}

	client, err := NewClient(initialConfig, factory)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	invalidConfig := OIDCConfig{
		Issuer:       "",
		ClientID:     "client-id",
		ClientSecret: "secret-invalid",
	}

	err = client.UpdateConfig(invalidConfig)
	if err == nil {
		t.Error("expected update with invalid config to return error, but got nil")
	}

	prov := client.GetProvider()
	verifier := prov.Verifier()
	_, err = verifier.Verify(context.Background(), "secret-v1")
	if err != nil {
		t.Errorf("expected client to fallback to last-known-good config, but verification failed: %v", err)
	}
}
