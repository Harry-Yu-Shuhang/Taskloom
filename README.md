<p align="center"><img src="docs/images/cover.jpg" width="100%" alt="Taskloom"></p>

<p align="center"><strong>One task, a brief for each AI client.</strong></p>

<p align="center"><a href="https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest"><b>Download</b></a> &nbsp; · &nbsp; <a href="https://harry-yu-shuhang.github.io/Taskloom/">Illustrated tutorial</a> &nbsp; · &nbsp; <a href="docs/cli.md">CLI guide</a> &nbsp; · &nbsp; <a href="THIRD_PARTY_NOTICES.md">Sources & licenses</a> &nbsp; · &nbsp; <a href="LICENSE">MIT</a></p>

<p align="center"><b>English</b> · <a href="README.zh-CN.md">简体中文</a> · <a href="docs/README.es.md">Español</a> · <a href="docs/README.fr.md">Français</a> · <a href="docs/README.de.md">Deutsch</a> · <a href="docs/README.pt.md">Português</a> · <a href="docs/README.ru.md">Русский</a> · <a href="docs/README.ar.md">العربية</a> · <a href="docs/README.ja.md">日本語</a></p>

Taskloom turns a task into editable stages. Pick the skills each stage needs, assign a client, then copy its instructions into the conversation. Save the workflow to reuse those choices next time.

![Taskloom planner with a comparison task, its stages and target clients](docs/images/desktop.png)

## Try a comparison

[Follow the Codex and Claude Code walkthrough](https://harry-yu-shuhang.github.io/Taskloom/) for screenshots, prompts and CLI examples, or [share a workflow idea](https://github.com/Harry-Yu-Shuhang/Taskloom/discussions/1).

> Compare Obsidian, Joplin and Logseq. I need a notes app that works offline on Mac and Windows and exports to Markdown.

1. Open **Compare options**. It breaks the decision into four stages — set criteria, check sources, compare options and recommend.
2. Select **Codex** as the target. If you also use **Claude Code**, assign just **Check sources** to it. Stages without an assignment go to every selected target.
3. Choose **Preview sync** to inspect the skill links. Confirm only the changes you want. You can skip sync and use the instructions alone.
4. Open **View & copy**. Paste each brief into its client and pass the sources back to Codex for the comparison. Choose **Save workflow** to keep the setup.

The other seven templates cover proposals, meeting notes, data analysis, project planning, feature development, troubleshooting and code review. Mix the 17 built-in skills with your own `SKILL.md` folders.

## Get Taskloom

[Download the latest release](https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest) and extract the archive for your machine. Choose **Taskloom** for the desktop app with the CLI, or **taskloom-cli** for the headless tool alone. File checksums are in `SHA256SUMS`.

| Platform | Desktop | CLI |
| --- | --- | --- |
| macOS 13+ · Apple silicon and Intel | `Taskloom.app` | `taskloom` |
| Windows · amd64 or arm64 | `TaskloomDesktop.exe` | `taskloom.exe` |
| Linux · amd64 or arm64 | `TaskloomDesktop` | `taskloom` |

The macOS app uses Swift and WebKit. It has an ad hoc signature and has not been notarized by Apple. On Windows and Linux, the Go launcher serves the app temporarily on `127.0.0.1` and opens Edge, Chrome, Chromium or your default browser.

## Use the CLI from an agent or script

With the CLI on your `PATH`, list the templates, generate a review plan and preview its links for Codex. These commands leave client folders unchanged and require no desktop session.

```sh
taskloom templates --json
taskloom plan --template review --lang en --json
taskloom preview --template review --client codex --json
```

The plan starts with the template’s example task. Add `--task "Review cache invalidation after sign-out"` to replace it, or use `--task -` to read from stdin. A script can read the instructions from `result.brief` and the skill names from `result.skills`.

See the [CLI guide](docs/cli.md) for JSON output, applying changes and undoing a sync.

## Language

Taskloom follows your system language and falls back to English. Choose a language in the sidebar to override it, or use `--lang` for one CLI command. The interface, templates, built-in skill descriptions and briefs are available in all nine languages listed above. Your own text stays as written.

## What changes on disk?

**Planning stays local.** Taskloom matches tasks using local rules. It can read model and MCP server names from some client settings to include in a brief. It leaves API keys, models and MCP settings alone. The desktop app auto-saves drafts in plain text in the local `workspace.json`. Keep secrets out of task text. You decide what to send to each client.

**Sync works across projects.** Taskloom creates symbolic links in a client's user-level skills folder. Switching workflows can unlink skills from the previous selection. It only removes unchanged links it created and preserves existing skills. Keep the source folders in place. Windows may require Developer Mode or permission to create symbolic links.

**Compatibility depends on the client.** Taskloom looks for the following folder conventions. Detection only tells you which folders exist. Some clients need a new session to load skills.

| Client | User-level folder |
| --- | --- |
| Codex | `~/.codex/skills` |
| Claude Code | `~/.claude/skills` |
| Gemini CLI | `~/.gemini/skills` |
| Cursor | `~/.cursor/skills` |
| DeepSeek Harness | `~/.dsh/skills` |
| Qoder | `~/.qoder/skills` · `~/.qoder-cn/skills` |
| WorkBuddy | `~/.workbuddy/skills` · `~/.workbuddy-ai/skills` |

Taskloom also reads `~/.agents/skills` as a shared source. In **Clients**, use **Undo sync** to reverse a client's latest sync while its managed links and sources are intact.

## Build from source

For the CLI, install Node.js 20+ and Go 1.23+. Run from the repository root.

```sh
node Scripts/prepare.mjs Portable/bundle
go build -o taskloom ./Portable
./taskloom templates --json
```

For desktop builds and tests, use macOS with the Xcode Command Line Tools and Swift installed alongside Node.js and Go.

```sh
Scripts/build.sh    # Build the macOS app
Scripts/test.sh     # Run the test suites
Scripts/package.sh  # Package all three desktop platforms and their CLIs
```

## Share a workflow

[Suggest a template](https://github.com/Harry-Yu-Shuhang/Taskloom/issues/new?template=workflow.md) with a sample task, the handoff between clients and a definition of done. Use made-up examples and omit private configuration.

Taskloom v0.2.0 is available under the [MIT license](LICENSE). See [template sources and licenses](THIRD_PARTY_NOTICES.md) for the open-source workflows that informed the catalog.
