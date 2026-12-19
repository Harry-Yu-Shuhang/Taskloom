import Foundation

@main
struct InventoryTests {
    static func main() throws {
        let fm = FileManager.default
        let home = fm.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        try fm.createDirectory(at: home, withIntermediateDirectories: true)
        defer { try? fm.removeItem(at: home) }
        func fixture(_ name: String, _ contents: String) throws {
            let url = home.appendingPathComponent(name)
            try fm.createDirectory(at: url.deletingLastPathComponent(), withIntermediateDirectories: true)
            try contents.write(to: url, atomically: true, encoding: .utf8)
        }

        let empty = ClientInventory.read(home: home)
        precondition(empty.count == 9)
        precondition(empty.values.allSatisfy { ($0 as? [String: Any])?["configFound"] as? Bool == false })

        try fixture(".codex/config.toml", """
        model = "example-fast"  # selected
        [profiles.review]
        model = 'example/pro'
        [profiles.review.env]
        model = 'fake-secret'
        [model_providers.alpha]
        experimental_bearer_token = "fake-secret"
        [mcp_servers."docs.index"]
        command = "/opt/fake-secret"
        [mcp_servers."docs.index".env]
        model = "fake-secret"
        [mcp_servers.files]
        """)
        try fixture(".codex/auth.json", #"{"model":"fake-secret"}"#)
        try fixture(".claude/settings.json", #"{"model":"sonnet","env":{"ANTHROPIC_MODEL":"fake-secret"}}"#)
        try fixture(".claude.json", #"{"mcpServers":{"git":{"headers":{"token":"fake-secret"}}},"model":"fake-secret"}"#)
        try fixture(".cursor/mcp.json", #"{"mcpServers":{"design":{}, "sk-fake-secret":{}, "https://fake-secret":{}}}"#)
        try fixture(".gemini/.env", "GEMINI_MODEL=fake-secret")
        try fixture(".gemini/settings.json", #"{"model":{"name":"flash"},"mcpServers":{"搜索":{}}}"#)
        try fixture(".qoder/settings.json", """
        { // Config with comments
          "model":{"name":"acme/chat"},
          "providers":{"acme":{"apiKey":"fake-secret","model":"fast","models":[{"model":"fast"}]}},
          "mcpServers":{"spec":{},},
        }
        """)
        try fixture(".qoder-cn/settings.json", "invalid")
        try fixture(".workbuddy/models.json", #"{"models":[{"id":"custom-local:writer","apiKey":"fake-secret"},{"id":"/path/to/fake-secret"}]}"#)
        try fixture(".workbuddy/mcp.json", #"{"mcpServers":{"editor":{}}}"#)
        try fixture(".workbuddy-ai/other.json", #"{"models":[{"id":"fake-secret"}]}"#)
        try fm.createSymbolicLink(atPath: home.appendingPathComponent(".workbuddy-ai/models.json").path,
                                  withDestinationPath: "other.json")
        try fixture(".dsh/profiles/desktop/cordis.patch.yml", """
        - id: llm-pi-ai
          config:
            providers:
              example:
                apiKey: fake-secret
                models:
                  - id: "deepseek-chat"
                    name: Example
              standard:
                models:
                - id: deepseek-mini
        - insert:
          - id: hello
            name: '@deepseek-ai/dsh-mcp-client'
            config:
              serverName: web
              command: fake-secret
          - id: different
            name: something-else
            config:
              serverName: fake-secret
        """)
        let snapshot = ClientInventory.read(home: home)
        func check(_ client: String, _ models: [String], _ mcps: [String], found: Bool = true) {
            let row = snapshot[client] as! [String: Any]
            precondition(row["models"] as? [String] == models, client)
            precondition(row["mcps"] as? [String] == mcps, client)
            precondition(row["configFound"] as? Bool == found, client)
        }
        check("codex", ["example-fast", "example/pro"], ["docs.index", "files"])
        check("claude", ["sonnet"], ["git"])
        check("cursor", [], ["design"])
        check("gemini", ["flash"], ["搜索"])
        check("qoder", ["acme/chat", "fast"], ["spec"])
        check("qoder-cn", [], [])
        check("workbuddy", ["custom-local:writer"], ["editor"])
        check("workbuddy-ai", [], [], found: false)
        check("dsh", ["deepseek-chat", "deepseek-mini"], ["web"])
        let serialized = try JSONSerialization.data(withJSONObject: snapshot)
        precondition(!String(decoding: serialized, as: UTF8.self).contains("fake-secret"))
        print("Inventory tests passed")
    }
}
