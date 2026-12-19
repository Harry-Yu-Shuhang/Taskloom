<p align="center"><img src="images/cover.jpg" width="100%" alt="Taskloom"></p>

<p align="center"><strong>Une tâche, des consignes pour chaque assistant IA.</strong></p>

<p align="center"><a href="https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest"><b>Télécharger</b></a> &nbsp; · &nbsp; <a href="cli.md">Guide en ligne de commande</a> &nbsp; · &nbsp; <a href="../THIRD_PARTY_NOTICES.md">Sources et licences</a> &nbsp; · &nbsp; <a href="../LICENSE">MIT</a></p>

<p align="center"><a href="../README.md">English</a> · <a href="../README.zh-CN.md">简体中文</a> · <a href="README.es.md">Español</a> · <b>Français</b> · <a href="README.de.md">Deutsch</a> · <a href="README.pt.md">Português</a> · <a href="README.ru.md">Русский</a> · <a href="README.ar.md">العربية</a> · <a href="README.ja.md">日本語</a></p>

Taskloom décompose une tâche en étapes modifiables. Vous pouvez associer les 8 modèles et les 17 compétences intégrées à vos propres dossiers contenant un fichier `SKILL.md`. La préparation se fait sur votre ordinateur, sans clé API.

![Planification d’une comparaison dans Taskloom avec les étapes et les clients choisis](images/desktop.png)

## Installer Taskloom

[Téléchargez la dernière version](https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest) et décompressez l’archive de votre plateforme. Lancez `Taskloom.app` sous macOS 13 ou version ultérieure, `TaskloomDesktop.exe` sous Windows ou `TaskloomDesktop` sous Linux.

L’application universelle pour macOS porte une signature ad hoc et n’a pas été notariée par Apple. Sous Windows et Linux (amd64 ou arm64), le lanceur ouvre dans le navigateur une page locale temporaire sur `127.0.0.1`.

## Comparer trois applications de prise de notes

> Compare Obsidian, Joplin et Logseq. Je cherche une application de notes qui fonctionne hors ligne sur Mac et Windows et permet un export en Markdown.

1. Ouvrez **Comparer des options** et sélectionnez Codex. Si vous utilisez aussi Claude Code, confiez-lui l’étape **Vérifier les sources**.
2. Sélectionnez **Aperçu des changements**. Confirmez si vous souhaitez créer les liens symboliques dans les dossiers de compétences des clients.
3. Dans **Voir et copier**, copiez les consignes de chaque client et collez-les dans sa conversation. Transmettez les sources à Codex, puis choisissez **Enregistrer le flux** pour réutiliser cette répartition.

La synchronisation concerne tous les projets du client. Quand vous changez de flux, Taskloom ne retire que les liens qu’il a créés et qui sont restés intacts. Gardez les dossiers sources. Sous Windows, la création de liens peut exiger une autorisation. Certains clients chargent les compétences au début d’une nouvelle session.

## CLI

Ajoutez le dossier de `taskloom` ou `taskloom.exe` au `PATH`. Ces commandes affichent les modèles, préparent une revue de code et donnent un aperçu des changements pour Codex, sans lancer l’interface ni modifier les dossiers du client.

```sh
taskloom templates --json
taskloom plan --template review --lang fr --json
taskloom preview --template review --client codex --json
```
