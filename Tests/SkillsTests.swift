import Foundation

// Run with swiftc Sources/Skills.swift Tests/SkillsTests.swift -o /tmp/taskloom-skills-test
@main
private enum TestSkills {
    static let fm = FileManager.default
    static func main() throws {
        let sandbox = fm.temporaryDirectory.appendingPathComponent("taskloom-test-" + UUID().uuidString)
        try fm.createDirectory(at: sandbox, withIntermediateDirectories: true)
        defer { try? fm.removeItem(at: sandbox) }
        let home = sandbox.appendingPathComponent("home")
        let storage = sandbox.appendingPathComponent("storage")
        let service = SkillService(home: home, storage: storage)
        func at(_ path: String) -> URL { home.appendingPathComponent(path) }
        func make(_ path: String, _ desc: String = "Summary") throws {
            let folder = at(path)
            try fm.createDirectory(at: folder, withIntermediateDirectories: true)
            try Data("---\nname: test\ndescription: \(desc)\n---\n# Notes\n".utf8)
                .write(to: folder.appendingPathComponent("SKILL.md"))
        }
        func expect(_ check: @autoclosure () throws -> Bool, _ line: Int = #line) throws {
            if try !check() { fatalError("Unexpected result on line \(line)") }
        }
        func rejected(_ body: () throws -> Any, _ line: Int = #line) {
            do { _ = try body(); fatalError("Expected rejection on line \(line)") } catch { }
        }
        typealias Row = [String: Any]
        func client(_ id: String) throws -> Row {
            let result = try service.scan()
            return (result["clients"] as! [Row]).first { $0["id"] as? String == id }!
        }
        func preview(_ names: [String]) throws -> Row {
            try service.preview(clientID: "dsh", names: names)
        }
        func apply(_ names: [String]) throws {
            _ = try preview(names)
            _ = try service.apply(clientID: "dsh", names: names)
        }

        // Scan only recognized skill roots, including nested skill bundles reached by symlinks.
        try make(".codex/skills/write", ">-\n  compose a\n  short story")
        try make(".codex/skills/content", "codex version")
        try make(".codex/skills/.hidden")
        try make(".codex/skills/bundle/art")
        try fm.createSymbolicLink(atPath: at(".codex/skills/art").path, withDestinationPath: "bundle/art")
        try make(".agents/skills/read")
        try make(".claude/skills/read")
        try make(".claude/skills/content", "other version")
        try make("foreign")
        try fm.createSymbolicLink(at: at(".codex/skills/outside"), withDestinationURL: at("foreign"))
        try fm.createDirectory(at: at(".dsh"), withIntermediateDirectories: true)
        let snapshot = try service.scan()
        try expect(JSONSerialization.isValidJSONObject(snapshot))
        let skills = snapshot["skills"] as! [Row]
        try expect(skills.map { $0["name"] as! String } == ["art", "content", "read", "write"])
        try expect(skills[1]["conflict"] as? Bool == true)
        try expect(skills[2]["conflict"] as? Bool == false)
        try expect(skills[2]["sources"] as? [String] == ["shared", "claude"])
        try expect(skills[3]["description"] as? String == "compose a short story")
        try expect(try client("dsh")["detected"] as? Bool == true)
        try expect(try client("cursor")["detected"] as? Bool == false)
        try expect(try client("codex")["installed"] as? [String] == ["art", "content", "write"])
        try expect(!fm.fileExists(atPath: storage.path))

        // Bundled skills are read-only sources, not writable clients.
        try make("packs/skills/tl-example")
        let bundled = SkillService(home: home, storage: storage, builtinRoot: at("packs"))
        let all = try bundled.scan()
        try expect((all["clients"] as! [Row]).count == 9)
        try expect((all["skills"] as! [Row]).contains { $0["name"] as? String == "tl-example" })
        rejected { try bundled.preview(clientID: "builtin", names: ["read"]) }
        _ = try bundled.preview(clientID: "workbuddy", names: ["tl-example"])
        _ = try bundled.apply(clientID: "workbuddy", names: ["tl-example"])
        try expect(fm.fileExists(atPath:at(".workbuddy/skills/tl-example/SKILL.md").path))
        _ = try bundled.undo(clientID:"workbuddy")
        try expect(fm.fileExists(atPath:at("packs/skills/tl-example/SKILL.md").path))
        // Preview is read-only. Applying an unseen, stale or incomplete plan is rejected.
        rejected { try service.apply(clientID: "dsh", names: ["write"]) }
        rejected { try service.preview(clientID: "shared", names: []) }
        rejected { try service.preview(clientID: "../foreign", names: []) }
        for name in ["../foreign", ".", "..", "/tmp", "", "read/other", "bad\0path"] {
            rejected { try preview([name]) }
        }
        try expect(try preview(["missing", "content", "art"])["blocked"] as? [String] == ["content", "missing"])
        rejected { try service.apply(clientID: "dsh", names: ["content", "art"]) }
        try expect(try preview(["write", "write", "art"])["add"] as? [String] == ["art", "write"])
        try expect(!fm.fileExists(atPath: at(".dsh/skills").path))
        try make(".codex/skills/write", "new source")
        rejected { try service.apply(clientID: "dsh", names: ["write", "art"]) }
        _ = try preview(["write"])
        rejected { try service.apply(clientID: "dsh", names: ["read"]) }
        try expect(!fm.fileExists(atPath: at(".dsh/skills").path))

        // Switching a set only detaches our links. The one-step undo persists across relaunch.
        try make(".dsh/skills/untouched")
        try make(".dsh/skills/content", "third version")
        try expect(try preview(["content"])["keep"] as? [String] == ["content"])
        try apply(["write", "read"])
        try expect(try client("dsh")["managed"] as? [String] == ["read", "write"])
        try expect(try client("dsh")["canUndo"] as? Bool == true)
        try expect(try preview(["art", "write"])["remove"] as? [String] == ["read"])
        try apply(["art", "write"])
        try expect(try client("dsh")["installed"] as? [String] == ["art", "content", "untouched", "write"])
        let reopened = SkillService(home: home, storage: storage)
        _ = try reopened.undo(clientID: "dsh")
        try expect(try client("dsh")["managed"] as? [String] == ["read", "write"])
        try expect(try client("dsh")["canUndo"] as? Bool == false)
        rejected { try reopened.undo(clientID: "dsh") }
        try apply([])
        try expect(try client("dsh")["installed"] as? [String] == ["content", "untouched"])
        _ = try service.undo(clientID: "dsh")
        try expect(try client("dsh")["managed"] as? [String] == ["read", "write"])

        // A link replaced by another program, even to the same source, loses ownership.
        let write = at(".dsh/skills/write")
        let target = try fm.destinationOfSymbolicLink(atPath: write.path)
        _ = try preview([])
        try fm.moveItem(at: write, to: at("original-link"))
        try fm.createSymbolicLink(atPath: write.path, withDestinationPath: target)
        rejected { try service.apply(clientID: "dsh", names: []) }
        try apply([])
        try expect(try fm.destinationOfSymbolicLink(atPath: write.path) == target)
        try expect(try client("dsh")["managed"] as? [String] == [])
        try expect(fm.fileExists(atPath: at(".codex/skills/write/SKILL.md").path))

        // No overwrites of existing files or dangling links, no symlinked parent writes.
        let dangling = at(".dsh/skills/art")
        try fm.createSymbolicLink(at: dangling, withDestinationURL: at("missing"))
        try expect(try preview(["art"])["blocked"] as? [String] == ["art"])
        try Data("existing".utf8).write(to: at(".dsh/skills/read"))
        try expect(try preview(["read"])["blocked"] as? [String] == ["read"])
        try expect(try client("dsh")["canUndo"] as? Bool == false)
        rejected { try service.undo(clientID: "dsh") }
        try fm.createSymbolicLink(at: at(".gemini"), withDestinationURL: at("foreign"))
        rejected { try service.preview(clientID: "gemini", names: ["read"]) }
        try fm.createDirectory(at: at(".cursor"), withIntermediateDirectories: true)
        try fm.createSymbolicLink(at: at(".cursor/skills"), withDestinationURL: at("foreign"))
        rejected { try service.preview(clientID: "cursor", names: ["write"]) }
        try expect(!fm.fileExists(atPath: at("foreign/write").path))

        for id in ["workbuddy", "workbuddy-ai", "qoder", "qoder-cn"] {
            _ = try service.preview(clientID: id, names: ["read"])
            _ = try service.apply(clientID: id, names: ["read"])
            try expect(try client(id)["managed"] as? [String] == ["read"])
            _ = try service.undo(clientID: id)
            try expect(try client(id)["managed"] as? [String] == [])
        }
        // Swapping a target directory after preview must not redirect a subsequent apply or undo.
        let homeTarget = at(".workbuddy-ai")
        let oldTarget = at("saved-workbuddy")
        _ = try service.preview(clientID: "workbuddy-ai", names: ["write"])
        try fm.moveItem(at: homeTarget, to: oldTarget)
        try fm.createSymbolicLink(at: homeTarget, withDestinationURL: at("foreign"))
        rejected { try service.apply(clientID: "workbuddy-ai", names: ["write"]) }
        try expect(!fm.fileExists(atPath: at("foreign/skills").path))
        try fm.removeItem(at: homeTarget)
        try fm.moveItem(at: oldTarget, to: homeTarget)
        _ = try service.preview(clientID: "workbuddy-ai", names: ["write"])
        _ = try service.apply(clientID: "workbuddy-ai", names: ["write"])
        let folder = at(".workbuddy-ai/skills")
        try fm.moveItem(at: folder, to: at("saved-skills"))
        try fm.createSymbolicLink(at: folder, withDestinationURL: at("saved-skills"))
        rejected { try service.undo(clientID: "workbuddy-ai") }
        try expect(fm.fileExists(atPath: at("saved-skills/write/SKILL.md").path))
        try fm.removeItem(at: folder)
        try fm.moveItem(at: at("saved-skills"), to: folder)
        _ = try service.undo(clientID: "workbuddy-ai")

        // The first discovered copy can be another managed link. Always link to its real source.
        try make(".agents/skills/shared-task")
        for id in ["codex", "dsh"] {
            _ = try service.preview(clientID: id, names: ["shared-task"])
            _ = try service.apply(clientID: id, names: ["shared-task"])
        }
        let dshLink = at(".dsh/skills/shared-task")
        try expect(try fm.destinationOfSymbolicLink(atPath: dshLink.path)
                   == at(".agents/skills/shared-task").resolvingSymlinksInPath().path)
        _ = try service.undo(clientID: "codex")
        try expect(fm.fileExists(atPath: dshLink.appendingPathComponent("SKILL.md").path))

        // Undo cannot restore a former source that is now a link outside the approved roots.
        try apply([])
        let original = at(".agents/skills/shared-task")
        try fm.moveItem(at: original, to: at("saved-original"))
        try fm.createSymbolicLink(at: original, withDestinationURL: at("foreign"))
        rejected { try service.undo(clientID: "dsh") }
        try expect(!fm.fileExists(atPath: dshLink.path))
        print("SkillService passed · scan, preview, apply, undo, ownership and path checks")
    }
}
