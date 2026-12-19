<p align="center"><img src="images/cover.jpg" width="100%" alt="Taskloom"></p>

<p align="center"><strong>Una tarea e instrucciones para cada asistente de IA.</strong></p>

<p align="center"><a href="https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest"><b>Descargar</b></a> &nbsp; · &nbsp; <a href="cli.md">Guía de la CLI</a> &nbsp; · &nbsp; <a href="../THIRD_PARTY_NOTICES.md">Fuentes y licencias</a> &nbsp; · &nbsp; <a href="../LICENSE">MIT</a></p>

<p align="center"><a href="../README.md">English</a> · <a href="../README.zh-CN.md">简体中文</a> · <b>Español</b> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.pt.md">Português</a> · <a href="README.ru.md">Русский</a> · <a href="README.ar.md">العربية</a> · <a href="README.ja.md">日本語</a></p>

Taskloom divide una tarea en etapas que puedes editar. Combina 8 plantillas y 17 habilidades integradas con tus propias carpetas de `SKILL.md`. El plan se genera en tu equipo, sin configurar claves de API.

![El planificador de Taskloom con las etapas de una comparación y sus clientes](images/desktop.png)

## Descarga e instalación

[Descarga la última versión](https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest) y descomprime el archivo de tu plataforma. Abre `Taskloom.app` en macOS 13 o posterior, `TaskloomDesktop.exe` en Windows o `TaskloomDesktop` en Linux.

La aplicación universal de macOS tiene firma ad hoc y no está notarizada por Apple. En Windows y Linux (amd64 o arm64), la interfaz se abre en el navegador mediante una página temporal en `127.0.0.1`.

## Compara tres aplicaciones de notas

> Compara Obsidian, Joplin y Logseq. Busco una aplicación de notas para Mac y Windows que funcione sin conexión y permita exportar a Markdown.

1. Abre **Comparar opciones** y selecciona Codex. Si también usas Claude Code, asígnale la etapa **Verificar fuentes**.
2. Pulsa **Ver cambios**. Confirma solo si quieres crear los enlaces simbólicos en las carpetas de habilidades de cada cliente.
3. En **Ver y copiar**, copia las instrucciones para cada cliente y pégalas en su conversación. Pasa las fuentes a Codex y elige **Guardar flujo** para repetir el proceso más adelante.

La sincronización se aplica a todos los proyectos del cliente. Al cambiar de flujo, Taskloom solo retira los enlaces que creó y que siguen intactos. Conserva las carpetas de origen. En Windows puedes necesitar permiso para crear enlaces. Algunos clientes cargan las habilidades al iniciar una sesión nueva.

## CLI

Añade la carpeta de `taskloom` o `taskloom.exe` al `PATH`. Estos comandos muestran las plantillas, generan un plan de revisión de código y anticipan los cambios en Codex. Puedes ejecutarlos sin abrir la aplicación ni modificar el cliente.

```sh
taskloom templates --json
taskloom plan --template review --lang es --json
taskloom preview --template review --client codex --json
```
