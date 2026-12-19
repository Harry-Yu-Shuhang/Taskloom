import Foundation
import Darwin

/// Read local skill metadata. Only symlinks with a matching ownership record may be removed.
final class SkillService {
    private struct Client {
        let id: String
        let label: String
        let root: URL
        var folder: URL { root.appendingPathComponent("skills", isDirectory: true) }
        func item(_ name: String) -> URL { folder.appendingPathComponent(name, isDirectory: false) }
    }

    private struct Source {
        let clientID: String
        let path: String
        let data: Data
    }

    private struct Link: Codable, Equatable {
        let target: String
        let inode: UInt64
        let birthSeconds: Int
        let birthFraction: Int
    }

    private struct History: Codable, Equatable {
        var links: [String: Link] = [:]
        var previous: [String: String]?
    }

    /// Equality covers the intended operations, source files and link identities, not just names.
    private struct Plan: Equatable {
        var before: [String: Link] = [:]
        var additions: [String: String] = [:]
        var inputs: [String: Data] = [:]
        var remove = [String]()
        var keep = [String]()
        var blocked = [String]()
        var warnings = [String]()
        var result: [String: Any] {
            ["add": additions.keys.sorted(), "remove": remove, "keep": keep,
             "blocked": blocked, "warnings": warnings]
        }
    }

    private struct Failure: LocalizedError {
        let errorDescription: String?
        init(_ text: String) { errorDescription = text }
    }

    private let fm = FileManager.default
    private let lock = NSLock()
    private var pending: [String: Plan] = [:]
    private let clients: [Client]
    private let records: URL

    init(home: URL, storage: URL, builtinRoot: URL? = nil) {
        let base = home.standardizedFileURL.resolvingSymlinksInPath()
        // The order here determines which equivalent copy is preferred.
        let definitions = [
            ("codex", "Codex"), ("shared", "共享目录"), ("claude", "Claude Code"),
            ("gemini", "Gemini CLI"), ("cursor", "Cursor"), ("dsh", "DeepSeek Harness"),
            ("qoder", "Qoder"), ("qoder-cn", "Qoder CN"),
            ("workbuddy", "WorkBuddy"), ("workbuddy-ai", "WorkBuddy AI")
        ]
        let bundled = builtinRoot.map { [Client(id: "builtin", label: "Taskloom", root: $0.standardizedFileURL.resolvingSymlinksInPath())] } ?? []
        clients = bundled + definitions.map { id, label in
            let folder = id == "shared" ? ".agents" : "." + id
            return Client(id: id, label: label, root: base.appendingPathComponent(folder, isDirectory: true))
        }
        records = storage.standardizedFileURL.appendingPathComponent("SkillLinks", isDirectory: true)
    }

    func scan() throws -> [String: Any] {
        lock.lock(); defer { lock.unlock() }
        return try inventory()
    }

    func preview(clientID: String, names: [String]) throws -> [String: Any] {
        lock.lock(); defer { lock.unlock() }
        pending[clientID] = nil
        let plan = try makePlan(client: client(clientID), names: names)
        if plan.blocked.isEmpty { pending[clientID] = plan }
        return plan.result
    }

    func apply(clientID: String, names: [String]) throws -> [String: Any] {
        lock.lock(); defer { lock.unlock() }
        let target = try client(clientID)
        guard let confirmed = pending.removeValue(forKey: clientID),
              confirmed == (try makePlan(client: target, names: names)) else {
            throw Failure("技能或目标目录有变化，请重新预览并确认。")
        }
        try commit(confirmed, to: target, undo: false)
        return try inventory()
    }

    func undo(clientID: String) throws -> [String: Any] {
        lock.lock(); defer { lock.unlock() }
        let target = try client(clientID)
        pending[clientID] = nil
        let history = try load(target)
        guard let plan = undoPlan(history, for: target) else {
            throw Failure("无法撤销。没有可恢复的记录，或链接与来源已被其他程序更改。")
        }
        try commit(plan, to: target, undo: true)
        return try inventory()
    }

    private func client(_ id: String) throws -> Client {
        guard id != "shared", id != "builtin", let found = clients.first(where: { $0.id == id }) else {
            throw Failure("无法识别目标客户端。")
        }
        return found
    }

    private func validName(_ name: String) -> Bool {
        !name.isEmpty && name.utf8.count <= 255 && !name.hasPrefix(".") &&
        !name.contains("/") && !name.contains("\\") && name.rangeOfCharacter(from: .controlCharacters) == nil
    }

    // lstat also sees dangling links. Never use fileExists to decide whether to create a link.
    private func info(_ url: URL) -> stat? {
        var value = stat()
        return lstat(url.path, &value) == 0 ? value : nil
    }

    private func isDirectory(_ url: URL) -> Bool {
        guard let meta = info(url) else { return false }
        return meta.st_mode & S_IFMT == S_IFDIR
    }

    private func checkDirectory(_ url: URL) throws {
        if let meta = info(url) {
            guard meta.st_mode & S_IFMT == S_IFDIR else {
                throw Failure("目录是链接或其他文件，未写入 \(url.path)。")
            }
        } else if errno != ENOENT {
            throw Failure("无法检查目录 \(url.path)。")
        }
    }

    private func checkTarget(_ target: Client) throws {
        try checkDirectory(target.root)
        try checkDirectory(target.folder)
    }

    /// Accept nested skill bundles and symlinks, but never follow a link outside the known roots.
    private func source(_ item: URL, from client: Client) -> Source? {
        let real = item.resolvingSymlinksInPath()
        guard clients.contains(where: {
            real.path.hasPrefix($0.folder.path + "/") && isDirectory($0.root) && isDirectory($0.folder)
        }), isDirectory(real) else { return nil }
        let file = real.appendingPathComponent("SKILL.md", isDirectory: false)
        guard let meta = info(file), meta.st_mode & S_IFMT == S_IFREG, meta.st_size <= 2_097_152,
              let data = try? Data(contentsOf: file) else { return nil }
        return Source(clientID: client.id, path: real.path, data: data)
    }

    private func catalog() -> [String: [Source]] {
        var found = [String: [Source]]()
        for client in clients where isDirectory(client.root) && isDirectory(client.folder) {
            guard let names = try? fm.contentsOfDirectory(atPath: client.folder.path) else { continue }
            for name in names.sorted() where validName(name) {
                if let skill = source(client.item(name), from: client) {
                    found[name, default: []].append(skill)
                }
            }
        }
        return found
    }

    private func description(_ data: Data) -> String {
        let text = String(decoding: data.prefix(32_768), as: UTF8.self)
        let lines = text.components(separatedBy: .newlines)
        func trimmed(_ value: String) -> String { value.trimmingCharacters(in: .whitespaces) }
        if let first = lines.first, trimmed(first) == "---" {
            for (i, line) in lines.enumerated().dropFirst() {
                if trimmed(line) == "---" { break }
                guard line.hasPrefix("description:") else { continue }
                var value = trimmed(String(line.dropFirst("description:".count)))
                if ["", ">", ">-", ">+", "|", "|-", "|+"].contains(value) {
                    value = lines.dropFirst(i + 1).prefix(while: {
                        $0.isEmpty || $0.hasPrefix(" ") || $0.hasPrefix("\t")
                    }).map(trimmed).filter { !$0.isEmpty }.joined(separator: " ")
                } else if value.count >= 2, value.first == value.last,
                          value.first == "\"" || value.first == "'" {
                    value = String(value.dropFirst().dropLast())
                }
                return String(value.prefix(900))
            }
            return ""
        }
        let summary = lines.map(trimmed).first { !$0.isEmpty && !$0.hasPrefix("#") } ?? ""
        return String(summary.prefix(900))
    }

    private func inventory() throws -> [String: Any] {
        let entries = catalog()
        let skills: [[String: Any]] = entries.keys.sorted().compactMap { name in
            guard let copies = entries[name], let first = copies.first else { return nil }
            return ["name": name, "description": description(first.data), "sources": copies.map(\.clientID),
                    "path": first.path, "conflict": copies.contains { $0.data != first.data }]
        }
        let targets: [[String: Any]] = try clients.filter { $0.id != "shared" && $0.id != "builtin" }.map { client in
            let history = try load(client)
            let installed = entries.keys.filter { name in
                entries[name]?.contains { $0.clientID == client.id } == true
            }.sorted()
            return ["id": client.id, "label": client.label, "path": client.folder.path,
                    "detected": isDirectory(client.root), "installed": installed,
                    "managed": owned(history, by: client).keys.sorted(),
                    "canUndo": undoPlan(history, for: client) != nil]
        }
        return ["skills": skills, "clients": targets]
    }

    private func link(at url: URL) -> Link? {
        guard let meta = info(url), meta.st_mode & S_IFMT == S_IFLNK,
              let path = try? fm.destinationOfSymbolicLink(atPath: url.path) else { return nil }
        return Link(target: path, inode: meta.st_ino, birthSeconds: meta.st_birthtimespec.tv_sec,
                    birthFraction: meta.st_birthtimespec.tv_nsec)
    }

    private func owned(_ history: History, by target: Client) -> [String: Link] {
        guard isDirectory(target.root), isDirectory(target.folder) else { return [:] }
        return history.links.filter { name, record in
            validName(name) && link(at: target.item(name)) == record
        }
    }

    private func makePlan(client: Client, names: [String]) throws -> Plan {
        try checkTarget(client)
        guard names.allSatisfy(validName) else { throw Failure("技能名称无效。") }
        let history = try load(client)
        let current = owned(history, by: client)
        let requested = Set(names)
        let entries = catalog()
        var plan = Plan(before: current)
        plan.remove = current.keys.filter { !requested.contains($0) }.sorted()
        if !isDirectory(client.root) {
            plan.warnings.append("未检测到 \(client.label) 的配置目录，应用时将创建技能目录。")
        }
        if current.count < history.links.count {
            plan.warnings.append("有已变动的旧链接，Taskloom 不会移除这些路径。")
        }
        for name in requested.sorted() {
            let destination = client.item(name)
            let copies = entries[name, default: []]
            guard let first = copies.first else {
                plan.blocked.append(name)
                plan.warnings.append("\(name) 未找到有效的本地 SKILL.md。")
                continue
            }
            let conflict = copies.contains { $0.data != first.data }
            if let installed = copies.first(where: { $0.clientID == client.id }) {
                plan.keep.append(name)
                plan.inputs[name] = installed.data
                if conflict { plan.warnings.append("\(name) 有多个版本，保留目标客户端现有版本。") }
            } else if info(destination) != nil || conflict {
                plan.blocked.append(name)
                plan.warnings.append(conflict ? "\(name) 存在不同版本，请先取消选择或统一来源。" :
                                      "\(name) 的目标路径已占用，未覆盖。")
            } else {
                plan.additions[name] = first.path
                plan.inputs[name] = first.data
            }
        }
        return plan
    }

    private func undoPlan(_ history: History, for client: Client) -> Plan? {
        guard let previous = history.previous, (try? checkTarget(client)) != nil,
              history.links == owned(history, by: client) else { return nil }
        var plan = Plan(before: history.links)
        plan.remove = history.links.keys.filter { previous[$0] == nil }.sorted()
        for (name, path) in previous {
            guard validName(name) else { return nil }
            if let existing = history.links[name] {
                guard existing.target == path else { return nil }
                continue
            }
            guard info(client.item(name)) == nil, let original = checkedSource(path, client: client) else {
                return nil
            }
            plan.additions[name] = path
            plan.inputs[name] = original.data
        }
        return plan
    }

    private func checkedSource(_ path: String, client: Client) -> Source? {
        guard path.hasPrefix("/"), !path.contains("\0"),
              let found = source(URL(fileURLWithPath: path, isDirectory: true), from: client),
              found.path == path else { return nil }
        return found
    }

    private func recordFile(_ client: Client) -> URL {
        records.appendingPathComponent(client.id + ".json", isDirectory: false)
    }

    private func load(_ client: Client) throws -> History {
        try checkDirectory(records.deletingLastPathComponent())
        try checkDirectory(records)
        let file = recordFile(client)
        guard let meta = info(file) else {
            if errno == ENOENT { return History() }
            throw Failure("无法读取 \(client.label) 的链接记录。")
        }
        guard meta.st_mode & S_IFMT == S_IFREG, let data = try? Data(contentsOf: file),
              let history = try? JSONDecoder().decode(History.self, from: data) else {
            throw Failure("\(client.label) 的链接记录异常，已暂停变更。")
        }
        return history
    }

    private func save(_ history: History, for client: Client) throws {
        try checkDirectory(records.deletingLastPathComponent())
        try checkDirectory(records)
        try JSONEncoder().encode(history).write(to: recordFile(client), options: .atomic)
    }

    private func attach(_ name: String, _ path: String, to client: Client) throws -> Link {
        try checkTarget(client)
        guard validName(name), checkedSource(path, client: client) != nil else {
            throw Failure("\(name) 的来源已变更。")
        }
        let item = client.item(name)
        // symlink(2) fails if the destination exists, including a dangling or foreign symlink.
        guard symlink(path, item.path) == 0, let result = link(at: item), result.target == path else {
            throw Failure("无法添加 \(name)，请检查目录权限和同名文件。")
        }
        return result
    }

    private func detach(_ name: String, _ record: Link, from client: Client) throws {
        try checkTarget(client)
        guard validName(name), link(at: client.item(name)) == record,
              unlink(client.item(name).path) == 0 else {
            throw Failure("\(name) 的链接已变动或不可写，已停止操作。")
        }
    }

    private func commit(_ plan: Plan, to client: Client, undo: Bool) throws {
        guard !plan.additions.isEmpty || !plan.remove.isEmpty else { return }
        // Serialize writes with the standalone CLI, then validate ownership again.
        let storage = records.deletingLastPathComponent()
        try checkDirectory(storage)
        try fm.createDirectory(at: storage, withIntermediateDirectories: true, attributes: [.posixPermissions: 0o700])
        let fd = open(storage.appendingPathComponent("sync.lock").path, O_RDWR | O_CREAT | O_NOFOLLOW | O_CLOEXEC, 0o600)
        guard fd >= 0 else { throw Failure("无法锁定技能目录。") }
        defer { close(fd) }
        guard flock(fd, LOCK_EX | LOCK_NB) == 0 else { throw Failure("另一个进程正在同步。") }
        let original = try load(client)
        guard owned(original, by: client) == plan.before else { throw Failure("链接已变化，请重新预览。") }
        try checkTarget(client)
        try fm.createDirectory(at: records, withIntermediateDirectories: true, attributes: [.posixPermissions: 0o700])
        try fm.createDirectory(at: client.folder, withIntermediateDirectories: true, attributes: [.posixPermissions: 0o700])
        var after = plan.before
        do {
            // Add first, so a failed install leaves existing skills in place.
            for name in plan.additions.keys.sorted() {
                guard let path = plan.additions[name],
                      checkedSource(path, client: client)?.data == plan.inputs[name] else {
                    throw Failure("\(name) 内容已变化，请重新预览。")
                }
                after[name] = try attach(name, path, to: client)
            }
            for name in plan.remove {
                guard let old = after[name] else { throw Failure("链接记录不完整，已停止操作。") }
                try detach(name, old, from: client)
                after[name] = nil
            }
            let previous = undo ? nil : plan.before.mapValues(\.target)
            try save(History(links: after, previous: previous), for: client)
        } catch {
            // Roll back just our own changes. Record fresh identities for any links recreated.
            for (name, record) in after where plan.before[name] == nil {
                do { try detach(name, record, from: client); after[name] = nil } catch { }
            }
            for (name, record) in plan.before where after[name] == nil {
                after[name] = try? attach(name, record.target, to: client)
            }
            if after != plan.before {
                try? save(History(links: after, previous: original.previous), for: client)
            }
            if after.mapValues(\.target) != plan.before.mapValues(\.target) {
                throw Failure("变更中断，部分链接未能还原，请检查 \(client.folder.path)。")
            }
            throw error
        }
    }
}
