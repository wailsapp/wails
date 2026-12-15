// Run under the authorized audit controller against its owned foreground fixture.
import AppKit
import ApplicationServices

func fail(_ message: String) -> Never { fputs(message + "\n", stderr); exit(1) }
guard CommandLine.arguments.count == 3,
      let pid = Int32(CommandLine.arguments[1]), pid > 0,
      ["collections", "controls"].contains(CommandLine.arguments[2]), AXIsProcessTrusted()
else { fail("Usage: attributes OWNED_PID collections|controls; Accessibility access required") }
let mode = CommandLine.arguments[2]
let app = AXUIElementCreateApplication(pid)
AXUIElementSetMessagingTimeout(app, 2)
func get(_ element: AXUIElement, _ key: String) -> CFTypeRef? {
    var value: CFTypeRef?
    return AXUIElementCopyAttributeValue(element, key as CFString, &value) == .success ? value : nil
}
func guardForeground() {
    guard NSWorkspace.shared.frontmostApplication?.processIdentifier == pid else { fail("Owned fixture is not foreground") }
}
guardForeground()
let expectedTitle = mode == "collections" ? "FluidUI collection reader check" : "FluidUI screen reader check"
guard let windows = get(app, "AXWindows") as? [AXUIElement],
      windows.contains(where: { get($0, "AXTitle") as? String == expectedTitle })
else { fail("Expected synthetic fixture window is absent") }
var budget = 512
func find(_ element: AXUIElement, _ match: (AXUIElement) -> Bool, _ depth: Int = 0) -> AXUIElement? {
    guard budget > 0, depth <= 12 else { return nil }
    budget -= 1
    if match(element) { return element }
    for child in get(element, "AXChildren") as? [AXUIElement] ?? [] {
        if let found = find(child, match, depth + 1) { return found }
    }
    return nil
}
func named(_ name: String, _ role: String) -> AXUIElement {
    budget = 512
    guard let element = find(app, { get($0, "AXRole") as? String == role &&
        (get($0, "AXDescription") as? String == name || get($0, "AXTitle") as? String == name) })
    else { fail("Synthetic control missing: " + name) }
    return element
}
var observations: [[String: Any]] = []
func checkWritable(_ element: AXUIElement, _ key: String, _ expected: Bool) {
    var writable = DarwinBoolean(false)
    let error = AXUIElementIsAttributeSettable(element, key as CFString, &writable)
    observations.append(["attribute": key, "settableError": error.rawValue, "writable": writable.boolValue])
    guard writable.boolValue == expected,
          !expected || error == .success else { fail("Incorrect write permission: " + key) }
}
@discardableResult
func set(_ element: AXUIElement, _ key: String, _ value: CFTypeRef) -> AXError {
    guardForeground()
    return AXUIElementSetAttributeValue(element, key as CFString, value)
}
func waitFor(_ description: String, _ condition: () -> Bool) {
    let deadline = Date().addingTimeInterval(2)
    while !condition() {
        if Date() > deadline { fail("Timed out: " + description) }
        Thread.sleep(forTimeInterval: 0.02)
    }
}
if mode == "collections" {
    let outline = named("Audit projects", "AXOutline")
    guard let rows = get(outline, "AXRows") as? [AXUIElement], let root = rows.first else { fail("Outline rows absent") }
    checkWritable(root, "AXDisclosing", true)
    guard set(root, "AXDisclosing", kCFBooleanTrue) == .success else { fail("Expand request rejected") }
    waitFor("expanded child") { (get(outline, "AXRows") as? [AXUIElement] ?? []).count > 2 }
    let row = (get(outline, "AXRows") as! [AXUIElement])[1]
    checkWritable(row, "AXFocused", false)
    checkWritable(row, "AXSelected", true)
    checkWritable(row, "AXValue", false)
    checkWritable(row, "AXUnknown", false)
    checkWritable(outline, "AXFocused", true)
    guard set(outline, "AXFocused", kCFBooleanTrue) == .success else { fail("Outline focus rejected") }
    waitFor("outline focus") { get(outline, "AXFocused") as? Bool == true }
    let beforeSelection = (get(outline, "AXSelectedRows") as? [AXUIElement] ?? []).map { CFHash($0) }
    let rejectedStatus = set(row, "AXFocused", kCFBooleanTrue)
    Thread.sleep(forTimeInterval: 0.15)
    guard get(row, "AXFocused") as? Bool != true,
          get(outline, "AXFocused") as? Bool == true,
          (get(outline, "AXSelectedRows") as? [AXUIElement] ?? []).map({ CFHash($0) }) == beforeSelection
    else { fail("Read-only row focus changed native focus or selection") }
    observations.append(["rejectedRowFocusStatus": rejectedStatus.rawValue])
    guard set(row, "AXSelected", kCFBooleanTrue) == .success else { fail("Row selection rejected") }
    waitFor("selected row") { get(row, "AXSelected") as? Bool == true }
    guard let selected = get(outline, "AXSelectedRows") as? [AXUIElement], selected.count == 1,
          CFEqual(selected[0], row) else { fail("Selected row reference disagrees") }
} else {
    let input = named("Audit name", "AXTextField")
    guard let original = get(input, "AXValue") as? String else { fail("Input value absent") }
    for key in ["AXFocused", "AXValue", "AXSelectedTextRange", "AXSelectedText"] { checkWritable(input, key, true) }
    for key in ["AXTitle", "AXUnknown", "AXARIASetSize"] { checkWritable(input, key, false) }
    guard set(input, "AXFocused", kCFBooleanTrue) == .success,
          set(input, "AXValue", "AX permission check" as CFString) == .success else { fail("Input edit rejected") }
    waitFor("text value") { get(input, "AXValue") as? String == "AX permission check" }
    var range = CFRange(location: 0, length: 2)
    guard let value = AXValueCreate(.cfRange, &range), set(input, "AXSelectedTextRange", value) == .success else { fail("Text selection rejected") }
    waitFor("text selection") { get(input, "AXSelectedText") as? String == "AX" }
    guard set(input, "AXSelectedText", "Go" as CFString) == .success else { fail("Replacement rejected") }
    waitFor("replaced text") { get(input, "AXValue") as? String == "Go permission check" }
    guard set(input, "AXValue", original as CFString) == .success else { fail("Synthetic input restoration rejected") }
    waitFor("restored input") { get(input, "AXValue") as? String == original }
    let slider = named("Output volume", "AXSlider")
    checkWritable(slider, "AXValue", true)
    checkWritable(slider, "AXMinValue", false)
    guard let originalNumber = get(slider, "AXValue") as? NSNumber,
          set(slider, "AXValue", NSNumber(value: 55)) == .success else { fail("Numeric value rejected") }
    waitFor("numeric value") { (get(slider, "AXValue") as? NSNumber)?.intValue == 55 }
    guard set(slider, "AXValue", originalNumber) == .success else { fail("Numeric restoration rejected") }
    waitFor("restored numeric value") { get(slider, "AXValue") as? NSNumber == originalNumber }
}
guardForeground()
let data = try JSONSerialization.data(withJSONObject: ["mode": mode, "pid": pid, "passed": true, "observations": observations], options: [.prettyPrinted, .sortedKeys])
print(String(data: data, encoding: .utf8)!)
