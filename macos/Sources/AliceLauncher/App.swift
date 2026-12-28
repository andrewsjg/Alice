import AppKit
import SwiftUI

@main
struct AliceApp: App {
    @NSApplicationDelegateAdaptor(AppDelegate.self) var delegate
    @State private var model = LauncherModel()

    var body: some Scene {
        Window("Alice", id: "launcher") {
            LauncherView()
                .environment(model)
                .frame(minWidth: 860, minHeight: 560)
        }
        .defaultSize(width: 920, height: 700)
        .windowResizability(.contentMinSize)
        .windowToolbarStyle(.unified(showsTitle: false)) // the logo is there instead
        .commands {
            CommandGroup(replacing: .newItem) {
                Button("New Configuration", systemImage: "plus") { model.newConfiguration() }
                    .keyboardShortcut("n")
            }
            CommandGroup(replacing: .saveItem) {
                Button("Save Configuration", systemImage: "square.and.arrow.down") { model.save() }
                    .keyboardShortcut("s")
                Button("Save Configuration As…", systemImage: "plus.square.on.square") { model.naming = true }
                    .keyboardShortcut("s", modifiers: [.command, .shift])
            }
        }
    }
}

final class AppDelegate: NSObject, NSApplicationDelegate {
    func applicationWillFinishLaunching(_ notification: Notification) {
        signal(SIGPIPE, SIG_IGN) // an alice that has gone away is an error, not a crash
    }

    func applicationShouldTerminateAfterLastWindowClosed(_ sender: NSApplication) -> Bool {
        // Hiding the window while the machine runs isn't closing it.
        NSApp.activationPolicy() == .regular
    }
}
