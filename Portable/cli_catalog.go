package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

type cliStage struct {
	Title     string   `json:"title"`
	Role      string   `json:"role"`
	Goal      string   `json:"goal"`
	Skills    []string `json:"skills"`
	ModelHint string   `json:"modelHint"`
}

type cliTemplate struct {
	ID       string            `json:"id"`
	Title    string            `json:"title"`
	Subtitle string            `json:"subtitle"`
	Prompt   string            `json:"prompt"`
	Keywords []string          `json:"keywords"`
	Stages   []cliStage        `json:"stages"`
	Source   map[string]string `json:"source"`
}

type cliLocale struct {
	Templates map[string][]json.RawMessage
	Skills    map[string][2]string
}

type cliCatalog struct {
	Templates []cliTemplate
	Locales   map[string]cliLocale
	UI        map[string]map[string]string
	lang      string
}

func languageCode(input string) string {
	if i := strings.IndexAny(input, "-_.@"); i >= 0 {
		input = input[:i]
	}
	return strings.ToLower(input)
}

func loadCLICatalog(language string) (*cliCatalog, error) {
	raw, err := resources.ReadFile("bundle/Web/catalog.json")
	if err != nil {
		return nil, err
	}
	var cat cliCatalog
	if err := json.Unmarshal(raw, &cat); err != nil {
		return nil, err
	}
	cat.lang = languageCode(language)
	if language == "auto" {
		cat.lang = "en"
		for _, lang := range systemLanguages() {
			if code := languageCode(lang); cat.UI[code] != nil {
				cat.lang = code
				break
			}
		}
	}
	if cat.UI[cat.lang] == nil {
		return nil, fmt.Errorf("--lang auto|%s", strings.Join(storeKeys(cat.UI), "|"))
	}
	// The compact translation tuples are shared with the desktop renderer.
	for i := range cat.Templates {
		t := &cat.Templates[i]
		row := cat.Locales[cat.lang].Templates[t.ID]
		var stages [][3]string
		values := []any{&t.Title, &t.Subtitle, &t.Prompt, &t.Keywords, &stages}
		if len(row) != len(values) {
			return nil, fmt.Errorf("invalid catalog entry %s", t.ID)
		}
		for j, dst := range values {
			if err := json.Unmarshal(row[j], dst); err != nil {
				return nil, err
			}
		}
		if len(stages) != len(t.Stages) {
			return nil, fmt.Errorf("invalid stages for %s", t.ID)
		}
		for j, fields := range stages {
			s := &t.Stages[j]
			s.Title, s.Role, s.Goal = fields[0], fields[1], fields[2]
		}
	}
	return &cat, nil
}

func (c *cliCatalog) label(key string) string {
	if s := c.UI[c.lang][key]; s != "" {
		return s
	}
	return c.UI["en"][key]
}

// Auto-selection is only for a read-only plan. A sync always needs an explicit ID.
func (c *cliCatalog) choose(id, task string) (cliTemplate, error) {
	var match cliTemplate
	score := 0
	task = strings.ToLower(task)
	for _, t := range c.Templates {
		if id != "" {
			if t.ID == id {
				return t, nil
			}
			continue
		}
		// Catalog examples and titles are unambiguous, including inflected
		// phrases that do not contain any one of the short keywords verbatim.
		if strings.EqualFold(task, t.Prompt) || strings.EqualFold(task, t.Title) {
			return t, nil
		}
		total := 0
		for _, kw := range t.Keywords {
			if strings.Contains(task, strings.ToLower(kw)) {
				total += utf8.RuneCountInString(kw)
			}
		}
		if total > score {
			score, match = total, t
		} else if total == score {
			match = cliTemplate{}
		}
	}
	if match.ID == "" {
		return cliTemplate{}, errors.New(c.label("noMatch") + " · --template " + c.templateIDs())
	}
	return match, nil
}

func (c *cliCatalog) templateIDs() string {
	ids := []string{}
	for _, t := range c.Templates {
		ids = append(ids, t.ID)
	}
	return strings.Join(ids, "|")
}

func (t cliTemplate) skills() []string {
	names := []string{}
	for _, stage := range t.Stages {
		for _, name := range stage.Skills {
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

func (c *cliCatalog) plan(t cliTemplate, task string) map[string]any {
	if task == "" {
		task = t.Prompt
	}
	lines := []string{c.label("briefGoal"), task, "", c.label("briefPlan")}
	for i, stage := range t.Stages {
		heading := strings.ReplaceAll(c.label("stage"), "{0}", fmt.Sprint(i+1))
		lines = append(lines, "", heading+" · "+stage.Title+" ("+stage.Role+")", stage.Goal,
			c.label("briefSkills")+" · "+strings.Join(stage.Skills, ", "))
	}
	lines = append(lines, "", c.label("briefEnd"))
	return map[string]any{"template": t.ID, "title": t.Title, "task": task, "skills": t.skills(),
		"stages": t.Stages, "brief": strings.Join(lines, "\n")}
}
