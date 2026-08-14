package apiserver

import (
	"context"
	"log"
	"sync"

	"github.com/argoproj/argo-cd/util/oidc"
	"github.com/argoproj/argo-cd/util/settings"
)

type APIServer struct {
	settingsMgr *settings.SettingsManager
	oidcClient  *oidc.Client
	mu          sync.RWMutex
}

func NewAPIServer(settingsMgr *settings.SettingsManager) (*APIServer, error) {
	initialSettings := settingsMgr.GetSettings()
	
	oidcConfig := oidc.OIDCConfig{
		Issuer:       initialSettings.OIDC.Issuer,
		ClientID:     initialSettings.OIDC.ClientID,
		ClientSecret: initialSettings.OIDC.ClientSecret,
	}
	
	provider, err := oidc.NewOIDCProvider(oidcConfig)
	if err != nil {
		return nil, err
	}
	
	oidcClient := oidc.NewClient(provider)
	
	server := &APIServer{
		settingsMgr: settingsMgr,
		oidcClient:  oidcClient,
	}
	
	return server, nil
}

func (s *APIServer) Start(ctx context.Context) {
	settingsChan := s.settingsMgr.Subscribe()
	
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case newSettings := <-settingsChan:
				s.handleSettingsUpdate(newSettings)
			}
		}
		}()
}

func (s *APIServer) handleSettingsUpdate(newSettings *settings.Settings) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	currentProvider := s.oidcClient.GetProvider()
	currentConfig := currentProvider.GetConfig()
	
	if currentConfig.Issuer == newSettings.OIDC.Issuer &&
		currentConfig.ClientID == newSettings.OIDC.ClientID &&
		currentConfig.ClientSecret == newSettings.OIDC.ClientSecret {
		return
	}
	
	newOIDCConfig := oidc.OIDCConfig{
		Issuer:       newSettings.OIDC.Issuer,
		ClientID:     newSettings.OIDC.ClientID,
		ClientSecret: newSettings.OIDC.ClientSecret,
	}
	
	newProvider, err := oidc.NewOIDCProvider(newOIDCConfig)
	if err != nil {
		log.Printf("Failed to reload OIDC configuration: %v. Keeping old configuration.", err)
		return
	}
	
	s.oidcClient.UpdateProvider(newProvider)
	log.Println("OIDC configuration successfully reloaded.")
}

func (s *APIServer) VerifyToken(token string) (string, error) {
	provider := s.oidcClient.GetProvider()
	return provider.Verify(token)
}
