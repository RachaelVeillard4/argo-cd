package main

import (
	"context"
	"fmt"
	"time"

	"github.com/argoproj/argo-cd/server/apiserver"
	"github.com/argoproj/argo-cd/util/settings"
)

func main() {
	fmt.Println("Starting OIDC Hot-Reload Demo...")

	initialSettings := &settings.Settings{
		OIDC: settings.OIDCConfig{
			Issuer:       "https://issuer.example.com",
			ClientID:     "client-id",
			ClientSecret: "secret-v1",
		},
	}

	settingsMgr := settings.NewSettingsManager(initialSettings)

	server, err := apiserver.NewAPIServer(settingsMgr)
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	server.Start(ctx)

	// Verify with initial secret
	_, err = server.VerifyToken("valid-token-for-secret-v1")
	fmt.Printf("Verification with secret-v1: %v\n", err == nil)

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
	fmt.Printf("Verification with secret-v2: %v\n", err == nil)

	// Verify old secret fails
	_, err = server.VerifyToken("valid-token-for-secret-v1")
	fmt.Printf("Verification with old secret-v1: %v\n", err == nil)
}
