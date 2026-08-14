package apiserver

import (
	"context"
	"testing"
	"time"

	"github.com/argoproj/argo-cd/util/settings"
)

func TestOIDCSecretHotReload(t *testing.T) {
	initialSettings := &settings.Settings{
		OIDC: settings.OIDCConfig{
			Issuer:       "https://issuer.example.com",
			ClientID:     "client-id",
			ClientSecret: "secret-v1",
		},
	}
	
	settingsMgr := settings.NewSettingsManager(initialSettings)
	
	server, err := NewAPIServer(settingsMgr)
	if err != nil {
		t.Fatalf("failed to create API server: %v", err)
	}
	
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	server.Start(ctx)
	
	// Verify with initial secret
	_, err = server.VerifyToken("valid-token-for-secret-v1")
	if err != nil {
		t.Errorf("expected token verification to succeed with secret-v1, got error: %v", err)
	}
	
	// Update settings with new secret
	newSettings := &settings.Settings{
		OIDC: settings.OIDCConfig{
			Issuer:       "https://issuer.example.com",
			ClientID:     "client-id",
			ClientSecret: "secret-v2",
		},
	}
	
	settingsMgr.UpdateSettings(newSettings)
	
	// Allow some time for the goroutine to process the update
	time.Sleep(100 * time.Millisecond)
	
	// Verify with new secret
	_, err = server.VerifyToken("valid-token-for-secret-v2")
	if err != nil {
		t.Errorf("expected token verification to succeed with secret-v2, got error: %v", err)
	}
	
	// Verify old secret fails
	_, err = server.VerifyToken("valid-token-for-secret-v1")
	if err == nil {
		t.Error("expected token verification to fail with old secret-v1, but it succeeded")
	}
}
