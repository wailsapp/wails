import AppKit
import ApplicationServices
import Carbon

func fail(_ message: String) -> Never { fputs(message + "\n", stderr); exit(2) }
func attribute(_ element: AXUIElement, _ name: String) -> CFTypeRef? {
    var value: CFTypeRef?
    return AXUIElementCopyAttributeValue(element, name as CFString, &value) == .success ? value : nil
}
func selectedSource() -> String? {
    guard let source = TISCopyCurrentKeyboardInputSource()?.takeRetainedValue(),
          let value = TISGetInputSourceProperty(source, kTISPropertyInputSourceID) else { return nil }
    return Unmanaged<CFString>.fromOpaque(value).takeUnretainedValue() as String
}
func save(_ value: [String: Any], _ url: URL) throws {
    try JSONSerialization.data(withJSONObject: value, options: [.prettyPrinted, .sortedKeys]).write(to: url, options: .atomic)
}
guard CommandLine.arguments.count >= 2,
      let original = NSWorkspace.shared.frontmostApplication else { fail("A foreground application is required") }
let originalPID = original.processIdentifier
let originalAX = AXUIElementCreateApplication(originalPID)
AXUIElementSetMessagingTimeout(originalAX, 1)
if CommandLine.arguments[1] == "--plan" {
    var probe: CFTypeRef?
    let result = AXUIElementCopyAttributeValue(originalAX, kAXFocusedWindowAttribute as CFString, &probe)
    let windows = attribute(originalAX, kAXWindowsAttribute) as? [AXUIElement]
    print("{\"foregroundPID\":\(originalPID),\"accessibilityTrusted\":\(AXIsProcessTrusted()),\"focusedWindowResult\":\(result.rawValue),\"opaqueWindowCount\":\(windows?.count ?? -1),\"selectedSourceAvailable\":\(selectedSource() != nil),\"mutations\":0}")
    exit(0)
}
var originalValue: CFTypeRef?
let originalStatus = AXUIElementCopyAttributeValue(originalAX, kAXFocusedWindowAttribute as CFString, &originalValue)
guard originalStatus == .success || originalStatus == .noValue,
      (originalValue == nil || CFGetTypeID(originalValue!) == AXUIElementGetTypeID()),
      let originalSource = selectedSource(),
      let originalWindowValues = attribute(originalAX, kAXWindowsAttribute) as? [AXUIElement] else {
    fail("Original opaque window inventory and selected input source are required")
}
let originalWindow: AXUIElement? = originalValue.map { unsafeBitCast($0, to: AXUIElement.self) }
func originalWindowsUnchanged() -> Bool {
    guard let current = attribute(originalAX, kAXWindowsAttribute) as? [AXUIElement] else { return false }
    return current.count == originalWindowValues.count && originalWindowValues.allSatisfy { old in current.contains { CFEqual(old, $0) } }
}
guard CommandLine.arguments.count == 4, CommandLine.arguments[1] == "--hold" else {
    fail("usage: foreground --plan | --hold NEW_OWNED_DIRECTORY EXPECTED_OWNED_EXECUTABLE")
}
let directory = URL(fileURLWithPath: CommandLine.arguments[2])
let executable = CommandLine.arguments[3]
let request = directory.appendingPathComponent("restore-request.json")
let receipt = directory.appendingPathComponent("foreground-restoration.json")
guard !FileManager.default.fileExists(atPath: request.path),
      !FileManager.default.fileExists(atPath: receipt.path) else { fail("Fresh exclusive control paths required") }
try save(["foregroundPID": originalPID, "hadFocusedWindow": originalWindow != nil, "originalWindowCount": originalWindowValues.count, "mutations": 0], directory.appendingPathComponent("foreground-ready.json"))
let deadline = Date().addingTimeInterval(180)
var independentForeground = false
var observedOwned = false
while !FileManager.default.fileExists(atPath: request.path) && Date() < deadline {
    RunLoop.main.run(until: Date().addingTimeInterval(0.1))
    let ownedFile = directory.appendingPathComponent("owned-pid.json")
    if let data = try? Data(contentsOf: ownedFile),
       let state = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
       let owned = state["pid"] as? Int32 {
        let front = NSWorkspace.shared.frontmostApplication?.processIdentifier
        if front == owned { observedOwned = true }
        if (observedOwned && front != owned) || (front != owned && front != originalPID) {
            independentForeground = true
            try save(["independentForeground": true, "activationRequests": 0], directory.appendingPathComponent("guard-failure.json"))
        }
    }
}
guard let data = try? Data(contentsOf: request),
      let command = try JSONSerialization.jsonObject(with: data) as? [String: Any],
      command["sourceTransactionRestored"] as? Bool == true,
      let owned = command["ownedPID"] as? Int32,
      selectedSource() == originalSource else { fail("Restored source and owned restoration request required; original reference retained until exit") }
RunLoop.main.run(until: Date().addingTimeInterval(0.05))
let front = NSWorkspace.shared.frontmostApplication?.processIdentifier
guard !independentForeground, front == originalPID || front == owned else { fail("Foreground changed independently; refusing activation") }
if let running = NSRunningApplication(processIdentifier: owned) {
    guard running.executableURL?.path == executable else { fail("Owned process identity changed") }
}
guard NSRunningApplication(processIdentifier: originalPID)?.isTerminated == false,
      originalWindowsUnchanged() else { fail("Original application/window inventory changed independently") }
var currentOriginalValue: CFTypeRef?
let currentOriginalStatus = AXUIElementCopyAttributeValue(originalAX, kAXFocusedWindowAttribute as CFString, &currentOriginalValue)
let focusUnchanged: Bool
if let originalWindow = originalWindow, let currentOriginalValue = currentOriginalValue {
    focusUnchanged = currentOriginalStatus == .success && CFEqual(originalWindow, currentOriginalValue)
} else {
    focusUnchanged = originalWindow == nil && currentOriginalStatus == .noValue
}
guard focusUnchanged else { fail("Original focused window changed independently; refusing activation") }
if let window = originalWindow {
    guard attribute(window, kAXRoleAttribute) as? String == kAXWindowRole,
          AXUIElementPerformAction(window, kAXRaiseAction as CFString) == .success else { fail("Original opaque window raise failed") }
}
_ = original.activate(options: [])
let until = Date().addingTimeInterval(3)
var restored = false
repeat {
    if NSWorkspace.shared.frontmostApplication?.processIdentifier == originalPID {
        var focused: CFTypeRef?
        let status = AXUIElementCopyAttributeValue(originalAX, kAXFocusedWindowAttribute as CFString, &focused)
        if let window = originalWindow, let focused = focused {
            restored = status == .success && CFEqual(focused, window)
        } else {
            restored = originalWindow == nil && status == .noValue
        }
        restored = restored && originalWindowsUnchanged()
    }
    if restored { break }
    RunLoop.main.run(until: Date().addingTimeInterval(0.05))
} while Date() < until
try save(["originalPID": originalPID, "exactOriginalWindowRestored": restored, "selectedSourceRestored": selectedSource() == originalSource], receipt)
guard restored else { fail("Exact original opaque foreground window was not restored") }
