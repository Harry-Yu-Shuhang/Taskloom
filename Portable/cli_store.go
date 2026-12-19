package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// cliStore never saves a GUI draft. Resolve the home directory like Swift's
// resolvingSymlinksInPath before constructing absolute skill link targets.
func cliStore() (*store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(home) || !filepath.IsAbs(base) {
		return nil, errors.New("expected absolute home and configuration paths")
	}
	if real, err := filepath.EvalSymlinks(home); err == nil {
		if rel, err := filepath.Rel(home, base); err == nil && filepath.IsLocal(rel) {
			base = filepath.Join(real, rel)
		}
		home = real
	}
	storage := filepath.Join(base, "Taskloom")
	builtins := filepath.Join(storage, "Builtins", version, "skills")
	for _, path := range []string{storage, filepath.Dir(filepath.Dir(builtins)), filepath.Dir(builtins), builtins} {
		if !absent(path) && !isRealDir(path) {
			return nil, errors.New("invalid application directory: " + path)
		}
	}
	return newStore(home, storage, builtins), nil
}

// On first use, read commands can scan embedded files without populating the
// persistent cache. Existing installs must keep their real paths so aliases
// and Swift's ownership records continue to resolve.
func (s *store) cliReadCache() (func(), error) {
	if !absent(s.roots[0].path) {
		return nil, nil
	}
	tmp, err := os.MkdirTemp("", "taskloom-catalog-")
	if err != nil {
		return nil, err
	}
	cleanup := func() { os.RemoveAll(tmp) }
	base, err := installSkills(tmp)
	if err != nil {
		cleanup()
		return nil, err
	}
	s.roots[0].path = base
	return cleanup, nil
}

func (c *cliCatalog) listSkills(s *store) []map[string]any {
	out := []map[string]any{}
	all := s.catalog()
	for _, name := range storeKeys(all) {
		copies := all[name]
		sources := []string{}
		for _, copy := range copies {
			sources = append(sources, copy.client)
		}
		label, desc := name, copies[0].description
		if copies[0].client == "builtin" {
			if pair, ok := c.Locales[c.lang].Skills[name]; ok {
				label, desc = pair[0], pair[1]
			}
		}
		out = append(out, map[string]any{"name": name, "label": label, "description": desc,
			"sources": sources, "conflict": hasConflict(copies)})
	}
	return out
}

func cliClients(s *store) ([]map[string]any, error) {
	scan, err := s.scan()
	if err != nil {
		return nil, err
	}
	clients := scan["clients"].([]map[string]any)
	inventory := scan["inventory"].(map[string]any)
	for _, client := range clients {
		id := client["id"].(string)
		if id == "qoder-cn" {
			client["label"] = "Qoder CN"
		}
		for key, value := range inventory[id].(map[string]any) {
			client[key] = value
		}
	}
	return clients, nil
}

func (c *cliCatalog) localError(err error) error {
	if err == nil || c.lang == "zh" {
		return err
	}
	msg := err.Error()
	switch {
	case errors.Is(err, errSyncBusy):
		return errors.New(c.label("syncBusy"))
	case strings.HasPrefix(msg, "无法撤销"):
		return errors.New(c.label("undoSync") + " · " + c.label("linkError"))
	case strings.Contains(msg, "开发者模式"):
		return errors.New(c.label("windowsLink"))
	case strings.HasPrefix(msg, "同步中断"):
		return errors.New(c.label("partial") + " · " + c.label("error"))
	case strings.Contains(msg, "工作区"), strings.HasPrefix(msg, "无法读取"):
		return errors.New(c.label("error"))
	case strings.Contains(msg, "链接"), strings.Contains(msg, "技能"), strings.Contains(msg, "目标目录"), strings.Contains(msg, "来源已变化"):
		return errors.New(c.label("linkError"))
	}
	return err
}

func (c *cliCatalog) localWarnings(warnings []string) {
	if c.lang == "zh" {
		return
	}
	for i, warning := range warnings {
		key, prefix := "linkError", ""
		switch {
		case strings.HasPrefix(warning, "未发现客户端"):
			key = "newFolder"
		case strings.HasPrefix(warning, "原链接"):
			key = "linkChanged"
		case strings.HasPrefix(warning, "Windows"):
			key = "windowsLink"
		default:
			name, detail, _ := strings.Cut(warning, " ")
			prefix = name + " · "
			if strings.HasPrefix(detail, "有不同版本") {
				key = "existing"
			}
		}
		if message := c.label(key); message != "" {
			warnings[i] = prefix + message
		}
	}
}

func (c *cliCatalog) localCommand(cmd, id string, t cliTemplate) (any, error) {
	s, err := cliStore()
	if err != nil {
		return nil, err
	}
	if cmd == "clients" {
		return cliClients(s)
	}
	if cmd == "skills" || cmd == "preview" {
		cleanup, err := s.cliReadCache()
		if err != nil {
			return nil, err
		}
		if cleanup != nil {
			defer cleanup()
		}
	}
	if cmd == "skills" {
		return c.listSkills(s), nil
	}

	body := map[string]any{"client": id, "names": t.skills()}
	client, err := s.client(body)
	if err != nil {
		return nil, errors.New("--client · taskloom clients")
	}
	if err := client.check(true); err != nil {
		return nil, err
	}
	if cmd == "undo" {
		if _, err := s.handle("undo", body); err != nil {
			return nil, err
		}
		return map[string]any{"client": id, "undone": true}, nil
	}
	if cmd == "apply" {
		if _, err := installSkills(s.storage); err != nil {
			return nil, err
		}
	}
	// The store consumes one preview, then compares against a fresh disk scan
	// immediately before applying. No plan or permission travels through stdin.
	result, err := s.handle("preview", body)
	if err != nil {
		return nil, err
	}
	diff := result.(map[string]any)
	diff["client"], diff["template"] = id, t.ID
	// Do not mutate the store's pending snapshot.
	warnings := append([]string{}, diff["warnings"].([]string)...)
	c.localWarnings(warnings)
	diff["warnings"] = warnings
	if len(diff["blocked"].([]string)) > 0 {
		return diff, errors.New(c.label("linkError"))
	}
	if cmd == "apply" {
		if _, err := s.handle("apply", body); err != nil {
			return nil, err
		}
	}
	return diff, nil
}
