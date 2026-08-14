package settings

import (
	"sync"
)

type OIDCConfig struct {
	Issuer       string
	ClientID     string
	ClientSecret string
}

type Settings struct {
	OIDC OIDCConfig
}

type SettingsManager struct {
	mu          sync.RWMutex
	settings    *Settings
	subscribers []chan *Settings
}

func NewSettingsManager(initial *Settings) *SettingsManager {
	return &SettingsManager{
		settings: initial,
	}
}

func (m *SettingsManager) GetSettings() *Settings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings
}

func (m *SettingsManager) UpdateSettings(newSettings *Settings) {
	m.mu.Lock()
	m.settings = newSettings
	subscribers := make([]chan *Settings, len(m.subscribers))
	copy(subscribers, m.subscribers)
	m.mu.Unlock()

	for _, ch := range subscribers {
		select {
		case ch <- newSettings:
		default:
		}
	}
}

func (m *SettingsManager) Subscribe() chan *Settings {
	m.mu.Lock()
	defer m.mu.Unlock()
	ch := make(chan *Settings, 10)
	ch <- m.settings
	m.subscribers = append(m.subscribers, ch)
	return ch
}
