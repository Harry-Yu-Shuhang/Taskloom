package main

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
)

// Read display identifiers only. Skip non-standard JSON, scripts, credentials,
// interpolated values, environment fields and everything in login stores.
type displayIDs map[string]bool

var displayPattern = regexp.MustCompile(`^[\pL0-9_][\pL0-9_.:-]*$`)
var privatePattern = regexp.MustCompile(`(?i)^(sk[-_]|ghp_|github_pat_|xox|aiza|akia|eyj)|[a-z0-9]{32,}`)

func (ids displayIDs) add(raw string, model bool) {
	name := strings.Trim(strings.TrimSpace(raw), "\"'")
	if len(name) > 96 || len(ids) >= 256 || strings.Contains(name, "..") {
		return
	}
	parts := strings.Split(name, "/")
	if len(parts) > 2 || (!model && len(parts) > 1) {
		return
	}
	for _, part := range parts {
		if !displayPattern.MatchString(part) || privatePattern.MatchString(part) {
			return
		}
	}
	ids[name] = true
}

func readInventory(c skillRoot) map[string]any {
	models, mcps := displayIDs{}, displayIDs{}
	root := filepath.Dir(c.path)
	files := []string{}
	switch c.id {
	case "codex":
		files = []string{"config.toml"}
	case "claude", "gemini", "qoder", "qoder-cn":
		files = []string{"settings.json"}
	case "cursor":
		files = []string{"mcp.json"}
	case "workbuddy", "workbuddy-ai":
		files = []string{"mcp.json", "models.json"}
	case "dsh":
		for _, profile := range []string{"desktop", "web", "headless", "acp"} {
			folder := filepath.Join("profiles", profile)
			if isRealDir(root) && isRealDir(filepath.Join(root, "profiles")) && isRealDir(filepath.Join(root, folder)) {
				files = append(files, filepath.Join(folder, "cordis.patch.yml"))
			}
		}
	}
	found := false
	if isRealDir(root) {
		for _, file := range files {
			data, err := readLocalFile(filepath.Join(root, file), 2<<20)
			if err != nil {
				continue
			}
			found = true
			switch filepath.Ext(file) {
			case ".toml":
				codexIDs(string(data), models, mcps)
			case ".yml":
				harnessIDs(string(data), models, mcps)
			default:
				jsonIDs(data, file != "mcp.json", models, mcps)
			}
		}
	}
	if c.id == "claude" {
		if data, err := readLocalFile(filepath.Join(filepath.Dir(root), ".claude.json"), 2<<20); err == nil {
			found = true
			jsonIDs(data, false, models, mcps)
		}
	}
	return map[string]any{"models": storeKeys(models), "mcps": storeKeys(mcps), "configFound": found}
}

func jsonIDs(data []byte, withModels bool, models, mcps displayIDs) {
	var doc struct {
		Model      json.RawMessage
		McpServers map[string]struct{}
		Models     []struct{ ID string }
		Providers  map[string]struct {
			Model  string
			Models []struct {
				Model string
				ID    string
			}
		}
	}
	if json.Unmarshal(data, &doc) != nil {
		return
	}
	for id := range doc.McpServers {
		mcps.add(id, false)
	}
	if !withModels {
		return
	}
	var model string
	var named struct{ Name string }
	if json.Unmarshal(doc.Model, &model) == nil {
		models.add(model, true)
	} else if json.Unmarshal(doc.Model, &named) == nil {
		models.add(named.Name, true)
	}
	for _, item := range doc.Models {
		models.add(item.ID, true)
	}
	for _, provider := range doc.Providers {
		models.add(provider.Model, true)
		for _, item := range provider.Models {
			models.add(item.Model, true)
			models.add(item.ID, true)
		}
	}
}

func codexIDs(text string, models, mcps displayIDs) {
	readModel := true
	for _, raw := range strings.Split(text, "\n") {
		value, _, _ := strings.Cut(raw, "#")
		if strings.Contains(value, "\"\"\"") || strings.Contains(value, "'''") {
			break
		}
		line := strings.TrimSpace(value)
		if strings.HasPrefix(line, "[") {
			readModel = strings.HasPrefix(line, "[profiles.") && strings.Count(line, ".") == 1 && strings.HasSuffix(line, "]")
			if strings.HasPrefix(line, "[mcp_servers.") && strings.HasSuffix(line, "]") {
				name := strings.TrimSuffix(strings.TrimPrefix(line, "[mcp_servers."), "]")
				if !strings.Contains(name, ".") || strings.HasPrefix(name, "\"") || strings.HasPrefix(name, "'") {
					mcps.add(name, false)
				}
			}
		} else if key, v, ok := strings.Cut(line, "="); ok && readModel && strings.TrimSpace(key) == "model" {
			models.add(v, true)
		}
	}
}

// Only the literal block forms of the two known DeepSeek Harness plugins.
func harnessIDs(text string, models, mcps displayIDs) {
	base := -1
	plugin := ""
	var config, providers, items bool
	for _, raw := range strings.Split(text, "\n") {
		line, _, _ := strings.Cut(raw, "#")
		item := strings.TrimSpace(line)
		if item == "" {
			continue
		}
		n := len(line) - len(strings.TrimLeft(line, " "))
		if n <= base {
			base = -1
		}
		key, v, _ := strings.Cut(item, ":")
		value := strings.Trim(strings.TrimSpace(v), "\"'")
		if key == "- id" && n <= 4 {
			base = n
			plugin = ""
			if value == "llm-pi-ai" {
				plugin = "models"
			}
			config, providers, items = false, false, false
			continue
		}
		if base < 0 {
			continue
		}
		level := n - base
		if level == 2 {
			config = item == "config:"
			if key == "name" && value == "@deepseek-ai/dsh-mcp-client" {
				plugin = "mcp"
			}
		}
		if !config {
			continue
		}
		if plugin == "mcp" && level == 4 && key == "serverName" {
			mcps.add(value, false)
		}
		if plugin != "models" {
			continue
		}
		if level <= 4 {
			providers = level == 4 && item == "providers:"
		}
		if items && (level == 8 || level == 10) && key == "- id" {
			models.add(value, true)
		} else if level <= 8 {
			items = providers && level == 8 && item == "models:"
		}
	}
}
