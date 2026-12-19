package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// The renderer only sends a target ID and skill directory names. Paths and
// ownership records are derived from disk, never accepted from an HTTP body.
type store struct {
	mu      sync.Mutex
	storage string
	roots   []skillRoot
	pending map[string]syncPlan
}

type skillRoot struct {
	id, label, path string
	readOnly        bool
}

type sourceSkill struct {
	client, path, description string
	digest                    [32]byte
}

type managedLink struct {
	Target   string `json:"target"`
	Identity string `json:"identity"`
}
type linkHistory struct {
	Links map[string]managedLink `json:"links"`
	// nil means no undo, an empty object means restore an empty set.
	Previous map[string]string `json:"previous"`
}

type syncPlan struct {
	history                   linkHistory
	before                    map[string]managedLink
	add, keep                 map[string]sourceSkill
	remove, blocked, warnings []string
}

// Foundation's resolvingSymlinksInPath uses the short spelling for these
// macOS system aliases. Match it for link targets and persisted undo paths.
func sharedPath(path string) string {
	path = filepath.Clean(path)
	if runtime.GOOS == "darwin" {
		for _, alias := range []string{"/var", "/tmp", "/etc"} {
			if strings.HasPrefix(path, "/private"+alias+"/") {
				if target, err := os.Readlink(alias); err == nil && target == "private"+alias {
					return strings.TrimPrefix(path, "/private")
				}
			}
		}
	}
	return path
}

func newStore(home, storage, builtins string) *store {
	if real, err := filepath.EvalSymlinks(home); err == nil {
		home = real
	}
	home = sharedPath(home)
	s := &store{storage: filepath.Clean(storage), pending: make(map[string]syncPlan)}
	if filepath.IsAbs(builtins) {
		s.roots = append(s.roots, skillRoot{"builtin", "内置技能", sharedPath(builtins), true})
	}
	for _, row := range [][2]string{
		{"codex", "Codex"}, {"shared", "共享目录"}, {"claude", "Claude Code"},
		{"gemini", "Gemini CLI"}, {"cursor", "Cursor"}, {"dsh", "DeepSeek Harness"},
		{"qoder", "Qoder"}, {"qoder-cn", "Qoder CN"},
		{"workbuddy", "WorkBuddy"}, {"workbuddy-ai", "WorkBuddy AI"},
	} {
		id := row[0]
		dir := "." + id
		if id == "shared" {
			dir = ".agents"
		}
		s.roots = append(s.roots, skillRoot{id, row[1], filepath.Join(home, dir, "skills"), id == "shared"})
	}
	return s
}

func (s *store) client(body map[string]any) (skillRoot, error) {
	id, _ := body["client"].(string)
	for _, c := range s.roots {
		if !c.readOnly && id == c.id {
			return c, nil
		}
	}
	return skillRoot{}, errors.New("无法识别目标客户端")
}

func validSkill(name string) bool {
	return utf8.ValidString(name) && len(name) <= 255 && filepath.IsLocal(name) &&
		!strings.HasPrefix(name, ".") && !strings.HasSuffix(name, ".") && strings.TrimSpace(name) == name &&
		!strings.ContainsAny(name, "/\\:*?\"<>|") && strings.IndexFunc(name, unicode.IsControl) < 0
}

func isRealDir(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.IsDir() && fi.Mode()&os.ModeSymlink == 0
}

func absent(path string) bool {
	_, err := os.Lstat(path)
	return errors.Is(err, os.ErrNotExist)
}

func (c skillRoot) check(allowMissing bool) error {
	for _, d := range []string{filepath.Dir(c.path), c.path} {
		if !filepath.IsAbs(d) || !(isRealDir(d) || (allowMissing && absent(d))) {
			return fmt.Errorf("目录不可用或为链接，未写入 %s", d)
		}
	}
	return nil
}

// Reject symlinked files, devices and oversized inputs. The limit also
// applies if a file grows between Lstat and Read.
func readLocalFile(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("文件不是普通文件或超出大小限制")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if int64(len(data)) > limit {
		return nil, errors.New("文件过大")
	}
	return data, err
}

func skillDescription(data []byte) string {
	lines := strings.Split(string(data[:min(len(data), 32768)]), "\n")
	trim := strings.TrimSpace
	front := trim(lines[0]) == "---"
	for i, line := range lines {
		value := trim(line)
		if front {
			if i == 0 {
				continue
			}
			if value == "---" {
				break
			}
			if !strings.HasPrefix(line, "description:") {
				continue
			}
			value = trim(strings.TrimPrefix(line, "description:"))
			switch value {
			case "", ">", ">+", ">-", "|", "|-", "|+":
				var parts []string
				for _, next := range lines[i+1:] {
					if trim(next) != "" && next[0] != ' ' && next[0] != '\t' {
						break
					}
					if trim(next) != "" {
						parts = append(parts, trim(next))
					}
				}
				value = strings.Join(parts, " ")
			}
			value = strings.Trim(value, "\"'")
		} else if value == "" || strings.HasPrefix(value, "#") {
			continue
		}
		r := []rune(value)
		return string(r[:min(len(r), 900)])
	}
	return ""
}

// Follow a skill symlink only if each hop is under a recognized root. No
// arbitrary directory traversal and no implicit access to network shares.
func (s *store) readSkill(path string) (sourceSkill, bool) {
	for hop := 0; hop < 10; hop++ {
		allowed := false
		for _, root := range s.roots {
			rel, err := filepath.Rel(root.path, path)
			if err != nil || rel == "." || !filepath.IsLocal(rel) || root.check(false) != nil {
				continue
			}
			if !validSkill(filepath.Base(path)) {
				return sourceSkill{}, false
			}
			// Require ordinary folders between the root and the skill.
			for dir := filepath.Dir(rel); dir != "."; dir = filepath.Dir(dir) {
				if !isRealDir(filepath.Join(root.path, dir)) {
					return sourceSkill{}, false
				}
			}
			allowed = true
			break
		}
		if !allowed {
			break
		}
		info, err := os.Lstat(path)
		if err != nil {
			break
		}
		if info.Mode()&os.ModeSymlink != 0 {
			dest, err := os.Readlink(path)
			if err != nil {
				break
			}
			if !filepath.IsAbs(dest) {
				dest = filepath.Join(filepath.Dir(path), dest)
			}
			path = sharedPath(dest)
			continue
		}
		if !info.IsDir() {
			break
		}
		data, err := readLocalFile(filepath.Join(path, "SKILL.md"), 2<<20)
		if err != nil {
			break
		}
		return sourceSkill{path: path, description: skillDescription(data), digest: sha256.Sum256(data)}, true
	}
	return sourceSkill{}, false
}

func (s *store) catalog() map[string][]sourceSkill {
	found := make(map[string][]sourceSkill)
	for _, c := range s.roots {
		if c.check(false) != nil {
			continue
		}
		entries, err := os.ReadDir(c.path)
		if err != nil {
			continue
		}
		for _, item := range entries {
			name := item.Name()
			if !validSkill(name) {
				continue
			}
			if src, ok := s.readSkill(filepath.Join(c.path, name)); ok {
				src.client = c.id
				found[name] = append(found[name], src)
			}
		}
	}
	return found
}

func hasConflict(copies []sourceSkill) bool {
	return slices.ContainsFunc(copies, func(c sourceSkill) bool { return c.digest != copies[0].digest })
}

func storeKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func (s *store) scan() (map[string]any, error) {
	skills := []map[string]any{}
	clients := []map[string]any{}
	inv := map[string]any{}
	installed := map[string][]string{}
	all := s.catalog()
	for _, name := range storeKeys(all) {
		copies := all[name]
		ids := []string{}
		for _, src := range copies {
			ids = append(ids, src.client)
			installed[src.client] = append(installed[src.client], name)
		}
		skills = append(skills, map[string]any{"name": name, "sources": ids, "path": copies[0].path,
			"description": copies[0].description, "conflict": hasConflict(copies)})
	}
	for _, c := range s.roots {
		if c.readOnly {
			continue
		}
		history, err := s.loadLinks(c)
		if err != nil {
			return nil, err
		}
		own := ownedLinks(c, history)
		_, undo := s.undoPlan(c, history, own)
		clients = append(clients, map[string]any{"id": c.id, "label": c.label, "path": c.path,
			"detected": isRealDir(filepath.Dir(c.path)), "installed": append([]string{}, installed[c.id]...),
			"managed": storeKeys(own), "canUndo": undo})
		inv[c.id] = readInventory(c)
	}
	return map[string]any{"skills": skills, "clients": clients, "inventory": inv}, nil
}

func (s *store) revealPath(body map[string]any) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if name, exists := body["skill"]; exists {
		if key, ok := name.(string); ok && validSkill(key) {
			if copies := s.catalog()[key]; len(copies) > 0 {
				return copies[0].path, nil
			}
		}
	} else if c, err := s.client(body); err == nil && c.check(false) == nil {
		return c.path, nil
	}
	return "", errors.New("未找到可打开的技能目录")
}

const localLimit = 8_000_000

// Validate both the workspace and its optional SkillLinks subdirectory.
// Checking just the leaf would let a symlink redirect both reads and writes.
func (s *store) storageFile(file string, create bool) (string, error) {
	if !filepath.IsAbs(s.storage) || !filepath.IsLocal(file) {
		return "", errors.New("工作区目录无效")
	}
	path := filepath.Join(s.storage, file)
	dirs := []string{s.storage}
	if parent := filepath.Dir(path); parent != s.storage {
		if parent != filepath.Join(s.storage, "SkillLinks") {
			return "", errors.New("工作区子目录无效")
		}
		dirs = append(dirs, parent)
	}
	for _, dir := range dirs {
		if absent(dir) {
			if !create {
				continue
			}
			if err := os.MkdirAll(dir, 0700); err != nil {
				return "", err
			}
		}
		if !isRealDir(dir) {
			return "", errors.New("工作区目录无效")
		}
	}
	return path, nil
}

func (s *store) loadJSON(file string, dest any) error {
	path, err := s.storageFile(file, false)
	if err != nil {
		return err
	}
	raw, err := readLocalFile(path, localLimit)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || json.Unmarshal(raw, dest) != nil {
		return fmt.Errorf("无法读取 %s，请检查备份和文件权限", file)
	}
	return nil
}

func (s *store) saveJSON(file string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil || len(raw) >= localLimit {
		return errors.New("任务数据过大或格式无效")
	}
	path, err := s.storageFile(file, true)
	if err != nil {
		return err
	}
	if fi, e := os.Lstat(path); !errors.Is(e, os.ErrNotExist) && (e != nil || !fi.Mode().IsRegular()) {
		return errors.New("工作区文件不是普通文件")
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".taskloom-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(raw)
	if err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}

func (c skillRoot) recordFile() string {
	return filepath.Join("SkillLinks", c.id+".json")
}

func (s *store) loadLinks(c skillRoot) (linkHistory, error) {
	var h linkHistory
	err := s.loadJSON(c.recordFile(), &h)
	if err == nil && h.Links == nil && !absent(filepath.Join(s.storage, c.recordFile())) {
		return h, errors.New("链接记录无效，已暂停变更")
	}
	return h, err
}

func identify(path string) (managedLink, bool) {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		return managedLink{}, false
	}
	identity, err := linkIdentity(path, info)
	if err != nil {
		return managedLink{}, false
	}
	target, err := os.Readlink(path)
	return managedLink{Target: target, Identity: identity}, err == nil
}

func ownedLinks(c skillRoot, h linkHistory) map[string]managedLink {
	result := map[string]managedLink{}
	if c.check(false) != nil {
		return result
	}
	for name, link := range h.Links {
		if validSkill(name) {
			if current, ok := identify(filepath.Join(c.path, name)); ok && current == link {
				result[name] = current
			}
		}
	}
	return result
}

func initPlan(h linkHistory, own map[string]managedLink) syncPlan {
	return syncPlan{history: h, before: own, add: map[string]sourceSkill{}, keep: map[string]sourceSkill{},
		remove: []string{}, blocked: []string{}, warnings: []string{}}
}

func (s *store) plan(c skillRoot, names []string) (syncPlan, error) {
	if err := c.check(true); err != nil {
		return syncPlan{}, err
	}
	h, err := s.loadLinks(c)
	if err != nil {
		return syncPlan{}, err
	}
	p := initPlan(h, ownedLinks(c, h))
	if absent(filepath.Dir(c.path)) {
		p.warnings = append(p.warnings, "未发现客户端目录，确认后将创建技能目录。")
	}
	if len(p.before) != len(h.Links) {
		p.warnings = append(p.warnings, "原链接已被外部修改，Taskloom 不会删除这些路径。")
	}
	found := s.catalog()
	for _, name := range storeKeys(p.before) {
		if !slices.Contains(names, name) {
			p.remove = append(p.remove, name)
		}
	}
	for _, name := range names {
		copies := found[name]
		idx := slices.IndexFunc(copies, func(src sourceSkill) bool { return src.client == c.id })
		switch {
		case idx >= 0:
			p.keep[name] = copies[idx]
			if hasConflict(copies) {
				p.warnings = append(p.warnings, name+" 有不同版本，保留目标现有版本。")
			}
		case len(copies) == 0:
			p.blocked = append(p.blocked, name)
			p.warnings = append(p.warnings, name+" 未找到可用的本机技能。")
		case hasConflict(copies) || !absent(filepath.Join(c.path, name)):
			p.blocked = append(p.blocked, name)
			p.warnings = append(p.warnings, name+" 存在不同版本或目标被占用，未覆盖。")
		default:
			// Another selected client may have received its link since preview.
			// Compare the original path and content, not the first alias found.
			src := copies[0]
			src.client = ""
			p.add[name] = src
		}
	}
	if runtime.GOOS == "windows" && len(p.add) > 0 {
		p.warnings = append(p.warnings, "Windows 需要创建目录符号链接的权限，通常可通过开发者模式获得。")
	}
	return p, nil
}

func (s *store) undoPlan(c skillRoot, h linkHistory, own map[string]managedLink) (syncPlan, bool) {
	p := initPlan(h, own)
	if h.Previous == nil || !maps.Equal(h.Links, own) || c.check(true) != nil {
		return p, false
	}
	for name := range own {
		if _, ok := h.Previous[name]; !ok {
			p.remove = append(p.remove, name)
		}
	}
	for name, path := range h.Previous {
		if !validSkill(name) || !filepath.IsAbs(path) || path != filepath.Clean(path) {
			return p, false
		}
		if link, ok := own[name]; ok {
			if link.Target != path {
				return p, false
			}
			continue
		}
		src, ok := s.readSkill(path)
		if !ok || src.path != path || !absent(filepath.Join(c.path, name)) {
			return p, false
		}
		p.add[name] = src
	}
	return p, true
}

func (s *store) attach(c skillRoot, name string, src sourceSkill) (managedLink, error) {
	path := filepath.Join(c.path, name)
	if c.check(false) != nil || !validSkill(name) {
		return managedLink{}, errors.New("目标目录不可用")
	}
	if fresh, ok := s.readSkill(src.path); !ok || fresh.path != src.path || fresh.digest != src.digest {
		return managedLink{}, errors.New(name + " 来源已变化，请重新预览")
	}
	if err := os.Symlink(src.path, path); err != nil {
		if runtime.GOOS == "windows" {
			return managedLink{}, fmt.Errorf("无法创建 %s，请检查目标是否占用及 Windows 符号链接权限（开发者模式）：%w", name, err)
		}
		return managedLink{}, err
	}
	link, ok := identify(path)
	if !ok || link.Target != src.path {
		return managedLink{}, errors.New("新链接身份无法确认，请检查 " + path)
	}
	return link, nil
}

func detach(c skillRoot, name string, link managedLink) error {
	if c.check(false) != nil || !validSkill(name) {
		return errors.New("目标目录不可用")
	}
	path := filepath.Join(c.path, name)
	if current, ok := identify(path); !ok || current != link {
		return errors.New(name + " 的链接已变化，操作已停止")
	}
	return os.Remove(path)
}

var errSyncBusy = errors.New("另一个进程正在同步。")

func (s *store) commit(c skillRoot, p syncPlan, undo bool) error {
	if len(p.add) == 0 && len(p.remove) == 0 {
		return nil
	}
	path, err := s.storageFile("sync.lock", true)
	if err != nil {
		return err
	}
	unlock, err := lockSyncFile(path)
	if err != nil {
		if errors.Is(err, errSyncBusy) {
			return errSyncBusy
		}
		return fmt.Errorf("无法锁定工作区，请稍后重试：%w", err)
	}
	defer unlock()
	// Another GUI or CLI process may have committed since our preview.
	h, err := s.loadLinks(c)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(h, p.history) || !maps.Equal(ownedLinks(c, h), p.before) {
		return errors.New("链接记录已变化，请重新预览")
	}
	if _, err := s.storageFile(c.recordFile(), true); err != nil {
		return err
	}
	if err := c.check(true); err != nil {
		return err
	}
	if err := os.MkdirAll(c.path, 0700); err != nil {
		return err
	}
	after := maps.Clone(p.before)
	next := linkHistory{Links: after}
	if !undo {
		next.Previous = map[string]string{}
		for name, link := range p.before {
			next.Previous[name] = link.Target
		}
	}
	// Add first. If a later operation fails, only roll back our own changes.
	perform := func() error {
		for _, name := range storeKeys(p.add) {
			link, err := s.attach(c, name, p.add[name])
			if err != nil {
				return err
			}
			after[name] = link
		}
		for _, name := range p.remove {
			if err := detach(c, name, p.before[name]); err != nil {
				return err
			}
			delete(after, name)
		}
		return s.saveJSON(c.recordFile(), next)
	}
	err = perform()
	if err == nil {
		return nil
	}
	for name, link := range after {
		if _, old := p.before[name]; !old && detach(c, name, link) == nil {
			delete(after, name)
		}
	}
	for name, old := range p.before {
		if _, ok := after[name]; ok {
			continue
		}
		if src, ok := s.readSkill(old.Target); ok && src.path == old.Target {
			if restored, e := s.attach(c, name, src); e == nil {
				after[name] = restored
			}
		}
	}
	if !maps.Equal(after, p.before) {
		state := linkHistory{Links: after, Previous: p.history.Previous}
		if e := s.saveJSON(c.recordFile(), state); e != nil || !maps.EqualFunc(after, p.before, func(a, b managedLink) bool { return a.Target == b.Target }) {
			return fmt.Errorf("同步中断，部分链接或记录未能恢复，请检查 %s：%w", c.path, err)
		}
	}
	return err
}

func requestedNames(body map[string]any) ([]string, error) {
	raw, ok := body["names"].([]any)
	names := []string{}
	if ok {
		for _, item := range raw {
			name, _ := item.(string)
			names = append(names, name)
		}
	} else if list, ok := body["names"].([]string); ok && list != nil {
		names = append(names, list...)
	} else {
		return nil, errors.New("缺少技能列表")
	}
	for _, name := range names {
		if !validSkill(name) {
			return nil, errors.New("技能名称无效")
		}
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}

func (s *store) handle(op string, body map[string]any) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch op {
	case "start", "scan":
		data, err := s.scan()
		if err != nil {
			return nil, err
		}
		if op == "start" {
			var state map[string]any
			if err = s.loadJSON("workspace.json", &state); err != nil {
				return nil, err
			}
			if state != nil {
				data["state"] = state
			}
		}
		return data, nil
	case "save":
		state, ok := body["state"].(map[string]any)
		if !ok || state == nil {
			return nil, errors.New("组合格式无效")
		}
		return true, s.saveJSON("workspace.json", state)
	case "preview", "apply", "undo":
		c, err := s.client(body)
		if err != nil {
			return nil, err
		}
		confirmed, seen := s.pending[c.id]
		delete(s.pending, c.id)
		if op == "undo" {
			h, err := s.loadLinks(c)
			if err != nil {
				return nil, err
			}
			p, ok := s.undoPlan(c, h, ownedLinks(c, h))
			if !ok {
				return nil, errors.New("无法撤销，链接或来源已变化，或没有可恢复的记录")
			}
			return true, s.commit(c, p, true)
		}
		names, err := requestedNames(body)
		if err != nil {
			return nil, err
		}
		p, err := s.plan(c, names)
		if err != nil {
			return nil, err
		}
		if op == "preview" {
			if len(p.blocked) == 0 {
				s.pending[c.id] = p
			}
			return map[string]any{"add": storeKeys(p.add), "remove": p.remove, "keep": storeKeys(p.keep),
				"blocked": p.blocked, "warnings": p.warnings}, nil
		}
		if !seen || !reflect.DeepEqual(confirmed, p) {
			return nil, errors.New("技能或目标目录已变化，请重新预览并确认")
		}
		return true, s.commit(c, p, false)
	default:
		return nil, errors.New("未知操作")
	}
}
