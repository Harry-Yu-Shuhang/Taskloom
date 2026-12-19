<p align="center"><img src="images/cover.jpg" width="100%" alt="Taskloom"></p>

<p align="center"><strong>Uma tarefa com instruções para cada assistente de IA.</strong></p>

<p align="center"><a href="https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest"><b>Baixar</b></a> &nbsp; · &nbsp; <a href="cli.md">Guia da CLI</a> &nbsp; · &nbsp; <a href="../THIRD_PARTY_NOTICES.md">Fontes e licenças</a> &nbsp; · &nbsp; <a href="../LICENSE">MIT</a></p>

<p align="center"><a href="../README.md">English</a> · <a href="../README.zh-CN.md">简体中文</a> · <a href="README.es.md">Español</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <b>Português</b> · <a href="README.ru.md">Русский</a> · <a href="README.ar.md">العربية</a> · <a href="README.ja.md">日本語</a></p>

O Taskloom divide uma tarefa em etapas editáveis. Combine 8 modelos e 17 habilidades integradas com as suas próprias pastas que contêm um arquivo `SKILL.md`. O planejamento é local e dispensa chave de API.

![Planejador do Taskloom com as etapas de uma comparação e os clientes escolhidos](images/desktop.png)

## Instale o Taskloom

[Baixe a versão mais recente](https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest) e extraia o pacote do seu sistema. Abra `Taskloom.app` no macOS 13 ou posterior, `TaskloomDesktop.exe` no Windows ou `TaskloomDesktop` no Linux.

O aplicativo universal para macOS usa uma assinatura ad hoc e não foi notarizado pela Apple. No Windows e no Linux (amd64 ou arm64), o programa abre uma página local temporária em `127.0.0.1` no navegador.

## Compare três aplicativos de notas

> Compare Obsidian, Joplin e Logseq. Preciso de um aplicativo de notas que funcione offline no Mac e no Windows e exporte para Markdown.

1. Abra **Comparar opções** e selecione o Codex. Se também usa o Claude Code, atribua a ele a etapa **Verificar fontes**.
2. Escolha **Prévia da sincronização**. Confirme apenas se quiser criar os links simbólicos nas pastas de habilidades dos clientes.
3. Em **Ver e copiar**, copie as instruções de cada cliente e cole na conversa correspondente. Passe as fontes ao Codex e use **Salvar fluxo** para repetir a divisão de tarefas.

A sincronização afeta todos os projetos do cliente. Ao trocar de fluxo, o Taskloom só remove os links que criou e que permanecem intactos. Mantenha as pastas de origem. O Windows pode exigir permissão para criar links simbólicos. Alguns clientes carregam as habilidades no início de uma nova sessão.

## CLI

Adicione a pasta de `taskloom` ou `taskloom.exe` ao `PATH`. Estes comandos listam os modelos, geram um plano de revisão de código e mostram as alterações previstas no Codex, sem abrir a interface ou modificar as pastas do cliente.

```sh
taskloom templates --json
taskloom plan --template review --lang pt --json
taskloom preview --template review --client codex --json
```
