<p align="center"><img src="images/cover.jpg" width="100%" alt="Taskloom"></p>

<p align="center"><strong>Одна задача и отдельные инструкции для каждого ИИ-ассистента.</strong></p>

<p align="center"><a href="https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest"><b>Скачать</b></a> &nbsp; · &nbsp; <a href="cli.md">Справка по CLI</a> &nbsp; · &nbsp; <a href="../THIRD_PARTY_NOTICES.md">Источники и лицензии</a> &nbsp; · &nbsp; <a href="../LICENSE">MIT</a></p>

<p align="center"><a href="../README.md">English</a> · <a href="../README.zh-CN.md">简体中文</a> · <a href="README.es.md">Español</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.pt.md">Português</a> · <b>Русский</b> · <a href="README.ar.md">العربية</a> · <a href="README.ja.md">日本語</a></p>

Taskloom разбивает задачу на этапы, которые можно редактировать. Используйте 8 шаблонов и 17 встроенных навыков вместе со своими папками с файлом `SKILL.md`. План составляется локально, ключ API не нужен.

![Планировщик Taskloom с этапами сравнения и выбранными клиентами](images/desktop.png)

## Установка

[Скачайте последнюю версию](https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest) и распакуйте архив для своей системы. Откройте `Taskloom.app` на macOS 13 и новее, `TaskloomDesktop.exe` на Windows или `TaskloomDesktop` на Linux.

Универсальное приложение для macOS подписано в режиме ad hoc и не прошло нотариальную проверку Apple. На Windows и Linux (amd64 или arm64) программа открывает в браузере временную локальную страницу по адресу `127.0.0.1`.

## Сравните три приложения для заметок

> Сравни Obsidian, Joplin и Logseq. Мне нужно приложение для заметок, которое работает без интернета на Mac и Windows и экспортирует данные в Markdown.

1. Откройте шаблон **Сравнение вариантов** и выберите Codex. Если вы также используете Claude Code, поручите ему этап **Проверить источники**.
2. Нажмите **Проверить изменения**. Подтвердите синхронизацию, если хотите создать символические ссылки в папках навыков клиентов.
3. В окне **Просмотр и копирование** скопируйте инструкции для каждого клиента и вставьте их в соответствующий чат. Передайте источники в Codex. Нажмите **Сохранить процесс**, чтобы использовать ту же схему в следующий раз.

Синхронизация затрагивает все проекты клиента. При смене процесса Taskloom удаляет только те ссылки, которые сам создал и которые с тех пор не изменились. Сохраните исходные папки. В Windows может потребоваться разрешение на создание ссылок. Некоторые клиенты загружают навыки при запуске нового сеанса.

## CLI

Добавьте папку с `taskloom` или `taskloom.exe` в `PATH`. Эти команды выводят список шаблонов, составляют план ревью кода и показывают предстоящие изменения для Codex. Графический интерфейс не открывается, папки клиента остаются без изменений.

```sh
taskloom templates --json
taskloom plan --template review --lang ru --json
taskloom preview --template review --client codex --json
```
