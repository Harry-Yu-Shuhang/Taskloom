import Foundation

/// A best-effort snapshot of configured identifiers, not a probe of running clients.
/// Only known user-level configuration paths are consulted, never sessions or key stores.
struct ClientInventory {
    private var models = Set<String>()
    private var mcps = Set<String>()
    private var found = false

    static func read(home: URL) -> [String: Any] {
        let root = home.resolvingSymlinksInPath()
        let paths = [
            "codex": [".codex/config.toml"],
            "claude": [".claude/settings.json", ".claude.json"],
            "gemini": [".gemini/settings.json"],
            "cursor": [".cursor/mcp.json"],
            "qoder": [".qoder/settings.json"],
            "qoder-cn": [".qoder-cn/settings.json"],
            "workbuddy": [".workbuddy/models.json", ".workbuddy/mcp.json"],
            "workbuddy-ai": [".workbuddy-ai/models.json", ".workbuddy-ai/mcp.json"],
            "dsh": ["web", "desktop", "acp", "headless"].map { ".dsh/profiles/\($0)/cordis.patch.yml" }
        ]
        return paths.mapValues { files -> [String: Any] in
            var inventory = Self()
            for file in files {
                inventory.load(root.appendingPathComponent(file))
            }
            return [
                "models": inventory.models.sorted(),
                "mcps": inventory.mcps.sorted(),
                "configFound": inventory.found
            ]
        }
    }

    private mutating func load(_ url: URL) {
        let limit = 2 * 1024 * 1024
        guard url.resolvingSymlinksInPath().path == url.path,
              let info = try? url.resourceValues(forKeys: [.isRegularFileKey, .fileSizeKey]),
              info.isRegularFile == true else { return }
        found = true
        guard let size = info.fileSize, size <= limit,
              let file = try? FileHandle(forReadingFrom: url) else { return }
        defer { try? file.close() }
        guard let data = try? file.read(upToCount: limit + 1), data.count <= limit else { return }
        if url.pathExtension == "json" {
            let decoder = JSONDecoder()
            if #available(macOS 12, *) { decoder.allowsJSON5 = true }
            guard let config = try? decoder.decode(Config.self, from: data) else { return }
            for key in config.mcpServers?.keys ?? [:].keys { addMCP(key) }
            guard url.lastPathComponent == "settings.json" || url.lastPathComponent == "models.json" else { return }
            addModel(config.model?.name)
            for item in config.models ?? [] { addModel(item.id) }
            for provider in config.providers?.values ?? [:].values {
                addModel(provider.model)
                for item in provider.models ?? [] { addModel(item.model) }
            }
        } else if let text = String(data: data, encoding: .utf8) {
            if url.pathExtension == "toml" { parseCodex(text) }
            if url.pathExtension == "yml" { parseHarness(text) }
        }
    }

    // Typed projections deliberately skip env, headers, tokens, commands and URLs.
    private struct Config: Decodable {
        struct Server: Decodable {}
        struct Item: Decodable { let id: String?; let model: String? }
        struct Provider: Decodable { let model: String?; let models: [Item]? }
        struct Model: Decodable {
            let name: String?
            enum CodingKeys: String, CodingKey { case name }
            init(from decoder: Decoder) throws {
                if let value = try? decoder.singleValueContainer().decode(String.self) {
                    name = value
                } else {
                    name = try decoder.container(keyedBy: CodingKeys.self).decodeIfPresent(String.self, forKey: .name)
                }
            }
        }
        let model: Model?
        let mcpServers: [String: Server]?
        let models: [Item]?
        let providers: [String: Provider]?
    }

    private static func identifier(_ text: String) -> Bool {
        guard (1...96).contains(text.utf8.count), !text.contains(".."),
              text.range(of: #"^[\p{L}0-9_][\p{L}0-9_.:-]*$"#, options: .regularExpression) != nil
        else { return false }
        let lower = text.lowercased()
        let sensitive = ["sk-", "sk_", "ghp_", "github_pat_", "xox", "aiza", "akia", "eyj"]
        return !sensitive.contains(where: { lower.hasPrefix($0) }) &&
            text.range(of: #"[A-Za-z0-9]{32,}"#, options: .regularExpression) == nil
    }

    private mutating func addModel(_ value: String?) {
        guard let value, models.count < 256 else { return }
        let parts = value.components(separatedBy: "/")
        if parts.count <= 2 && parts.allSatisfy(Self.identifier) { models.insert(value) }
    }

    private mutating func addMCP(_ name: String) {
        if mcps.count < 256 && Self.identifier(name) { mcps.insert(name) }
    }

    private static func scalar(_ raw: Substring) -> String {
        let value = raw.trimmingCharacters(in: .whitespaces)
        if value.count >= 2, let first = value.first, first == value.last,
           first == "\"" || first == "'" {
            return String(value.dropFirst().dropLast())
        }
        return value
    }

    /// Only top-level/profile model strings and literal MCP tables.
    private mutating func parseCodex(_ text: String) {
        var readModel = true
        for raw in text.split(whereSeparator: \.isNewline) {
            let line = raw.prefix { $0 != "#" }.trimmingCharacters(in: .whitespaces)
            if line.contains("\"\"\"") || line.contains("'''") { break }
            if line.hasPrefix("[") {
                readModel = line.hasPrefix("[profiles.") && line.hasSuffix("]") &&
                    !line.dropFirst("[profiles.".count).contains(".")
                if line.hasPrefix("[mcp_servers."), line.last == "]" {
                    let key = line.dropFirst("[mcp_servers.".count).dropLast()
                    if !key.contains(".") || key.first == "\"" || key.first == "'" {
                        addMCP(Self.scalar(key))
                    }
                }
            } else if readModel, let separator = line.firstIndex(of: "="),
                      line[..<separator].trimmingCharacters(in: .whitespaces) == "model" {
                addModel(Self.scalar(line[line.index(after: separator)...]))
            }
        }
    }

    /// Recognize the block forms of the two Harness plugins. Avoid evaluating
    /// scripts, YAML tags, substitutions, anchors or inline object notation.
    private mutating func parseHarness(_ text: String) {
        var plugin: String?
        var base = -1
        var inConfig = false
        var inProviders = false
        var inModels = false
        for raw in text.split(whereSeparator: \.isNewline) {
            let line = raw.prefix { $0 != "#" }
            let indent = line.prefix { $0 == " " }.count
            let item = line.dropFirst(indent)
            guard !item.isEmpty else { continue }
            if indent <= base {
                plugin = nil
                base = -1
            }
            if item.hasPrefix("- id:") && indent <= 4 {
                base = indent
                plugin = Self.scalar(item.dropFirst(5)) == "llm-pi-ai" ? "models" : nil
                inConfig = false
                inProviders = false
                inModels = false
                continue
            }
            guard base >= 0 else { continue }
            let level = indent - base
            if level == 2 {
                inConfig = item.trimmingCharacters(in: .whitespaces) == "config:"
                if item.hasPrefix("name:") && Self.scalar(item.dropFirst(5)) == "@deepseek-ai/dsh-mcp-client" {
                    plugin = "mcp"
                }
            }
            guard inConfig else { continue }
            if plugin == "mcp" && level == 4 && item.hasPrefix("serverName:") {
                addMCP(Self.scalar(item.dropFirst(11)))
            }
            guard plugin == "models" else { continue }
            if level <= 4 { inProviders = level == 4 && item.trimmingCharacters(in: .whitespaces) == "providers:" }
            // YAML permits both indented and indentless block sequences.
            if inModels && (level == 8 || level == 10) && item.hasPrefix("- id:") {
                addModel(Self.scalar(item.dropFirst(5)))
            } else if level <= 8 {
                inModels = inProviders && level == 8 && item.trimmingCharacters(in: .whitespaces) == "models:"
            }
        }
    }
}
