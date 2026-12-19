package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func cliHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("LC_ALL", "zh_CN.UTF-8")
	return home
}

// Use the real parser and output encoder for every invocation. A new process
// has no pending preview, draft or handles from the previous command.
func cliJSON(t *testing.T, success bool, stdin string, args ...string) map[string]any {
	t.Helper()
	var out, errout bytes.Buffer
	status := cliMain(append(args, "--json"), strings.NewReader(stdin), &out, &errout)
	var doc map[string]any
	if (status == 0) != success || errout.Len() != 0 || json.Unmarshal(out.Bytes(), &doc) != nil ||
		doc["ok"] != success || (!success && doc["error"] == nil) {
		t.Fatalf("%v exited %d: %.500s %.500s", args, status, out.String(), errout.String())
	}
	return doc
}

func TestCLIPlanAndLocales(t *testing.T) {
	home := cliHome(t)
	for _, lang := range []string{"en", "zh", "ja", "fr", "de", "ru", "es", "ar", "pt"} {
		items := cliJSON(t, true, "", "templates", "--lang", lang)["result"].([]any)
		if len(items) != 8 {
			t.Fatalf("%s: %d templates", lang, len(items))
		}
		for _, item := range items {
			template := item.(map[string]any)
			doc := cliJSON(t, true, template["prompt"].(string), "plan", "--task", "-", "--lang", lang)
			if doc["result"].(map[string]any)["template"] != template["id"] {
				t.Fatalf("%s: failed to match example for %s", lang, template["id"])
			}
		}
		plan := cliJSON(t, true, "", "--lang", lang, "plan", "--template", "review")["result"].(map[string]any)
		if plan["template"] != "review" || len(plan["skills"].([]any)) != 3 || len(plan["stages"].([]any)) != 3 ||
			!strings.Contains(plan["brief"].(string), plan["task"].(string)) {
			t.Fatal(plan)
		}
	}
	doc := cliJSON(t, true, "审查代码\n保留原文件\n", "plan", "--task", "-", "--lang", "zh-CN")
	plan := doc["result"].(map[string]any)
	if plan["template"] != "review" || plan["task"] != "审查代码\n保留原文件" {
		t.Fatal(plan)
	}
	if runtime.GOOS != "windows" && cliJSON(t, true, "", "help")["lang"] != "zh" {
		t.Error("locale detection")
	}
	for _, stdin := range []string{"", " \n", "\xff", "a\x00b", strings.Repeat("a", (1<<20)+1)} {
		cliJSON(t, false, stdin, "plan", "--template", "review", "--task", "-")
	}
	cliJSON(t, false, "", "plan", "--task", "zzz", "--lang", "en")
	cliJSON(t, true, "", "--version")
	var out, errout bytes.Buffer
	if cliMain(nil, nil, &out, &errout) != 0 || !strings.Contains(out.String(), "taskloom preview") {
		t.Fatal(out.String(), errout.String())
	}
	if entries, err := os.ReadDir(home); err != nil || len(entries) > 0 {
		t.Fatal(entries, err)
	}
}

func TestCLIReadOnly(t *testing.T) {
	home := cliHome(t)
	for _, args := range [][]string{
		{"invalid"}, {"templates", "--lang", "xx"}, {"plan", "--template", "unknown"},
		{"apply", "--client", "codex", "--template", "review"}, {"undo", "--client", "codex"},
		{"apply", "--client", "../other", "--template", "review", "--yes"},
		{"apply", "--client", "codex", "--template", "review", "--yes=false"},
		{"apply", "--client", "codex", "--template", "review", "--client", "dsh", "--yes"},
		{"apply", "--client", "codex", "--task", "-", "--yes"},
		{"undo", "--yes"}, {"preview", "--client", "codex", "--template", "review", "--yes"},
	} {
		cliJSON(t, false, "--yes", args...)
	}
	skills := cliJSON(t, true, "", "skills", "--lang", "ja")["result"].([]any)
	clients := cliJSON(t, true, "", "clients")["result"].([]any)
	preview := cliJSON(t, true, "", "preview", "--client", "codex", "--template", "review")["result"].(map[string]any)
	if len(skills) != 17 || len(clients) != 9 || len(preview["add"].([]any)) != 3 {
		t.Fatal(preview, len(skills), len(clients))
	}
	if entries, err := os.ReadDir(home); err != nil || len(entries) > 0 {
		t.Fatal(entries, err)
	}
}

func TestCLIConflict(t *testing.T) {
	home := cliHome(t)
	root := filepath.Join(home, ".codex", "skills")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "tl-change-review")
	if err := os.WriteFile(path, []byte("reserved"), 0600); err != nil {
		t.Fatal(err)
	}
	cliJSON(t, false, "", "apply", "--client", "codex", "--template", "review", "--yes")
	if contents, err := os.ReadFile(path); err != nil || string(contents) != "reserved" || !absent(filepath.Join(root, "tl-regression")) {
		t.Fatal("overwrote or partially synchronized a blocked target")
	}
}

func TestCLISyncAndUndo(t *testing.T) {
	home := cliHome(t)
	if runtime.GOOS == "windows" {
		tmp := t.TempDir()
		if err := os.Symlink(home, filepath.Join(tmp, "probe")); err != nil {
			t.Skip("Windows symlink permission required")
		}
	}
	s, err := cliStore()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(home, ".codex", "skills")
	originals := []string{
		filepath.Join(root, "tl-regression", "SKILL.md"),
		filepath.Join(home, ".codex", "config.toml"),
		filepath.Join(s.storage, "workspace.json"),
	}
	for _, path := range originals {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("unchanged"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	apply := func(template string) {
		cliJSON(t, true, "", "apply", "--client", "codex", "--template", template, "--yes", "--lang", "en")
	}
	apply("review")
	diff := cliJSON(t, true, "", "preview", "--client", "codex", "--template", "review")["result"].(map[string]any)
	if len(diff["keep"].([]any)) != 3 || len(diff["add"].([]any)) != 0 {
		t.Fatal(diff)
	}
	apply("debug")
	apply("debug") // a no-op must leave the previous undo record intact
	cliJSON(t, true, "", "undo", "--client", "codex", "--yes")
	cliJSON(t, false, "", "undo", "--client", "codex", "--yes")
	if _, err := os.Readlink(filepath.Join(root, "tl-change-review")); err != nil || !absent(filepath.Join(root, "tl-reproduce")) {
		t.Fatal("failed to restore review", err)
	}
	for _, path := range originals {
		if data, err := os.ReadFile(path); err != nil || string(data) != "unchanged" {
			t.Fatal(path, err)
		}
	}
}
