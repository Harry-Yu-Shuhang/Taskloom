import AppKit
import WebKit

private final class Workspace {
    private let home = FileManager.default.homeDirectoryForCurrentUser
    private let directory: URL
    private let skills: SkillService
    private var stateFile: URL { directory.appendingPathComponent("workspace.json") }

    init() throws {
        directory = try FileManager.default.url(for: .applicationSupportDirectory,
                in: .userDomainMask, appropriateFor: nil, create: true)
            .appendingPathComponent("Taskloom", isDirectory: true)
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true,
                                                attributes: [.posixPermissions: 0o700])
        // Keep targets stable if the application bundle moves after installation.
        let root = directory.appendingPathComponent("Builtins/0.2.0", isDirectory: true)
        let folder = root.appendingPathComponent("skills", isDirectory: true)
        guard let source = Bundle.main.resourceURL?.appendingPathComponent("Builtins") else {
            throw NSError(domain: "Taskloom", code: 2)
        }
        let fm = FileManager.default
        try fm.createDirectory(at: root, withIntermediateDirectories: true, attributes: [.posixPermissions: 0o700])
        guard root.resolvingSymlinksInPath().path == root.path else { throw NSError(domain: "Taskloom", code: 3) }
        if !fm.fileExists(atPath: folder.path) {
            let stage = root.appendingPathComponent(".staging-" + UUID().uuidString)
            try fm.copyItem(at:source, to:stage)
            try fm.moveItem(at:stage, to:folder)
        }
        skills = SkillService(home: home, storage: directory, builtinRoot:root)
    }

    private func problem(_ message: String) -> NSError {
        NSError(domain: "Taskloom", code: 1, userInfo: [NSLocalizedDescriptionKey:message])
    }

    func request(_ op: String, _ body: [String:Any]) throws -> Any {
        let target = body["client"] as? String ?? ""
        switch op {
        case "start", "scan":
            var result = try skills.scan()
            result["systemLanguages"] = Locale.preferredLanguages
            result["inventory"] = ClientInventory.read(home: home)
            if op == "start", FileManager.default.fileExists(atPath: stateFile.path) {
                let data = try Data(contentsOf: stateFile)
                guard let state = try JSONSerialization.jsonObject(with: data) as? [String:Any] else {
                    throw problem("无法读取任务数据，请检查 workspace.json。")
                }
                if (state["version"] as? Int) == 1 {
                    let backup = directory.appendingPathComponent("workspace-v1.backup.json")
                    if !FileManager.default.fileExists(atPath: backup.path) {
                        try data.write(to: backup, options: .withoutOverwriting)
                    }
                }
                result["state"] = state
            }
            return result
        case "save":
            guard let state = body["state"] as? [String:Any], JSONSerialization.isValidJSONObject(state) else {
                throw problem("组合数据无效。")
            }
            let data = try JSONSerialization.data(withJSONObject: state, options: [.sortedKeys])
            guard data.count < 8_000_000 else { throw problem("本地任务文件过大，请先清理旧组合。") }
            try data.write(to: stateFile, options: .atomic)
            return true
        case "preview", "apply":
            guard let names = body["names"] as? [String] else { throw problem("缺少技能列表。") }
            if op == "preview" { return try skills.preview(clientID: target, names: names) }
            _ = try skills.apply(clientID: target, names: names)
            return true
        case "undo":
            _ = try skills.undo(clientID: target)
            return true
        case "reveal":
            let current = try skills.scan()
            let path: String?
            if let name = body["skill"] as? String {
                path = (current["skills"] as? [[String:Any]])?.first { $0["name"] as? String == name }?["path"] as? String
            } else {
                path = (current["clients"] as? [[String:Any]])?.first { $0["id"] as? String == target }?["path"] as? String
            }
            guard let path, FileManager.default.fileExists(atPath: path) else { throw problem("当前目录还不存在，请同步后再打开。") }
            let url = URL(fileURLWithPath:path).standardizedFileURL
            NSWorkspace.shared.activateFileViewerSelecting([url])
            return true
        default: throw problem("未知操作")
        }
    }
}

private final class Host: NSObject, NSApplicationDelegate, WKScriptMessageHandlerWithReply, WKNavigationDelegate, NSWindowDelegate {
    private var workspace: Workspace!
    private let queue = DispatchQueue(label: "dev.taskloom.local-store", qos: .userInitiated)
    private var window: NSWindow!
    private var web: WKWebView!
    private var webRoot: URL!

    func applicationDidFinishLaunching(_ notification: Notification) {
        do { workspace = try Workspace() } catch { stop(error.localizedDescription);return }
        guard let root = Bundle.main.resourceURL?.appendingPathComponent("Web"),
              FileManager.default.fileExists(atPath: root.appendingPathComponent("index.html").path)
        else { stop("Local interface not found."); return }
        webRoot = root
        menu()
        let frame = NSScreen.main?.visibleFrame ?? NSRect(x:0,y:0,width:1360,height:880)
        let rect = NSRect(x:0,y:0,width:min(1260,frame.width - 36),height:min(876,frame.height - 32))
        let style: NSWindow.StyleMask = [.titled,.resizable,.miniaturizable,.closable,.fullSizeContentView]
        window = NSWindow(contentRect: rect, styleMask: style, backing: .buffered, defer: false)
        window.title = "Taskloom"
        window.titleVisibility = .hidden
        window.titlebarAppearsTransparent = true
        window.titlebarSeparatorStyle = .none
        window.appearance = NSAppearance(named: .aqua)
        window.minSize = NSSize(width:900,height:620)
        window.isReleasedWhenClosed = false
        window.backgroundColor = NSColor(calibratedWhite:0.98,alpha:1)
        window.delegate = self
        let config = WKWebViewConfiguration()
        config.websiteDataStore = .nonPersistent()
        config.userContentController.addScriptMessageHandler(self, contentWorld:.page, name:"taskloom")
        web = WKWebView(frame:rect,configuration:config)
        web.navigationDelegate = self
        web.underPageBackgroundColor = .white
        web.allowsBackForwardNavigationGestures = false
        window.contentView = web
        window.center()
        window.setFrameAutosaveName("Taskloom.Workspace")
        window.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps:true)
        web.loadFileURL(root.appendingPathComponent("index.html"),allowingReadAccessTo:root)
    }

    private func stop(_ message:String) {
        let alert = NSAlert()
        alert.messageText = "Taskloom could not start"
        alert.informativeText = message
        alert.runModal()
        NSApp.terminate(nil)
    }

    func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction,
                 decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
        let allowed = action.request.url?.standardizedFileURL == webRoot.appendingPathComponent("index.html").standardizedFileURL
        decisionHandler(allowed && action.targetFrame?.isMainFrame == true ? .allow : .cancel)
    }

    func userContentController(_ userContentController: WKUserContentController, didReceive message: WKScriptMessage,
                              replyHandler: @escaping (Any?, String?) -> Void) {
        guard message.frameInfo.isMainFrame, message.webView === web,
              message.frameInfo.request.url?.isFileURL == true,
              let request = message.body as? [String:Any], let op = request["op"] as? String
        else { replyHandler(nil,"请求无效"); return }
        if op == "menu", let labels = request["labels"] as? [String:String] {
            menu(labels)
            replyHandler(true,nil)
            return
        }
        if op == "copy", let text = request["text"] as? String {
            NSPasteboard.general.clearContents()
            replyHandler(NSPasteboard.general.setString(text, forType: .string), nil)
            return
        }
        queue.async { [self] in
            do {
                let result = try workspace.request(op, request)
                DispatchQueue.main.async { replyHandler(result,nil) }
            } catch {
                DispatchQueue.main.async { replyHandler(nil,error.localizedDescription) }
            }
        }
    }

    func applicationShouldTerminateAfterLastWindowClosed(_ sender:NSApplication) -> Bool { true }
    func applicationWillTerminate(_ notification:Notification) { queue.sync {} }

    @objc func refresh() { web.evaluateJavaScript("window.refreshWorkspace?.()") }
    private func menu(_ labels:[String:String] = [:]) {
        func l(_ key:String,_ fallback:String) -> String { labels[key] ?? fallback }
        let main = NSMenu()
        func group(_ name:String) -> NSMenu {
            let root = NSMenuItem()
            let sub = NSMenu(title:name)
            root.submenu = sub
            main.addItem(root)
            return sub
        }
        let app = group("Taskloom")
        app.addItem(withTitle:l("about","About Taskloom"),action:#selector(NSApplication.orderFrontStandardAboutPanel(_:)),keyEquivalent:"")
        app.addItem(.separator())
        app.addItem(withTitle:l("hide","Hide Taskloom"),action:#selector(NSApplication.hide(_:)),keyEquivalent:"h")
        app.addItem(withTitle:l("quit","Quit Taskloom"),action:#selector(NSApplication.terminate(_:)),keyEquivalent:"q")
        let edit = group(l("edit","Edit"))
        for (title,action,key) in [(l("undo","Undo"),"undo:","z"),(l("redo","Redo"),"redo:","Z"),(l("cut","Cut"),"cut:","x"),
                                   (l("copy","Copy"),"copy:","c"),(l("paste","Paste"),"paste:","v"),(l("selectAll","Select All"),"selectAll:","a")] {
            edit.addItem(withTitle:title,action:Selector(action),keyEquivalent:key)
        }
        let win = group(l("window","Window"))
        win.addItem(withTitle:l("refresh","Rescan"),action:#selector(refresh),keyEquivalent:"r").target = self
        win.addItem(withTitle:l("minimize","Minimize"),action:#selector(NSWindow.performMiniaturize(_:)),keyEquivalent:"m")
        win.addItem(withTitle:l("close","Close"),action:#selector(NSWindow.performClose(_:)),keyEquivalent:"w")
        NSApp.windowsMenu = win
        NSApp.mainMenu = main
    }
}
let app = NSApplication.shared
private let host = Host()
app.setActivationPolicy(.regular)
app.delegate = host
app.run()
