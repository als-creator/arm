// Package settings хранит пользовательские настройки TUI.
package settings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Settings — сохраняемые между запусками настройки.
type Settings struct {
	Theme        string            `json:"theme,omitempty"`
	SaveTheme    *bool             `json:"save_theme,omitempty"`
	MouseEnabled *bool             `json:"mouse_enabled,omitempty"`
	MaxAgeHours  int               `json:"max_age_hours,omitempty"`
	MaxTimeSec   int               `json:"max_time_sec,omitempty"`
	Parallel     int               `json:"parallel,omitempty"`
	AllowStale   *bool             `json:"allow_stale,omitempty"`
	SpeedUnit    string            `json:"speed_unit,omitempty"` // mbit, mbs, kbit, kbs
	Keys         map[string]string `json:"keys,omitempty"`       // action -> key (rune or name)
}

// SpeedUnitOrDefault возвращает единицу скорости (по умолчанию mbit/s).
func (s Settings) SpeedUnitOrDefault() string {
	switch s.SpeedUnit {
	case "mbit", "mbs", "kbit", "kbs":
		return s.SpeedUnit
	default:
		return "mbit"
	}
}

// SaveThemeEnabled возвращает true, если сохранение темы включено (по умолчанию true).
func (s Settings) SaveThemeEnabled() bool {
	if s.SaveTheme == nil {
		return true
	}
	return *s.SaveTheme
}

// MouseEnabledOn возвращает true, если поддержка мыши включена (по умолчанию true).
func (s Settings) MouseEnabledOn() bool {
	if s.MouseEnabled == nil {
		return true
	}
	return *s.MouseEnabled
}

// ConfigPath возвращает путь к пользовательскому config.json в XDG config dir.
func ConfigPath() (string, error) { return configPath() }

// configPath возвращает путь к пользовательскому config.json в XDG config dir.
func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "arm", "config.json"), nil
}

// Load читает настройки. Отсутствие файла — не ошибка.
func Load() (Settings, error) {
	path, err := configPath()
	if err != nil {
		return Settings{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Settings{}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, err
	}
	return s, nil
}

// Save атомарно записывает настройки.
func Save(s Settings) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), "config-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
