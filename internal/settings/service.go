package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/d7omdev/stashd/internal/atomicfile"
)

// ServiceConfig is the part of clipse's config.json that the Settings window edits.
// The daemon keeps reading the whole file with clipse's loader.
type ServiceConfig struct {
	MaxHistory      int      // keep at most N items (clipse "maxHistory"; 0 = no limit)
	KeepDays        int      // delete after N days (clipse "deleteAfter" is in seconds; 0 = never)
	ExcludedApps    []string // never record from these apps (clipse "excludedApps")
	AllowDuplicates bool     // clipse "allowDuplicates"
}

const day = 24 * 60 * 60

func ServiceConfigPath() string {
	if p := os.Getenv("STASHD_CONFIG_FILE"); p != "" {
		return p
	}
	return filepath.Join(Dir(), "config.json")
}

// LoadService reads the editable fields from config.json (clipse defaults when missing).
func LoadService(path string) (ServiceConfig, error) {
	c := ServiceConfig{MaxHistory: 100}
	raw, err := readJSONObject(path)
	if err != nil {
		return c, err
	}
	get := func(k string, v any) {
		if r, ok := raw[k]; ok {
			_ = json.Unmarshal(r, v)
		}
	}
	var deleteAfter int
	get("maxHistory", &c.MaxHistory)
	get("deleteAfter", &deleteAfter)
	get("excludedApps", &c.ExcludedApps)
	get("allowDuplicates", &c.AllowDuplicates)
	if deleteAfter > 0 {
		c.KeepDays = (deleteAfter + day - 1) / day
	}
	return c, nil
}

// SaveService writes the editable fields back, keeping every other key in the file.
func SaveService(path string, c ServiceConfig) error {
	if c.MaxHistory < 0 {
		return errors.New("maximum items can't be negative")
	}
	if c.KeepDays < 0 {
		return errors.New("days to keep can't be negative")
	}
	raw, err := readJSONObject(path)
	if err != nil {
		return err
	}
	apps := []string{}
	seen := map[string]bool{}
	for _, a := range c.ExcludedApps {
		a = strings.TrimSpace(a)
		if a != "" && !seen[strings.ToLower(a)] {
			seen[strings.ToLower(a)] = true
			apps = append(apps, a)
		}
	}
	set := func(k string, v any) {
		b, _ := json.Marshal(v)
		raw[k] = b
	}
	set("maxHistory", c.MaxHistory)
	set("deleteAfter", c.KeepDays*day)
	set("excludedApps", apps)
	set("allowDuplicates", c.AllowDuplicates)
	b, err := json.MarshalIndent(raw, "", "    ")
	if err != nil {
		return err
	}
	return atomicfile.Write(path, append(b, '\n'), 0o755)
}

func readJSONObject(path string) (map[string]json.RawMessage, error) {
	raw := map[string]json.RawMessage{}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return raw, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return raw, nil
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return raw, nil
}
