package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type cliOptions struct {
	command, lang, template, client, task string
	json, yes, hasTask                    bool
}

func (o *cliOptions) parse(args []string) error {
	fs := flag.NewFlagSet("taskloom", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.lang, "lang", "auto", "")
	// Two different destinations in one argv must never silently pick the last one.
	oneValue := func(key string, dst *string) {
		fs.Func(key, "", func(value string) error {
			if *dst != "" {
				return errors.New("provide one value")
			}
			*dst = value
			return nil
		})
	}
	oneValue("template", &o.template)
	oneValue("client", &o.client)
	fs.StringVar(&o.task, "task", "", "")
	fs.BoolVar(&o.json, "json", false, "")
	fs.BoolVar(&o.yes, "yes", false, "")
	var help, showVersion bool
	fs.BoolVar(&help, "help", false, "")
	fs.BoolVar(&help, "h", false, "")
	fs.BoolVar(&showVersion, "version", false, "")
	fs.BoolVar(&showVersion, "v", false, "")

	// Accept global options on either side of the verb.
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		o.command = fs.Arg(0)
		if err := fs.Parse(fs.Args()[1:]); err != nil {
			return err
		}
		if fs.NArg() != 0 {
			return errors.New("unexpected argument · taskloom help")
		}
	}
	if showVersion {
		o.command = "version"
	}
	if o.command == "" || help {
		o.command = "help"
	}
	if o.command == "help" || o.command == "version" {
		return nil
	}

	allowed := []string{"json", "lang"}
	switch o.command {
	case "templates", "skills", "clients":
	case "plan":
		allowed = append(allowed, "template", "task")
	case "preview":
		allowed = append(allowed, "template", "client")
	case "apply":
		allowed = append(allowed, "template", "client", "yes")
	case "undo":
		allowed = append(allowed, "client", "yes")
	default:
		return errors.New("unknown command · taskloom help")
	}
	var err error
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "task" {
			o.hasTask = true
		}
		if !slices.Contains(allowed, f.Name) {
			err = fmt.Errorf("%s · unexpected --%s", o.command, f.Name)
		}
	})
	if err != nil {
		return err
	}
	if slices.Contains(allowed, "template") && o.template == "" && !o.hasTask {
		return errors.New("--template · taskloom templates")
	}
	if slices.Contains(allowed, "client") && o.client == "" {
		return errors.New("--client · taskloom clients")
	}
	if slices.Contains(allowed, "yes") && !o.yes {
		return fmt.Errorf("%s requires --yes", o.command)
	}
	return nil
}

func (c *cliCatalog) help() string {
	return fmt.Sprintf(`Taskloom %s · %s

taskloom templates                    %s
taskloom skills                       %s
taskloom clients                      %s
taskloom plan --template review [--task TEXT]   %s
taskloom plan --task -                 UTF-8 stdin
taskloom preview --template review --client codex
taskloom apply --template review --client codex --yes
taskloom undo --client codex --yes

--template %s
--lang auto|%s
--json    stdout
--yes     apply, undo

%s
taskloom help | taskloom version`, version, c.label("local"), c.label("presets"), c.label("library"),
		c.label("clients"), c.label("brief"), c.templateIDs(), strings.Join(storeKeys(c.UI), "|"), c.label("syncHelp"))
}

func (o cliOptions) execute(c *cliCatalog, stdin io.Reader) (any, error) {
	switch o.command {
	case "help":
		return c.help(), nil
	case "version":
		return version, nil
	case "templates":
		return c.Templates, nil
	case "plan":
		const limit = 1 << 20
		if o.task == "-" {
			data, err := io.ReadAll(io.LimitReader(stdin, limit+1))
			if err != nil {
				return nil, err
			}
			o.task = string(data)
		}
		if !utf8.ValidString(o.task) || strings.IndexByte(o.task, 0) >= 0 || len(o.task) > limit {
			return nil, errors.New("--task · UTF-8 · 1 MiB maximum")
		}
		o.task = strings.TrimSpace(o.task)
		if o.hasTask && o.task == "" {
			return nil, errors.New(c.label("emptyPrompt"))
		}
		t, err := c.choose(o.template, o.task)
		if err != nil {
			return nil, err
		}
		return c.plan(t, o.task), nil
	}
	var t cliTemplate
	if o.template != "" {
		var err error
		t, err = c.choose(o.template, "")
		if err != nil {
			return nil, err
		}
	}
	result, err := c.localCommand(o.command, o.client, t)
	return result, c.localError(err)
}

// Keep untrusted skill names, metadata and task text from issuing terminal escapes.
func terminalText(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, text)
}

func (c *cliCatalog) format(cmd string, result any) string {
	var lines []string
	switch cmd {
	case "help":
		return result.(string)
	case "version":
		return "Taskloom " + version
	case "templates":
		for _, t := range c.Templates {
			lines = append(lines, t.ID+"\t"+t.Title+" · "+t.Subtitle)
		}
	case "skills", "clients":
		for _, v := range result.([]map[string]any) {
			if cmd == "skills" {
				label := v["label"].(string)
				if v["conflict"].(bool) {
					label += " · " + c.label("conflict")
				}
				lines = append(lines, fmt.Sprintf("%s\t%s [%s] %s", v["name"], label, strings.Join(v["sources"].([]string), ", "), v["description"]))
			} else {
				state := c.label("absent")
				if v["detected"].(bool) {
					state = c.label("detected")
				}
				lines = append(lines, fmt.Sprintf("%s\t%s · %s · %s", v["id"], v["label"], state, v["path"]))
				for _, key := range []string{"models", "mcps"} {
					if list := v[key].([]string); len(list) > 0 {
						lines = append(lines, "  "+key+" · "+strings.Join(list, ", "))
					}
				}
			}
		}
	case "plan":
		return result.(map[string]any)["brief"].(string)
	case "undo":
		return c.label("undoNotice") + " · " + result.(map[string]any)["client"].(string)
	case "preview", "apply":
		v := result.(map[string]any)
		lines = append(lines, fmt.Sprintf("%s · %s · %s", cmd, v["client"], v["template"]))
		for _, key := range []string{"add", "keep", "remove", "blocked"} {
			if names := v[key].([]string); len(names) > 0 {
				lines = append(lines, c.label(key)+"\t"+strings.Join(names, ", "))
			}
		}
		lines = append(lines, v["warnings"].([]string)...)
	}
	return strings.Join(lines, "\n")
}

func runCLI(args []string) int { return cliMain(args, os.Stdin, os.Stdout, os.Stderr) }

func cliMain(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var o cliOptions
	code := 2
	err := o.parse(args)
	if err != nil && slices.Contains(args, "--json") {
		o.json = true
	}
	var c *cliCatalog
	var result any
	if err == nil {
		c, err = loadCLICatalog(o.lang)
	}
	if err == nil {
		o.lang = c.lang
		code = 1
		result, err = o.execute(c, stdin)
	}
	if err == nil {
		code = 0
	}
	if o.json {
		doc := map[string]any{"ok": err == nil, "command": o.command, "lang": o.lang}
		if result != nil {
			doc["result"] = result
		}
		if err != nil {
			doc["error"] = err.Error()
		}
		if json.NewEncoder(stdout).Encode(doc) != nil {
			return 1
		}
	} else {
		if err != nil {
			fmt.Fprintln(stderr, "Taskloom ·", terminalText(err.Error()))
		}
		if result != nil {
			if _, err := fmt.Fprintln(stdout, terminalText(c.format(o.command, result))); err != nil {
				return 1
			}
		}
	}
	return code
}
