# Taskloom CLI

[English](#quick-start) · [简体中文](#中文速查)

## Quick start

Extract the release archive. Run `./taskloom` on macOS or Linux, or `.\taskloom.exe` from PowerShell. The examples below assume the executable is on your `PATH`. The CLI runs locally without a desktop session, browser, HTTP listener or API key.

```sh
taskloom help
taskloom version
taskloom templates
taskloom skills
taskloom clients
taskloom plan --template review --task "Review the checkout changes for duplicate orders."
```

The last command prints instructions to paste into an AI client. Taskloom does not execute the task or send the brief. Omitting `--task` uses the template's example.

### Scripts and agents

```sh
# Read a multiline brief from stdin. Save the structured plan.
taskloom plan --template review --task - --lang en --json < task.txt > plan.json

# Match a template using local keywords in the selected language.
printf '%s\n' 'Review the changes to the checkout flow.' | taskloom plan --task - --lang en

# Inspect the skill changes for a single client.
taskloom preview --template review --client codex --json
```

Only `--task -` reads stdin. Provide up to 1 MiB of nonempty UTF-8 text without NUL bytes. A tie or a missing keyword match requires an explicit template. Prefer a fixed template ID for reproducible automation. Avoid pasting secrets into task text. It appears in the output and inline arguments can appear in shell history.

### Sync and undo

Check the preview's `add`, `keep`, `remove`, `blocked` and `warnings` before making changes. **Sync affects all projects using that client.** The next command may unlink previously managed skills outside the selected template. It leaves your original skills, model settings, credentials, MCP configuration and saved workflows alone.

```sh
taskloom apply --template review --client codex --yes
```

Each invocation scans again. An earlier preview does not reserve the destination. The apply command computes a fresh preview and verifies it again before writing. It can create a missing client skills folder. It does not install the client. A conflicting source or occupied target can block the sync. Existing target skills are kept. Windows may require Developer Mode or symbolic link privileges. Some clients need a fresh session.

To undo the most recent change for that client, including one made in the desktop app, run the following command.

```sh
taskloom undo --client codex --yes
```

Undo requires intact managed links and available source folders. A no-op sync preserves the previous undo record. Both modifying commands require `--yes` on the command line. Stdin cannot authorize changes.

## Reference

| Command | JSON `result` |
| --- | --- |
| `templates` | Array with IDs, localized titles, sample prompts, keywords, stages and source licenses |
| `skills` | Array with names, labels, descriptions, sources and conflict flags |
| `clients` | Array with IDs, paths, folder detection, installed and managed skills, undo availability and discovered model and MCP identifiers |
| `plan` | Object with `template`, `title`, `task`, `stages`, deduplicated `skills` and a copyable `brief` |
| `preview`, `apply` | Object with `template`, `client`, `add`, `keep`, `remove`, `blocked` and `warnings` |
| `undo` | Object with `client` and `undone` |
| `help`, `version` | String |

Use `--json` for a single JSON object on stdout. A successful call has `ok`, `command`, `lang` and `result`. Errors have `ok: false` and `error`. Blocked syncs can also include a diff under `result`. Check the exit code before using the result. Without JSON, diagnostics go to stderr.

```json
{"ok":true,"command":"version","lang":"en","result":"0.2.0"}
```

| Exit code | Meaning |
| --- | --- |
| 0 | Success |
| 1 | Task, matching, conflict, filesystem or undo error |
| 2 | Invalid arguments, missing confirmation or unsupported language |

- `--lang` defaults to `auto`. It uses the system locale and falls back to English. Supported codes are `en`, `zh`, `es`, `fr`, `de`, `pt`, `ru`, `ar`, `ja`. Regional tags such as `pt-BR` also work.
- Template IDs are `research`, `document`, `meeting`, `data`, `plan`, `feature`, `debug`, `review`.
- Client IDs are `codex`, `claude`, `gemini`, `cursor`, `dsh`, `qoder`, `qoder-cn`, `workbuddy`, `workbuddy-ai`. Shared and built-in folders are read-only sources. Detection means a client folder exists. It does not test authentication or connectivity.

### Storage

The CLI shares the desktop app's `Builtins/<version>/skills` cache and `SkillLinks/<client>.json` history. The first read-only scan can expand bundled skills into a temporary directory, removed on exit. A confirmed apply installs the persistent cache. The CLI never saves a desktop draft.

| System | Taskloom directory |
| --- | --- |
| macOS | `~/Library/Application Support/Taskloom` |
| Linux | `$XDG_CONFIG_HOME/Taskloom` or `~/.config/Taskloom` |
| Windows | `%APPDATA%\Taskloom` |

## 中文速查

解压后，在 macOS 或 Linux 上运行 `./taskloom`，Windows PowerShell 中运行 `.\taskloom.exe`。以下示例假设命令已加入 `PATH`。CLI 可独立离线运行。生成的任务指令由你粘贴给客户端，Taskloom 不会自动发送。

```sh
taskloom templates --lang zh
taskloom skills
taskloom clients
taskloom plan --template review --lang zh --task "审查订单提交逻辑，重点检查重复下单。"
taskloom plan --task - --lang zh --json < task.txt
taskloom preview --template review --client codex --json
```

`--task -` 从标准输入读取不超过 1 MiB 的 UTF-8 文本。未指定 `--template` 时按所选语言的关键词匹配，遇到并列或未命中时需明确指定模板。只指定模板时使用示例任务。脚本可读取 JSON 的 `result.brief` 和 `result.skills`。退出码 0 表示成功，1 表示执行失败，2 表示参数、确认或语言有误。

**同步会影响该客户端的所有项目。** 先核对预览中的新增、保留、移除、冲突和警告。确认后，运行 `taskloom apply --template review --client codex --yes`。命令会重新扫描，并按当前模板切换由 Taskloom 托管的软链接，保留原有技能、模型配置、密钥、MCP 设置和桌面端草稿。Windows 可能需要开发者模式或创建符号链接的权限。

在托管链接和来源完好的情况下，可运行 `taskloom undo --client codex --yes` 撤销这个客户端最近一次同步。命令行与桌面端共用同一份撤销记录。标准输入中的文本不能代替确认参数。
