import AppKit
import ApplicationServices
func fail(_ message: String) -> Never { fputs(message + "\n", stderr); exit(2) }
guard CommandLine.arguments.count == 3, let pid = Int32(CommandLine.arguments[1]), AXIsProcessTrusted(), NSWorkspace.shared.frontmostApplication?.processIdentifier == pid else { fail("Owned foreground and accessibility access required") }
let name = CommandLine.arguments[2]
guard ["Select All", "Undo", "Redo"].contains(name) else { fail("Unsupported menu action") }
func attribute(_ item: AXUIElement, _ key: String) -> CFTypeRef? { var value: CFTypeRef?; AXUIElementCopyAttributeValue(item, key as CFString, &value); return value }
func find(_ item: AXUIElement, _ title: String, _ depth: Int = 0) -> AXUIElement? {
    if depth > 8 { return nil }
    if attribute(item, kAXTitleAttribute) as? String == title { return item }
    for child in attribute(item, kAXChildrenAttribute) as? [AXUIElement] ?? [] { if let found = find(child, title, depth + 1) { return found } }
    return nil
}
let app = AXUIElementCreateApplication(pid)
AXUIElementSetMessagingTimeout(app, 1)
guard let bar = attribute(app, kAXMenuBarAttribute), CFGetTypeID(bar) == AXUIElementGetTypeID() else { fail("No owned menu bar") }
let menuBar = unsafeBitCast(bar, to: AXUIElement.self)
guard let edit = find(menuBar, "Edit"), AXUIElementPerformAction(edit, kAXPressAction as CFString) == .success else { fail("Cannot open Edit menu") }
usleep(150000)
guard NSWorkspace.shared.frontmostApplication?.processIdentifier == pid, let item = find(edit, name), attribute(item, kAXEnabledAttribute) as? Bool == true else { fail("Menu item missing or disabled") }
guard AXUIElementPerformAction(item, kAXPressAction as CFString) == .success else { fail("Menu item action failed") }
print("Pressed Edit > \(name)")
