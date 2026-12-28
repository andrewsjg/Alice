#if os(macOS)
import AppKit
#endif
import SwiftUI
import UniformTypeIdentifiers

// The configuration screen: the saved configurations in the sidebar, the
// settings in tabs, the status line with Start below.
struct LauncherView: View {
    @Environment(LauncherModel.self) private var model
    @State private var confirmDelete = false
    @State private var deleting: String? // the configuration confirmDelete asks about
    @State private var newName = "" // typed in the Save As alert
    @State private var confirmReplace = false
    #if os(macOS)
    @FocusState private var listFocused: Bool
    #endif
    #if os(iOS)
    @State private var showAbout = false
    #endif

    private var title: String { model.name.isEmpty ? "Alice" : "Alice — \(model.name)" }

    var body: some View {
        @Bindable var model = model
        NavigationSplitView {
            configurations
                .overlay {
                    if model.saved.isEmpty {
                        ContentUnavailableView("No Configurations", systemImage: "tray",
                                               description: Text("Set up a machine, then save it."))
                    }
                }
                .safeAreaInset(edge: .bottom, spacing: 0) {
                    if model.unsaved { saveBar }
                }
                .toolbar {
                    ToolbarItem(placement: .primaryAction) {
                        Button("New Configuration", systemImage: "plus") { model.newConfiguration() }
                            .help("New configuration")
                    }
                }
            #if os(macOS)
            .navigationSplitViewColumnWidth(min: 190, ideal: 220)
            #else
            .navigationSplitViewColumnWidth(min: 300, ideal: 320)
            #endif
            .navigationTitle("Configurations")
        } detail: {
            VStack(spacing: 0) {
                #if os(macOS)
                TabView(selection: $model.tab) {
                    ForEach(LauncherModel.Tab.allCases) { t in
                        tabContent(t).tabItem { Text(t.rawValue) }.tag(t)
                    }
                }
                .padding([.horizontal, .top])
                #else
                // A segmented control rather than the iPad's tab bar, which
                // hid the last three tabs behind a ›. In two rows where one
                // would cut the names short.
                ViewThatFits(in: .horizontal) {
                    tabPicker(LauncherModel.Tab.allCases[...])
                    VStack(spacing: 6) {
                        tabPicker(LauncherModel.Tab.allCases.prefix(4))
                        tabPicker(LauncherModel.Tab.allCases.dropFirst(4))
                    }
                }
                .padding(.horizontal, 20).padding(.top, 4).padding(.bottom, 8)
                tabContent(model.tab)
                #endif
                Divider().padding(.top, 10)
                HStack(alignment: .center) {
                    // The status is a quiet note, unless it is an error.
                    Group {
                        if model.statusIsError {
                            Label(model.status, systemImage: "exclamationmark.triangle.fill")
                                .foregroundStyle(.red)
                        } else {
                            Text(model.status).foregroundStyle(.secondary)
                        }
                    }
                    .font(.callout)
                    .lineLimit(3)
                    .textSelection(.enabled)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    #if os(macOS)
                    Button("Quit", systemImage: "power") { NSApp.terminate(nil) }
                        .controlSize(.large)
                    #endif
                    Button { model.start() } label: {
                        Label("Start", systemImage: "play.fill").padding(.horizontal, 8)
                    }
                    .buttonStyle(.borderedProminent)
                    .keyboardShortcut(.defaultAction)
                    .controlSize(.large)
                    .disabled(model.running)
                }
                .padding()
            }
            // The logo stands in for the title, which still names the window
            // (to VoiceOver, and in the Mac's Window menu).
            .navigationTitle(title)
            .toolbar {
                ToolbarItem(placement: .principal) {
                    Logo()
                        .frame(height: 26)
                        .accessibilityLabel(title)
                        .accessibilityAddTraits(.isHeader)
                }
            }
            #if os(iOS)
            // The iPad has no app menu for About: it is here.
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .primaryAction) {
                    Button("About Alice", systemImage: "info.circle") { showAbout = true }
                }
            }
            .sheet(isPresented: $showAbout) { AboutView() }
            #endif
        }
        #if os(macOS)
        .task { await saveTabShots(model) }
        #endif
        // Alerts, not confirmationDialogs, which on the iPad show neither
        // their title nor Cancel.
        .alert("Delete “\(deleting ?? "")”?", isPresented: $confirmDelete) {
            Button("Delete", role: .destructive) {
                if let n = deleting { model.delete(n) }
            }
            Button("Cancel", role: .cancel) {}
        }
        .alert("Save Configuration As", isPresented: $model.naming) {
            TextField("Name", text: $newName)
            Button("Save") {
                // The Mac's and iPad's files are the same whatever the case.
                let there = model.saved.first { $0.caseInsensitiveCompare(newName) == .orderedSame }
                newName = there ?? newName
                if there != nil && there != model.name {
                    confirmReplace = true
                } else {
                    model.save(as: newName)
                }
            }
            Button("Cancel", role: .cancel) {}
        }
        .onChange(of: model.naming) { _, asking in
            if asking { newName = model.name }
        }
        .alert("Replace “\(newName)”?", isPresented: $confirmReplace) {
            Button("Replace", role: .destructive) { model.save(as: newName) }
            Button("Cancel", role: .cancel) {}
        } message: {
            Text("There is already a configuration with this name. Its settings will be lost.")
        }
    }
}

extension LauncherView {
    @ViewBuilder
    private func tabContent(_ t: LauncherModel.Tab) -> some View {
        switch t {
        case .machine: MachineTab()
        case .memory: MemoryTab()
        case .floppies: FloppyTab()
        case .hardDisks: HardDiskTab()
        case .whdload: WHDLoadTab()
        case .ports: PortsTab()
        case .general: GeneralTab()
        }
    }

    // configurations is the saved configurations: a click or tap loads one
    // (a double-click on the Mac starts it), and the one loaded has a tick.
    private var configurations: some View {
        List {
            #if os(macOS)
            Section("Configurations") { rows }
            #else
            rows // the navigation title is their heading
            #endif
        }
        #if os(macOS)
        // Without a List selection, whose highlight would double the tick,
        // the arrow keys are handled here.
        .focusable()
        .focusEffectDisabled()
        .focused($listFocused)
        .onMoveCommand(perform: move)
        #else
        .listStyle(.plain)
        #endif
    }

    private var rows: some View {
        ForEach(model.saved, id: \.self) { name in
            Button {
                model.load(name)
                #if os(macOS)
                listFocused = true
                #endif
            } label: {
                ConfigRow(name: name)
            }
            .buttonStyle(.plain)
            .accessibilityAddTraits(name == model.name ? .isSelected : [])
            .listRowSeparator(.visible)
            #if os(macOS)
            .simultaneousGesture(TapGesture(count: 2).onEnded { start(name) })
            #else
            .swipeActions {
                Button("Delete", systemImage: "trash", role: .destructive) { confirmDeleting(name) }
            }
            #endif
            .contextMenu {
                Button("Start", systemImage: "play.fill") { start(name) }
                Button("Save As…", systemImage: "plus.square.on.square") {
                    model.load(name)
                    model.naming = true
                }
                Button("Delete…", systemImage: "trash", role: .destructive) { confirmDeleting(name) }
            }
        }
    }

    #if os(iOS)
    // tabPicker chooses among some of the tabs.
    private func tabPicker(_ tabs: ArraySlice<LauncherModel.Tab>) -> some View {
        @Bindable var model = model
        return Picker("Settings", selection: $model.tab) {
            ForEach(tabs) { t in
                Text(t.rawValue).tag(t)
            }
        }
        .pickerStyle(.segmented)
    }
    #endif

    // saveBar is below the list while there is something to save.
    private var saveBar: some View {
        VStack(spacing: 0) {
            Divider()
            ViewThatFits(in: .horizontal) { // the Mac's sidebar is narrower
                HStack(spacing: 8) {
                    Text(model.name.isEmpty ? "Not saved" : "Unsaved")
                        .font(.callout).foregroundStyle(.secondary)
                    Spacer(minLength: 0)
                    saveButtons
                }
                HStack(spacing: 8) {
                    Spacer(minLength: 0)
                    saveButtons
                }
            }
            .lineLimit(1)
            .padding(12)
        }
        .background(.bar)
    }

    @ViewBuilder
    private var saveButtons: some View {
        if model.name.isEmpty {
            Button("Save…") { model.save() }.buttonStyle(BarButton(prominent: true))
        } else {
            Button("Save As…") { model.naming = true }.buttonStyle(BarButton())
            Button("Save") { model.save() }.buttonStyle(BarButton(prominent: true))
        }
    }

    private func start(_ name: String) {
        model.load(name)
        model.start()
    }

    #if os(macOS)
    private func move(_ direction: MoveCommandDirection) {
        guard direction == .up || direction == .down, !model.saved.isEmpty else { return }
        let last = model.saved.count - 1
        guard let i = model.saved.firstIndex(of: model.name) else {
            model.load(model.saved[direction == .down ? 0 : last])
            return
        }
        model.load(model.saved[min(max(i + (direction == .down ? 1 : -1), 0), last)])
    }
    #endif

    private func confirmDeleting(_ n: String) {
        deleting = n
        confirmDelete = true
    }
}

// ConfigRow is a saved configuration in the list: its name, its model and
// Kickstart, and a tick if it is the one loaded.
struct ConfigRow: View {
    @Environment(LauncherModel.self) private var model
    let name: String

    var body: some View {
        let loaded = name == model.name
        HStack(spacing: 8) {
            VStack(alignment: .leading, spacing: 2) {
                Text(name)
                    .fontWeight(loaded ? .semibold : .regular)
                    .lineLimit(1)
                if let line = model.summaries[name]?.line, !line.isEmpty {
                    Text(line).font(.caption).foregroundStyle(.secondary).lineLimit(1)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            if loaded {
                Image(systemName: "checkmark")
                    .fontWeight(.semibold)
                    .foregroundStyle(Color.accentColor)
                    .accessibilityHidden(true) // the row is marked selected
            }
        }
        .padding(.vertical, 4)
        .contentShape(Rectangle())
    }
}

// displayName is how a file in the settings is shown: its name, and for
// a disk inside a zip ("games.zip#Disk 1.adf") that disk's, with the zip's.
func displayName(_ path: String) -> String {
    let parts = path.split(separator: "#", maxSplits: 1).map(String.init)
    let file = (parts.first.map { ($0 as NSString).lastPathComponent }) ?? path
    if parts.count == 2 {
        return "\((parts[1] as NSString).lastPathComponent) (in \(file))"
    }
    return file
}

// MARK: - Controls

// BarButton is the save bar's buttons: a capsule, filled with
// the accent colour when prominent, else tinted. (The iPad's sidebar
// drew .bordered buttons with no bezel at all.)
struct BarButton: ButtonStyle {
    var prominent = false
    @Environment(\.isEnabled) private var enabled

    func makeBody(configuration: Configuration) -> some View {
        let tint = Color.accentColor
        configuration.label
            .font(.subheadline.weight(.medium))
            .foregroundStyle(prominent ? .white : tint)
            .padding(.horizontal, 12)
            .padding(.vertical, 7)
            .background(prominent ? tint : tint.opacity(0.12), in: Capsule())
            .opacity(enabled ? (configuration.isPressed ? 0.7 : 1) : 0.4)
            .contentShape(Capsule())
    }
}

// Logo is the A and its three lights, for a light or dark background: from
// the iPad app's asset catalog, whose drawings scripts/macos-app.sh puts in
// the Mac app as they are (compiling a catalog takes the whole of Xcode).
struct Logo: View {
    #if os(macOS)
    @Environment(\.colorScheme) private var scheme

    var body: some View {
        if let logo = NSImage(named: scheme == .dark ? "logo-dark" : "logo-light") {
            Image(nsImage: logo).resizable().scaledToFit()
        } else {
            Text("Alice").font(.headline) // run outside the app bundle
        }
    }
    #else
    var body: some View {
        Image("Logo").resizable().scaledToFit()
    }
    #endif
}

// SettingsForm is a tab's settings, in two halves: one form, or on a Mac
// window with the room, two side by side. (macOS stops a grouped form
// growing at some 700 points, and wider rows would put the settings far
// from their names.)
struct SettingsForm<First: View, Second: View>: View {
    @ViewBuilder let first: First
    @ViewBuilder let and: Second

    #if os(macOS)
    // Two columns fit from twice the width the widest rows need (the
    // models, the hard disk buttons), and grow no further than the forms do.
    private let twoColumns: CGFloat = 1220
    private let widest: CGFloat = 1440

    var body: some View {
        GeometryReader { g in
            Group {
                if g.size.width >= twoColumns {
                    HStack(spacing: 0) {
                        Form { first }
                        Form { and }
                    }
                    .frame(maxWidth: widest)
                } else {
                    Form {
                        first
                        and
                    }
                }
            }
            .formStyle(.grouped)
            .scrollContentBackground(.hidden) // it would end at the columns' edges
            .frame(maxWidth: .infinity, maxHeight: .infinity)
        }
    }
    #else
    // On iOS a row's buttons need a style of their own to be tapped one at
    // a time (plain ones all fire together: Choose… with Clear, every model
    // at once), and their icons one too (InlineLabel).
    var body: some View {
        Form {
            first
            and
        }
        .formStyle(.grouped).buttonStyle(.bordered).labelStyle(InlineLabel())
    }
    #endif
}

#if !os(macOS)
// InlineLabel is a button's icon and title side by side. An iOS Form lays
// out a row holding a standard Label as a list item with an icon: the row
// grew tall, and a disabled button's title stayed dark.
struct InlineLabel: LabelStyle {
    func makeBody(configuration: Configuration) -> some View {
        HStack(spacing: 6) {
            configuration.icon
            configuration.title
        }
    }
}
#endif

// Choice is a pop-up menu of values with their labels. A value from a
// settings file that isn't on the menu is shown as it is.
struct Choice<T: Hashable>: View {
    let title: String
    @Binding var value: T
    let options: [(String, T)]
    var other: (T) -> String = { "\($0)" }

    var body: some View {
        Picker(title, selection: $value) {
            ForEach(options, id: \.1) { label, v in
                Text(label).tag(v)
            }
            if !options.contains(where: { $0.1 == value }) {
                Text(other(value)).tag(value)
            }
        }
    }
}

// FileRow shows a file or folder with Choose… and Clear, and takes one
// dropped from the Finder.
struct FileRow: View {
    @Environment(LauncherModel.self) private var model
    let title: String
    let target: String
    let path: String
    var folder = false
    var types: [String] = []
    var empty = "None"
    let clear: () -> Void

    var body: some View {
        LabeledContent(title) {
            HStack {
                // Its name; the whole path on hovering (Mac) or touching
                // and holding (iPad).
                Text(path.isEmpty ? empty : displayName(path))
                    .foregroundStyle(path.isEmpty ? .secondary : .primary)
                    .lineLimit(1).truncationMode(.middle)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .help(path)
                    .accessibilityValue(path)
                    #if !os(macOS)
                    .contextMenu {
                        if !path.isEmpty {
                            Text(path)
                            Button("Copy Path", systemImage: "doc.on.doc") { UIPasteboard.general.string = path }
                        }
                    }
                    #endif
                Group { // the name gives way, not the buttons
                    Button("Choose…", systemImage: "folder") {
                        chooseFile(title: title, folder: folder, types: types, start: path) { url in
                            model.choose(target, url)
                        }
                    }
                    Button("Clear", systemImage: "xmark.circle", action: clear).disabled(path.isEmpty)
                }
                .fixedSize()
            }
        }
        .dropDestination(for: URL.self) { urls, _ in
            guard let url = urls.first else { return false }
            model.choose(target, url)
            return true
        }
    }
}

let romTypes = ["rom", "bin"]
let diskTypes = ["adf", "ipf", "zip", "adz", "gz"]
let hdfTypes = ["hdf", "hdz"]
let whdloadTypes = ["lha", "lzh", "slave"]

#if os(macOS)
// chooseFile asks for a file (of these extensions) or a folder, and gives
// it to then, or calls cancelled. (The iPad app's shows the document
// picker.)
@MainActor
func chooseFile(title: String, folder: Bool, types: [String] = [], start: String = "",
                cancelled: () -> Void = {}, then: (URL) -> Void) {
    if let url = openPanel(title: title, folder: folder, types: types, start: start) {
        then(url)
    } else {
        cancelled()
    }
}

// chooseNewFile asks where to save a new file, suggesting name, and gives
// the place to then. (The iPad app's puts it in Documents.)
@MainActor
func chooseNewFile(title: String, name: String, then: (URL) -> Void) {
    let p = NSSavePanel()
    p.title = title
    p.message = title
    p.nameFieldStringValue = name
    p.canCreateDirectories = true
    if p.runModal() == .OK, let url = p.url {
        then(url)
    }
}

// openPanel asks for a file (of these extensions) or a folder.
@MainActor
func openPanel(title: String, folder: Bool, types: [String] = [], start: String = "") -> URL? {
    let p = NSOpenPanel()
    p.title = title
    p.message = title
    p.canChooseFiles = !folder
    p.canChooseDirectories = folder
    p.allowsMultipleSelection = false
    if !types.isEmpty {
        p.allowedContentTypes = types.compactMap { UTType(filenameExtension: $0) }
        p.allowsOtherFileTypes = true
    }
    if !start.isEmpty {
        let url = URL(fileURLWithPath: start)
        p.directoryURL = folder ? url : url.deletingLastPathComponent()
    }
    return p.runModal() == .OK ? p.url : nil
}
#endif

struct Note: View {
    let text: String
    init(_ text: String) { self.text = text }
    var body: some View {
        Text(text).font(.callout).foregroundStyle(.secondary)
            .multilineTextAlignment(.leading)
            .frame(maxWidth: .infinity, alignment: .leading)
            .fixedSize(horizontal: false, vertical: true)
    }
}

/// Something missing that only some games need: milder than a Warning.
struct Caution: View {
    let text: String
    init(_ text: String) { self.text = text }
    var body: some View {
        Label {
            Text(text)
        } icon: {
            Image(systemName: "exclamationmark.triangle").foregroundStyle(.orange)
        }
        .font(.callout)
        .fixedSize(horizontal: false, vertical: true)
    }
}

struct Warning: View {
    let text: String
    init(_ text: String) { self.text = text }
    var body: some View {
        Label(text, systemImage: "exclamationmark.triangle.fill")
            .foregroundStyle(.red).font(.callout)
            .fixedSize(horizontal: false, vertical: true)
    }
}
