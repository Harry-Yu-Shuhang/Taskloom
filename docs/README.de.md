<p align="center"><img src="images/cover.jpg" width="100%" alt="Taskloom"></p>

<p align="center"><strong>Eine Aufgabe mit eigenen Anweisungen für jeden KI-Client.</strong></p>

<p align="center"><a href="https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest"><b>Herunterladen</b></a> &nbsp; · &nbsp; <a href="cli.md">CLI-Anleitung</a> &nbsp; · &nbsp; <a href="../THIRD_PARTY_NOTICES.md">Quellen und Lizenzen</a> &nbsp; · &nbsp; <a href="../LICENSE">MIT</a></p>

<p align="center"><a href="../README.md">English</a> · <a href="../README.zh-CN.md">简体中文</a> · <a href="README.es.md">Español</a> · <a href="README.fr.md">Français</a> · <b>Deutsch</b> · <a href="README.pt.md">Português</a> · <a href="README.ru.md">Русский</a> · <a href="README.ar.md">العربية</a> · <a href="README.ja.md">日本語</a></p>

Taskloom gliedert eine Aufgabe in bearbeitbare Schritte. Kombiniere 8 Vorlagen und 17 integrierte Skills mit eigenen Ordnern, die eine `SKILL.md` enthalten. Die Planung läuft lokal und benötigt keinen API-Schlüssel.

![Der Taskloom-Planer mit den Schritten eines Vergleichs und den ausgewählten Clients](images/desktop.png)

## Taskloom installieren

[Lade die aktuelle Version herunter](https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest) und entpacke das Archiv für dein System. Öffne `Taskloom.app` unter macOS 13 oder neuer, `TaskloomDesktop.exe` unter Windows oder `TaskloomDesktop` unter Linux.

Die Universal-App für macOS ist ad hoc signiert und wurde von Apple nicht notarisiert. Unter Windows und Linux (amd64 oder arm64) öffnet das Startprogramm eine temporäre lokale Seite unter `127.0.0.1` im Browser.

## Drei Notiz-Apps vergleichen

> Vergleiche Obsidian, Joplin und Logseq. Ich suche eine Notiz-App, die auf Mac und Windows offline funktioniert und Markdown exportiert.

1. Öffne **Optionen vergleichen** und wähle Codex aus. Wenn du auch Claude Code nutzt, weise ihm den Schritt **Quellen prüfen** zu.
2. Prüfe in der **Vorschau**, welche symbolischen Links sich ändern würden. Bestätige den Abgleich nur, wenn du diese Änderungen in den Skill-Ordnern der Clients möchtest.
3. Wähle **Ansehen und kopieren** und füge die jeweiligen Anweisungen in den passenden Chat ein. Gib die Quellen an Codex weiter und wähle **Ablauf speichern**, um die Aufteilung später erneut zu nutzen.

Der Abgleich gilt für alle Projekte eines Clients. Beim Wechsel entfernt Taskloom nur selbst erstellte, unveränderte Links. Lass die Quellordner an ihrem Platz. Windows kann eine Berechtigung zum Erstellen symbolischer Links verlangen. Einige Clients laden Skills erst in einer neuen Sitzung.

## CLI

Nimm den Ordner mit `taskloom` oder `taskloom.exe` in den `PATH` auf. Diese Befehle listen Vorlagen auf, planen ein Code-Review und zeigen die vorgesehenen Änderungen für Codex. Die Oberfläche bleibt geschlossen und die Client-Ordner bleiben unverändert.

```sh
taskloom templates --json
taskloom plan --template review --lang de --json
taskloom preview --template review --client codex --json
```
