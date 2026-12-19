<p align="center"><img src="docs/images/cover.jpg" width="100%" alt="Taskloom"></p>

<p align="center"><strong>把一件任务拆成几步，给每个 AI 客户端配好技能和指令。</strong></p>

<p align="center"><a href="https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest"><b>下载桌面版与命令行</b></a> &nbsp; · &nbsp; <a href="docs/cli.md">命令行指南</a> &nbsp; · &nbsp; <a href="THIRD_PARTY_NOTICES.md">模板来源与许可</a> &nbsp; · &nbsp; <a href="LICENSE">MIT</a></p>

<p align="center"><a href="README.md">English</a> · <b>简体中文</b> · <a href="docs/README.es.md">Español</a> · <a href="docs/README.fr.md">Français</a> · <a href="docs/README.de.md">Deutsch</a> · <a href="docs/README.pt.md">Português</a> · <a href="docs/README.ru.md">Русский</a> · <a href="docs/README.ar.md">العربية</a> · <a href="docs/README.ja.md">日本語</a></p>

Taskloom 把任务拆成可编辑的阶段。你可以给每一步选技能、分配客户端，再把各自的指令复制到对话里。把组合保存下来，下次换个题目就能复用。

![Taskloom 任务编排界面，展示调研对比的阶段、技能和目标客户端](docs/images/desktop-zh.png)

## 试一次工具选型

> 对比 Obsidian、Joplin 和 Logseq，帮我挑一款能在 Mac 和 Windows 上离线使用、方便导出 Markdown 的笔记工具。

1. 打开「调研对比」，查看明确标准、查证资料、横向比较、给出建议这四步。
2. 勾选 Codex 作为目标客户端。如果也用 Claude Code，可以单独把「查证资料」指派给它。没有单独指派的阶段会交给所有勾选的目标。
3. 点「预览同步」，核对哪些技能会新增、保留或移除链接。确认后才会改动客户端目录。只想用指令时，可以跳过同步。
4. 点「查看并复制指令」，把每份指令粘贴到对应客户端。等 Claude Code 查好资料，再把来源交给 Codex 做比较。点「保存组合」可保留这套分工。

内置 8 个模板，另有方案撰写、会议纪要、数据分析、项目规划、功能开发、故障排查和代码审查。17 个内置技能可以和你本机的 `SKILL.md` 技能一起使用。

## 下载安装

[下载最新版本](https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest)，选择与系统、处理器匹配的压缩包。**Taskloom** 包含桌面应用和命令行，**taskloom-cli** 仅含独立命令行。可用 `SHA256SUMS` 核对文件。

| 平台 | 桌面应用 | 命令行 |
| --- | --- | --- |
| macOS 13 及以上 · Apple 芯片与 Intel 通用 | `Taskloom.app` | `taskloom` |
| Windows · amd64 或 arm64 | `TaskloomDesktop.exe` | `taskloom.exe` |
| Linux · amd64 或 arm64 | `TaskloomDesktop` | `taskloom` |

macOS 应用采用 Swift 和 WebKit，使用 ad hoc 签名，未经 Apple 公证。Windows 和 Linux 版由 Go 启动器在本机 `127.0.0.1` 临时提供界面，通过 Edge、Chrome、Chromium 或默认浏览器打开。

默认跟随系统语言，未匹配时使用英文。侧栏可以切换九种语言，界面、模板、内置技能说明和任务指令都会切换，你自己填写的内容会保留。桌面端会将草稿自动保存到本机的 `workspace.json` 明文文件，请勿在任务里填写密钥。

## 让 Agent 或脚本调用

把命令行工具所在目录加入 `PATH` 后，运行下面三条命令，依次列出模板、生成中文代码审查计划、预览 Codex 的技能链接变化。全程无需打开桌面应用，也不会改动客户端目录。

```sh
taskloom templates --json
taskloom plan --template review --lang zh --json
taskloom preview --template review --client codex --json
```

上面的计划使用模板自带的示例任务。给 `plan` 加上 `--task "审查退出登录后缓存是否正确失效"` 就能换成自己的任务，也可以用 `--task -` 从标准输入读取。脚本可直接取 `result.brief` 中的任务指令和 `result.skills` 中的技能名称。

JSON 输出、确认同步和撤销的方法见[命令行指南](docs/cli.md)。

## 本机会发生哪些变化？

**任务编排在本机完成。** Taskloom 按本地规则匹配技能，可以从部分客户端配置中读取模型和 MCP 服务名称，作为指令中的建议。它不会改写 API Key、模型或 MCP 配置。任务指令由你自行发给客户端。

**同步会影响同一客户端下的其他项目。** Taskloom 在用户级技能目录中创建符号链接。换组合时，旧组合中不再需要的链接可能被移除。它只移除自己创建且仍未被外部改动的链接，保留已有技能。请保留源目录。Windows 上可能需要开启开发者模式或具备创建符号链接的权限。

**客户端兼容性取决于版本和配置。** Taskloom 按下表查找常见目录。检测到目录仅表示该路径存在，技能能否加载以客户端为准。部分客户端需要新开会话。

| 客户端 | 用户级目录 |
| --- | --- |
| Codex | `~/.codex/skills` |
| Claude Code | `~/.claude/skills` |
| Gemini CLI | `~/.gemini/skills` |
| Cursor | `~/.cursor/skills` |
| DeepSeek Harness | `~/.dsh/skills` |
| Qoder | `~/.qoder/skills` · `~/.qoder-cn/skills` |
| WorkBuddy | `~/.workbuddy/skills` · `~/.workbuddy-ai/skills` |

共享目录 `~/.agents/skills` 只用作技能来源。托管链接与源文件完好时，可以在「客户端」页点「撤销同步」，逐个恢复各客户端最近一次同步前的状态。

## 从源码构建

只编译命令行工具需要 Node.js 20 及以上版本和 Go 1.23 及以上版本。在仓库根目录执行以下命令。

```sh
node Scripts/prepare.mjs Portable/bundle
go build -o taskloom ./Portable
./taskloom templates --json
```

构建桌面应用和运行完整测试时，请在 macOS 上额外安装 Xcode 命令行工具和 Swift。

```sh
Scripts/build.sh    # 构建 macOS 应用
Scripts/test.sh     # 运行测试
Scripts/package.sh  # 打包三个桌面系统的应用和命令行工具
```

Taskloom v0.2.0 采用 [MIT 许可证](LICENSE)。模板参考的开源工作流、具体版本与授权见[第三方来源说明](THIRD_PARTY_NOTICES.md)。

## 推荐模板

欢迎[提交模板建议](https://github.com/Harry-Yu-Shuhang/Taskloom/issues/new?template=workflow.md)，写一个示例任务、客户端各自负责的步骤和验收方式。请使用虚构示例，省略私人配置。
