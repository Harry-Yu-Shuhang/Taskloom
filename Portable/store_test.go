package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

type testFixture struct {
	*testing.T
	s                       *store
	home, storage, builtins string
}

func fixtureStore(t *testing.T) *testFixture {
	root := t.TempDir()
	f := &testFixture{T: t, home: filepath.Join(root, "home"), storage: filepath.Join(root, "storage"), builtins: filepath.Join(root, "builtin")}
	f.must(os.Mkdir(f.home, 0700))
	f.s = newStore(f.home, f.storage, f.builtins)
	return f
}

func (f *testFixture) must(err error) {
	f.Helper()
	if err != nil {
		f.Fatal(err)
	}
}
func (f *testFixture) file(path, text string) {
	f.Helper()
	if !filepath.IsAbs(path) {
		path = filepath.Join(f.home, path)
	}
	f.must(os.MkdirAll(filepath.Dir(path), 0700))
	f.must(os.WriteFile(path, []byte(text), 0600))
}

func (f *testFixture) link(src, dst string) {
	f.Helper()
	err := os.Symlink(src, dst)
	if err != nil && runtime.GOOS == "windows" {
		f.Skip("Windows symlink permission needed", err)
	}
	f.must(err)
}
func (f *testFixture) run(op, id string, names ...string) map[string]any {
	f.Helper()
	value, err := f.s.handle(op, map[string]any{"client": id, "names": append([]string{}, names...)})
	f.must(err)
	row, _ := value.(map[string]any)
	return row
}
func (f *testFixture) reject(op, id string, names ...string) {
	f.Helper()
	_, err := f.s.handle(op, map[string]any{"client": id, "names": append([]string{}, names...)})
	if err == nil {
		f.Fatalf("unexpected success %s %s %v", op, id, names)
	}
}
func (f *testFixture) client(id string) map[string]any {
	f.Helper()
	for _, client := range f.run("scan", "")["clients"].([]map[string]any) {
		if client["id"] == id {
			return client
		}
	}
	f.Fatalf("missing client %s", id)
	return nil
}

func TestPortableCatalog(t *testing.T) {
	f := fixtureStore(t)
	builtin := filepath.Join(f.builtins, "research")
	f.file(filepath.Join(builtin, "SKILL.md"), "---\ndescription: >-\n  team\n  report\n---")
	f.file(".codex/skills/research/SKILL.md", "personal")
	f.file(".agents/skills/write/SKILL.md", "shared")
	f.file(".claude/skills/write/SKILL.md", "shared")
	f.file(".codex/skills/.hidden/SKILL.md", "hidden")
	snap := f.run("start", "")
	raw, err := json.Marshal(snap)
	f.must(err)
	if strings.Contains(string(raw), "null") || len(snap["clients"].([]map[string]any)) != 9 {
		t.Fatal(string(raw))
	}
	all := snap["skills"].([]map[string]any)
	if len(all) != 2 || all[0]["conflict"] != true || all[0]["description"] != "team report" || all[1]["conflict"] != false {
		t.Fatal(all)
	}
	if !reflect.DeepEqual(all[0]["sources"], []string{"builtin", "codex"}) {
		t.Fatal(all)
	}
	if !reflect.DeepEqual(f.run("preview", "dsh", "research", "none")["blocked"], []string{"none", "research"}) {
		t.Fatal("conflicts not blocked")
	}
	f.reject("apply", "dsh", "research", "none")
	if !reflect.DeepEqual(f.run("preview", "codex", "research")["keep"], []string{"research"}) {
		t.Fatal("did not keep user copy")
	}
	f.reject("preview", "builtin", "write")
	f.reject("preview", "shared", "write")
	f.reject("preview", "../other", "write")
	for _, name := range []string{"", "../p", "ab/c", "a\\b", "C:x", ".dot", "..", "x.", "x\x00x"} {
		f.reject("preview", "dsh", name)
	}
	if _, err := f.s.revealPath(map[string]any{"skill": "..", "client": "codex"}); err == nil {
		t.Fatal("unsafe reveal")
	}
	p, err := f.s.revealPath(map[string]any{"skill": "research"})
	f.must(err)
	if p != builtin {
		t.Error(p)
	}
	if !absent(f.storage) || !absent(filepath.Join(f.home, ".dsh")) {
		t.Fatal("preview mutated disk")
	}
	state := map[string]any{"draft": map[string]any{"title": "sample"}}
	_, err = f.s.handle("save", map[string]any{"state": state})
	f.must(err)
	f.s = newStore(f.home, f.storage, f.builtins)
	if !reflect.DeepEqual(f.run("start", "")["state"], state) {
		t.Fatal("lost draft")
	}
}

func TestPortableSyncAndUndo(t *testing.T) {
	f := fixtureStore(t)
	f.file(".agents/skills/brief/SKILL.md", "brief")
	f.file(filepath.Join(f.builtins, "report", "SKILL.md"), "report")
	f.file(".dsh/skills/mine/SKILL.md", "private")
	f.reject("apply", "dsh", "brief")
	f.run("preview", "dsh", "brief")
	f.file(".agents/skills/brief/SKILL.md", "revised")
	f.reject("apply", "dsh", "brief")
	f.run("preview", "dsh", "brief")
	f.reject("apply", "dsh", "report")
	for _, id := range []string{"codex", "dsh"} {
		f.run("preview", id, "brief", "report")
	}
	for _, id := range []string{"codex", "dsh"} {
		f.run("apply", id, "brief", "report")
		if !reflect.DeepEqual(f.client(id)["managed"], []string{"brief", "report"}) {
			t.Fatal(f.client(id))
		}
	}
	f.run("undo", "codex")
	if !reflect.DeepEqual(f.client("dsh")["installed"], []string{"brief", "mine", "report"}) {
		t.Fatal("dangling aliases")
	}
	f.run("preview", "dsh", "brief")
	f.run("apply", "dsh", "brief")
	f.s = newStore(f.home, f.storage, f.builtins)
	f.run("undo", "dsh")
	f.reject("undo", "dsh")
	f.run("preview", "dsh")
	f.run("apply", "dsh")
	if !reflect.DeepEqual(f.client("dsh")["installed"], []string{"mine"}) {
		t.Fatal("lost original")
	}
	f.run("undo", "dsh")
	if !reflect.DeepEqual(f.client("dsh")["managed"], []string{"brief", "report"}) {
		t.Fatal("undo")
	}
}

func TestPortableOwnership(t *testing.T) {
	f := fixtureStore(t)
	f.file(".agents/skills/brief/SKILL.md", "brief")
	f.file(".dsh/skills/occupied", "reserved")
	f.file(".agents/skills/occupied/SKILL.md", "write")
	f.file("foreign/SKILL.md", "private")
	path := func(name string) string { return filepath.Join(f.home, name) }
	f.link(path("foreign"), path(".dsh/skills/forbidden"))
	f.link(path("foreign"), path(".cursor"))
	f.link(path("missing"), path(".dsh/skills/dangling"))
	f.file(".agents/skills/dangling/SKILL.md", "write")
	f.reject("preview", "cursor", "brief")
	p := f.run("preview", "dsh", "occupied", "forbidden", "dangling")
	if len(p["blocked"].([]string)) != 3 {
		t.Fatal(p)
	}
	f.run("preview", "dsh", "brief")
	f.run("apply", "dsh", "brief")
	f.run("preview", "dsh")
	item := path(".dsh/skills/brief")
	f.must(os.Rename(item, path("detached")))
	f.link(path(".agents/skills/brief"), item)
	f.reject("apply", "dsh")
	f.reject("undo", "dsh")
	f.run("preview", "dsh")
	f.run("apply", "dsh")
	if absent(item) {
		t.Fatal("removed someone else's link")
	}
	f.run("preview", "qoder", "brief")
	f.link(path("foreign"), path(".qoder"))
	f.reject("apply", "qoder", "brief")
	if !absent(path("foreign/skills")) {
		t.Fatal("redirected write")
	}
}

func TestPortableIdentifiers(t *testing.T) {
	f := fixtureStore(t)
	f.file(".codex/config.toml", "model='fast'\n[profiles.demo]\nmodel=\"review\"\n[mcp_servers.repo]\ncommand='not-exposed'\n[mcp_servers.repo.env]\nmodel='not-exposed'")
	f.file(".gemini/settings.json", `{"model":{"name":"flash"},"mcpServers":{"git":{},"sk-hidden":{}}}`)
	f.file(".workbuddy/models.json", `{"models":[{"id":"local:pro","apiKey":"not-exposed"}]}`)
	f.file(".dsh/profiles/desktop/cordis.patch.yml", "- id: llm-pi-ai\n  config:\n    providers:\n      default:\n        models:\n          - id: example-model\n")
	inv := f.run("start", "")["inventory"]
	data, err := json.Marshal(inv)
	f.must(err)
	for _, v := range []string{"review", "fast", "flash", "git", "local:pro", "example-model"} {
		if !strings.Contains(string(data), v) {
			t.Errorf("%s missing: %s", v, data)
		}
	}
	if strings.Contains(string(data), "not-exposed") || strings.Contains(string(data), "hidden") {
		t.Fatal(string(data))
	}
}

func TestPortableSharedHistoryAndLock(t *testing.T) {
	f := fixtureStore(t)
	f.file(".agents/skills/write/SKILL.md", "shared")
	f.must(os.Mkdir(f.storage, 0700))
	lock := filepath.Join(f.storage, "sync.lock")
	record := filepath.Join(f.storage, "SkillLinks", "codex.json")
	f.run("preview", "codex", "write")
	unlock, err := lockSyncFile(lock)
	f.must(err)
	func() {
		defer unlock()
		f.reject("apply", "codex", "write")
		if !absent(filepath.Join(f.home, ".codex")) || !absent(record) {
			t.Fatal("a locked apply made changes")
		}
	}()
	f.run("preview", "codex", "write")
	stale := f.s.pending["codex"]
	client, err := f.s.client(map[string]any{"client": "codex"})
	f.must(err)
	f.run("apply", "codex", "write")
	data, err := os.ReadFile(record)
	f.must(err)
	var fields map[string]json.RawMessage
	f.must(json.Unmarshal(data, &fields))
	if string(fields["previous"]) != "{}" || len(fields["links"]) == 0 {
		t.Fatalf("a first install needs an explicit empty previous set: %s", data)
	}
	other := newStore(f.home, f.storage, f.builtins)
	if err = other.commit(client, stale, false); err == nil {
		t.Fatal("an outdated plan was committed")
	}
	unlock, err = lockSyncFile(lock)
	f.must(err)
	func() {
		defer unlock()
		f.reject("undo", "codex")
	}()
	f.s = other
	f.run("undo", "codex")
	data, err = os.ReadFile(record)
	f.must(err)
	fields = nil
	f.must(json.Unmarshal(data, &fields))
	if string(fields["links"]) != "{}" || string(fields["previous"]) != "null" {
		t.Fatalf("undo must clear previous: %s", data)
	}
	f.file(record, `{"links":{}}`) // Swift omits previous when no undo is available.
	f.reject("undo", "codex")
	f.run("scan", "")
	for _, invalid := range []string{`{}`, `{"links":null}`, `null`} {
		f.file(record, invalid)
		f.reject("preview", "codex", "write")
	}
}

func TestPortableRejectsRedirectedRecords(t *testing.T) {
	for _, name := range []string{"storage", "SkillLinks", "sync.lock"} {
		t.Run(name, func(t *testing.T) {
			f := fixtureStore(t)
			f.file(".agents/skills/write/SKILL.md", "content")
			target := filepath.Join(f.home, "foreign")
			f.must(os.Mkdir(target, 0700))
			f.run("preview", "codex", "write")
			at := f.storage
			if name != "storage" {
				f.must(os.Mkdir(f.storage, 0700))
				at = filepath.Join(f.storage, name)
			}
			if name == "sync.lock" {
				target = filepath.Join(target, "lock")
				f.file(target, "safe")
			}
			f.link(target, at)
			f.reject("apply", "codex", "write")
			if !absent(filepath.Join(f.home, ".codex")) {
				t.Fatal("a rejected operation wrote to the client folder")
			}
			if name == "sync.lock" {
				got, err := os.ReadFile(target)
				f.must(err)
				if string(got) != "safe" {
					t.Fatal("changed a redirected lock file")
				}
			} else {
				list, err := os.ReadDir(target)
				f.must(err)
				if len(list) != 0 {
					t.Fatal("changed a redirected storage directory")
				}
			}
		})
	}
}

func TestPortableMacAliases(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS Foundation paths")
	}
	f := fixtureStore(t)
	f.file(".agents/skills/write/SKILL.md", "shared")
	f.file(filepath.Join(f.builtins, "report", "SKILL.md"), "report")
	home, err := filepath.EvalSymlinks(f.home)
	f.must(err)
	builtins, err := filepath.EvalSymlinks(f.builtins)
	f.must(err)
	f.s = newStore(home, f.storage, builtins)
	f.run("preview", "codex", "report", "write")
	f.run("apply", "codex", "report", "write")
	for _, name := range []string{"report", "write"} {
		link, err := os.Readlink(filepath.Join(home, ".codex", "skills", name))
		f.must(err)
		if strings.HasPrefix(link, "/private/var/") || strings.HasPrefix(link, "/private/tmp/") {
			t.Fatalf("target would differ from Foundation URL: %s", link)
		}
	}
	f.s = newStore(f.home, f.storage, f.builtins)
	f.run("preview", "codex")
	f.run("apply", "codex")
	f.run("undo", "codex")
	if !reflect.DeepEqual(f.client("codex")["managed"], []string{"report", "write"}) {
		t.Fatal("mismatched history after resolving macOS system aliases")
	}
}
