<p align="center"><img src="images/cover.jpg" width="100%" alt="Taskloom"></p>

<p align="center"><strong>ひとつのタスクから、AIクライアントごとの指示書を作成。</strong></p>

<p align="center"><a href="https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest"><b>ダウンロード</b></a> &nbsp; · &nbsp; <a href="cli.md">CLI ガイド</a> &nbsp; · &nbsp; <a href="../THIRD_PARTY_NOTICES.md">出典とライセンス</a> &nbsp; · &nbsp; <a href="../LICENSE">MIT</a></p>

<p align="center"><a href="../README.md">English</a> · <a href="../README.zh-CN.md">简体中文</a> · <a href="README.es.md">Español</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.pt.md">Português</a> · <a href="README.ru.md">Русский</a> · <a href="README.ar.md">العربية</a> · <b>日本語</b></p>

Taskloom はタスクを編集可能なステップに分けます。8 種類のテンプレートと 17 種類の内蔵スキルに、手元の `SKILL.md` を含むスキルフォルダを組み合わせられます。計画はローカルで作成でき、API キーは不要です。

![Taskloom で比較調査のステップと担当クライアントを選ぶ画面](images/desktop.png)

## 起動方法

[最新版](https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest)から環境に合うファイルをダウンロードして展開します。macOS 13 以降では `Taskloom.app`、Windows では `TaskloomDesktop.exe`、Linux では `TaskloomDesktop` を開きます。

macOS 版はユニバーサルアプリで、アドホック署名済みです。Apple の公証は受けていません。Windows と Linux（amd64 または arm64）では、ブラウザに `127.0.0.1` の一時的なローカルページが開きます。

## 3 つのノートアプリを比較する

> Obsidian、Joplin、Logseq を比較してください。Mac と Windows でオフライン利用でき、Markdown に書き出しやすいノートアプリを探しています。

1. 「調査・比較」を開き、対象に Codex を選びます。Claude Code も使う場合は「出典を確認」のステップを任せます。
2. 「同期をプレビュー」で変更内容を確認します。各クライアントのスキルフォルダにシンボリックリンクを作成したい場合のみ、同期を確定します。
3. 「確認してコピー」でクライアント別の指示をコピーし、それぞれのチャットに貼り付けます。集めた出典を Codex に渡し、「フローを保存」で次回も同じ分担を使えるようにします。

同期はそのクライアントの全プロジェクトに影響します。フローを切り替えるときに削除されるのは、Taskloom が作成し、外部で変更されていないリンクだけです。リンク元のフォルダは移動せずに保管してください。Windows ではリンク作成の権限が必要な場合があります。クライアントによっては、新しいセッションでスキルが読み込まれます。

## CLI

`taskloom` または `taskloom.exe` のあるフォルダを `PATH` に追加します。次のコマンドは、テンプレートの一覧表示、コードレビュー計画の作成、Codex への変更のプレビューを順に行います。GUI は起動せず、クライアントのフォルダも変更しません。

```sh
taskloom templates --json
taskloom plan --template review --lang ja --json
taskloom preview --template review --client codex --json
```
