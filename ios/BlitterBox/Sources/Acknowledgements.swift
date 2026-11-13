// The About sheet: BlitterBox's version and the licences of the software
// it is made with (Acknowledgements.txt, written by scripts/ios-framework.sh),
// whose notices the BSD and Apache licences ask a binary to carry.
import SwiftUI

struct AboutView: View {
    @Environment(\.dismiss) private var dismiss

    private let version = Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String ?? ""
    private let build = Bundle.main.infoDictionary?["CFBundleVersion"] as? String ?? ""
    private let acknowledgements = Bundle.main.url(forResource: "Acknowledgements", withExtension: "txt")
        .flatMap { try? String(contentsOf: $0, encoding: .utf8) } ?? ""

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 16) {
                    Text("BlitterBox \(version) (\(build))").font(.title2.weight(.semibold))
                    Text("An emulator of the Commodore Amiga. Amiga is a trademark of its owners; BlitterBox is not affiliated with them. It comes with AROS, the free replacement for Kickstart; for Workbench and games, use your own Kickstart ROM and Amiga software.")
                        .foregroundStyle(.secondary)
                    Divider()
                    Text(acknowledgements)
                        .font(.system(.caption, design: .monospaced))
                        .textSelection(.enabled)
                }
                .padding()
                .frame(maxWidth: .infinity, alignment: .leading)
            }
            .navigationTitle("About BlitterBox")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .confirmationAction) {
                    Button("Done") { dismiss() }
                }
            }
        }
    }
}
