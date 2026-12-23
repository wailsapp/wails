import AppKit
import ApplicationServices
func fail(_ message: String) -> Never { fputs(message + "\n", stderr); exit(2) }
guard CommandLine.arguments.count == 3, let pid = Int32(CommandLine.arguments[1]), CGPreflightScreenCaptureAccess(), NSWorkspace.shared.frontmostApplication?.processIdentifier == pid else { fail("Owned foreground and screen capture access required") }
let prefix = CommandLine.arguments[2]
let windows = CGWindowListCopyWindowInfo([.optionOnScreenOnly,.excludeDesktopElements], kCGNullWindowID) as? [[String: Any]] ?? []
var records = [[String: Any]]()
for window in windows {
    guard let owner = window[kCGWindowOwnerPID as String] as? NSNumber, let number = window[kCGWindowNumber as String] as? NSNumber else { continue }
    let bundle = NSRunningApplication(processIdentifier: owner.int32Value)?.bundleIdentifier ?? ""
    let fixture = owner.int32Value == pid && (window[kCGWindowLayer as String] as? NSNumber)?.intValue == 0
    let candidate = bundle == "com.apple.inputmethod.SCIM" || bundle.hasPrefix("com.apple.inputmethod.SCIM.")
    guard fixture || candidate else { continue }
    let path = prefix + (fixture ? "-fixture" : "-candidate") + "-\(number).png"
    let process = Process(); process.executableURL = URL(fileURLWithPath: "/usr/sbin/screencapture"); process.arguments = ["-x", "-l", number.stringValue, path]
    try process.run(); process.waitUntilExit(); guard process.terminationStatus == 0 else { fail("Owned window capture failed") }
    records.append(["kind": fixture ? "fixture" : "candidate", "bounds": window[kCGWindowBounds as String] ?? [:], "image": path, "bundle": bundle])
}
let result: [String: Any] = ["windows": records, "mainScreenHeight": NSScreen.screens.first?.frame.height ?? 0]
try JSONSerialization.data(withJSONObject: result, options: [.prettyPrinted,.sortedKeys]).write(to: URL(fileURLWithPath: prefix + ".json"))
