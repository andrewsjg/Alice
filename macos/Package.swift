// swift-tools-version:5.10
// Alice's native configuration screen for macOS. scripts/macos-app.sh
// builds it as Alice.app's executable, with the blitterbox binary beside
// it; it asks blitterbox --launcher-api for everything about settings and
// starts the machine as a blitterbox run.
import PackageDescription

let package = Package(
    name: "AliceLauncher",
    platforms: [.macOS(.v14)],
    targets: [
        .executableTarget(name: "AliceLauncher", path: "Sources/AliceLauncher")
    ]
)
