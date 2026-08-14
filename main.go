package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/argoproj/argo-cd/util/oidc"
	"github.com/argoproj/argo-cd/util/settings"
)

func main() {
	fmt.Println("Starting OIDC Hot-Reload Demonstration...")

	initialSettings := &settings.Settings{
		OIDCIssuer:       "https://issuer.com",
		OIDCClientID:     "client-id",
		OIDCClientSecret: "secret-v1",
	}
	settingsMgr := settings.NewSettingsManager(initialSettings)

	factory := func(config oidc.OIDCConfig) (oidc.Provider, error) {
		if config.Issuer == "" {
			return nil, fmt.Errorf("invalid issuer")
		}
		return &mockProvider{config: config}, nil
	}

	initialConfig := oidc.OIDCConfig{
		Issuer:       initialSettings.OIDCIssuer,
		ClientID:     initialSettings.OIDCClientID,
		ClientSecret: initialSettings.OIDCClientSecret,
	}
	oidcClient, err := oidc.NewClient(initialConfig, factory)
	if err != nil {
		log.Fatalf("Failed to initialize OIDC client: %v", err)
	}

	settingsMgr.Subscribe(func(s *settings.Settings) {
		newConfig := oidc.OIDCConfig{
			Issuer:       s.OIDCIssuer,
			ClientID:     s.OIDCClientID,
			ClientSecret: s.OIDCClientSecret,
		}
		log.Printf("[Settings Watcher] Detected settings change. Reloading OIDC configuration...")
		if err := oidcClient.UpdateConfig(newConfig); err != nil {
			log.Printf("[Settings Watcher] Error reloading OIDC configuration (falling back to last-known-good): %v", err)
		} else {
			log.Printf("[Settings Watcher] OIDC configuration successfully reloaded.")
		}
	})

	ctx := context.Background()

	prov := oidcClient.GetProvider()
	verifier := prov.Verifier()
	_, err = verifier.Verify(ctx, "secret-v1")
	log.Printf("Verification with secret-v1: success=%t (err=%v)", err == nil, err)

	newSettings := &settings.Settings{
		OIDCIssuer:       "https://issuer.com",
		OIDCClientID:     "client-id",
		OIDCClientSecret: "secret-v2",
	}
	settingsMgr.UpdateSettings(newSettings)

	prov = oidcClient.GetProvider()
	verifier = prov.Verifier()
	_, err = verifier.Verify(ctx, "secret-v2")
	log.Printf("Verification with secret-v2 (after update): success=%t (err=%v)", err == nil, err)

	_, err = verifier.Verify(ctx, "secret-v1")
	log.Printf("Verification with secret-v1 (after update): success=%t (err=%v)", err == nil, err)

	invalidSettings := &settings.Settings{
		OIDCIssuer:       "",
		OIDCClientID:     "client-id",
		OIDCClientSecret: "secret-invalid",
	}
	settingsMgr.UpdateSettings(invalidSettings)

	prov = oidcClient.GetProvider()
	verifier = prov.Verifier()
	_, err = verifier.Verify(ctx, "secret-v2")
	log.Printf("Verification with secret-v2 (after invalid update): success=%t (err=%v)", err == nil, err)
}

type mockProvider struct {
	config oidc.OIDCConfig
}

func (m *mockProvider) Verifier() oidc.TokenVerifier {
	return &mockVerifier{config: m.config}
}

type mockVerifier struct {
	config oidc.OIDCConfig
}

func (v *mockVerifier) Verify(ctx context.Context, token string) (*oidc.Claims, error) {
	time.Sleep(10 * time.Millisecond)
	if token != v.config.ClientSecret {
		return nil, fmt.Errorf("invalid token/secret mismatch")
	}
	return &oidc.Claims{Subject: "user", Email: "user@example.com"}, nil
}
