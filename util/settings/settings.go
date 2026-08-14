package settings

import (
	"sync"
)

// Settings represents the Argo CD settings.
type Settings struct {
	OIDCIssuer       string
	OIDCClientID     string
	OIDCClientSecret string
}

// SettingsManager manages settings and notifies subscribers of changes.
type SettingsManager struct {
	mu          sync.RWMutex
	settings    *Settings
	subscribers []func(*Settings)
}

// NewSettingsManager creates a new SettingsManager.
func NewSettingsManager(initialSettings *Settings) *SettingsManager {
	return &SettingsManager{
		settings: initialSettings,
	}
}

// GetSettings returns the current settings.
func (m *SettingsManager) GetSettings() *Settings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings
}

// UpdateSettings updates the settings and notifies all subscribers.
func (m *SettingsManager) UpdateSettings(newSettings *Settings) {
	m.mu.Lock()
	m.settings = newSettings
	subscribers := make([]func(*Settings), len(m.subscribers))
	copy(subscribers, m.subscribers)
	m.mu.Unlock()

	for _, sub := range subscribers {
		sub(newSettings)
	}
}

// Subscribe registers a callback to be notified when settings change.
func (m *SettingsManager) Subscribe(callback func(*Settings)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.subscribers = append(m.subscribers, callback)
}
