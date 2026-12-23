import AppKit
import MetalKit

@MainActor
final class GlassMetalView: MTKView {
    weak var renderer: GlassRenderer?
    private var tracking: NSTrackingArea?
    override var isFlipped: Bool { true }
    override func viewDidMoveToWindow() {
        super.viewDidMoveToWindow()
        NotificationCenter.default.removeObserver(self,name: NSWindow.didResignKeyNotification,object: nil)
        if let window {
            NotificationCenter.default.addObserver(self,selector: #selector(clearInteraction),name: NSWindow.didResignKeyNotification,object: window)
        }
        clearInteraction()
    }
    @objc private func clearInteraction() { renderer?.pointer = .zero }
    override func updateTrackingAreas() {
        if let tracking { removeTrackingArea(tracking) }
        tracking = NSTrackingArea(rect: bounds, options: [.activeInKeyWindow,.mouseMoved,.mouseEnteredAndExited,.inVisibleRect], owner: self)
        addTrackingArea(tracking!)
        super.updateTrackingAreas()
    }
    override func mouseMoved(with event: NSEvent) {
        let point = convert(event.locationInWindow, from: nil)
        renderer?.pointer.x = Float((point.x/bounds.width-0.5)*2)
        renderer?.pointer.y = Float((point.y/bounds.height-0.5)*2)
        renderer?.pointer.z = 1
    }
    override func mouseExited(with event: NSEvent) { clearInteraction() }
    override func mouseDown(with event: NSEvent) { mouseMoved(with: event); renderer?.pointer.w = 1 }
    override func mouseUp(with event: NSEvent) { renderer?.pointer.w = 0 }
}

/// Crisp foreground content is drawn after Metal by ordinary AppKit compositing.
@MainActor
final class GlassForeground: NSView {
    var regions: [GlassRegion] = [] { didSet { needsDisplay = true } }
    var showIcons = true
    override var isFlipped: Bool { true }
    override func hitTest(_ point: NSPoint) -> NSView? { nil }
    override func draw(_ dirtyRect: NSRect) {
        guard showIcons else { return }
        NSColor(calibratedWhite: 0.035, alpha: 1).set()
        for (index, region) in regions.enumerated() {
            let b = region.bounds
            let side = min(b.width,b.height)*0.46
            let x = b.midX-side/2, y = b.midY-side/2
            let path = NSBezierPath()
            func point(_ a: CGFloat, _ b: CGFloat) -> CGPoint { CGPoint(x: x+a*side,y: y+b*side) }
            if index == 0 {
                path.move(to: point(0.08,0.62))
                path.curve(to: point(0.58,0.48),controlPoint1: point(0.72,-0.06),controlPoint2: point(0.92,-0.05))
                path.curve(to: point(0.68,0.55),controlPoint1: point(0.05,1.18),controlPoint2: point(0.38,0.87))
                path.curve(to: point(0.82,0.81),controlPoint1: point(0.99,0.28),controlPoint2: point(0.96,0.61))
                path.curve(to: point(0.95,0.9),controlPoint1: point(0.72,1.06),controlPoint2: point(0.84,0.99))
                path.lineWidth = side*0.085
                path.lineCapStyle = .round
                path.lineJoinStyle = .round
                path.stroke()
            } else {
                for points in [[(0.13,0.43),(0.58,0.01),(0.66,0.01),(0.98,0.34),(0.98,0.42),(0.59,0.84)],
                               [(0.08,0.5),(0.51,0.91),(0.41,0.99),(0.32,0.99),(0.01,0.68),(0.01,0.59)]] as [[(CGFloat, CGFloat)]] {
                    path.move(to: point(points[0].0,points[0].1))
                    for (a,b) in points.dropFirst() { path.line(to: point(a,b)) }
                    path.close()
                }
                path.fill()
            }
        }
    }
}

@MainActor
final class StudyView: NSView {
    let metal: GlassMetalView
    let renderer: GlassRenderer
    private let foreground = GlassForeground()
    private let title = NSTextField(labelWithString: "Liquid Glass")
    private let subtitle = NSTextField(labelWithString: "Swift + Metal · independent material study")
    private let mode = NSSegmentedControl(labels: ["Joined tools","Optical lens"],trackingMode: .selectOne,target: nil,action: nil)
    private let variant = NSSegmentedControl(labels: ["Regular","Clear"],trackingMode: .selectOne,target: nil,action: nil)
    private let join = NSButton(title: "Separate",target: nil,action: nil)
    private let animate = NSButton(checkboxWithTitle: "Animate backdrop",target: nil,action: nil)
    private let contrast = NSButton(checkboxWithTitle: "More contrast",target: nil,action: nil)
    private let tint = NSButton(checkboxWithTitle: "Rose tint",target: nil,action: nil)
    private let spacingLabel = NSTextField(labelWithString: "Spacing")
    private let saturationLabel = NSTextField(labelWithString: "Saturation 1.50")
    private let spacing = NSSlider(value: 1,minValue: 0.75,maxValue: 1.8,target: nil,action: nil)
    private let saturation = NSSlider(value: 1.5,minValue: 0,maxValue: 3,target: nil,action: nil)
    private var currentSpacing = 1.0
    private var previousTime = 0.0
    override var isFlipped: Bool { true }

    init(frame: CGRect, options: LaunchOptions) throws {
        guard let device = MTLCreateSystemDefaultDevice() else {
            throw NSError(domain: "LiquidGlass",code: 1,userInfo: [NSLocalizedDescriptionKey:"A Metal-capable Mac is required"])
        }
        metal = GlassMetalView(frame: frame,device: device)
        metal.colorPixelFormat = .bgra8Unorm
        metal.preferredFramesPerSecond = 60
        metal.framebufferOnly = true
        guard let shaderURL = Bundle.main.url(forResource: "Shaders",withExtension: "metal") else {
            throw NSError(domain: "LiquidGlass",code: 1,userInfo: [NSLocalizedDescriptionKey:"Shaders.metal is missing; run build.sh"])
        }
        renderer = try GlassRenderer(view: metal,shaderURL: shaderURL)
        super.init(frame: frame)
        metal.renderer = renderer
        renderer.frameLimit = options.frames
        renderer.style = GlassStyle(variant: options.clear ? .clear : .regular,saturation: options.saturation)
        renderer.brickBackdrop = options.optics
        addSubview(metal)
        addSubview(foreground)
        for view in [title,subtitle,mode,variant,join,animate,contrast,tint,spacingLabel,saturationLabel,spacing,saturation] as [NSView] {
            addSubview(view)
        }
        title.font = .systemFont(ofSize: 30,weight: .semibold)
        subtitle.font = .systemFont(ofSize: 12)
        subtitle.textColor = .secondaryLabelColor
        spacingLabel.font = .systemFont(ofSize: 12)
        saturationLabel.font = .monospacedDigitSystemFont(ofSize: 12,weight: .regular)
        mode.selectedSegment = options.optics ? 1 : 0
        variant.selectedSegment = options.clear ? 1 : 0
        saturation.doubleValue = Double(renderer.style.saturation)
        mode.target = self; mode.action = #selector(changeStudyMode)
        variant.target = self; variant.action = #selector(changeVariant)
        join.target = self; join.action = #selector(toggleJoin)
        for control in [animate,contrast,tint,spacing,saturation] as [NSControl] {
            control.target = self; control.action = #selector(changeControls)
        }
        renderer.beforeDraw = { [weak self] elapsed in self?.advance(elapsed) }
        changeControls()
        needsLayout = true
    }
    required init?(coder: NSCoder) { fatalError("Use init(frame:options:)") }

    override func layout() {
        super.layout()
        let w = bounds.width, h = bounds.height
        metal.frame = bounds
        foreground.frame = bounds
        title.frame = CGRect(x: 32,y: 22,width: w-64,height: 39)
        mode.frame = CGRect(x: 32,y: 69,width: 260,height: 27)
        subtitle.frame = CGRect(x: 310,y: 74,width: w-342,height: 20)
        renderer.stage = CGRect(x: 32,y: 116,width: w-64,height: h-240)
        variant.frame = CGRect(x: 32,y: h-92,width: 155,height: 28)
        join.frame = CGRect(x: 204,y: h-93,width: 99,height: 30)
        animate.frame = CGRect(x: 319,y: h-91,width: 145,height: 27)
        contrast.frame = CGRect(x: 474,y: h-91,width: 135,height: 27)
        spacingLabel.frame = CGRect(x: 32,y: h-45,width: 60,height: 20)
        spacing.frame = CGRect(x: 91,y: h-47,width: 130,height: 24)
        tint.frame = CGRect(x: 242,y: h-49,width: 96,height: 28)
        saturationLabel.frame = CGRect(x: 352,y: h-45,width: 115,height: 20)
        saturation.frame = CGRect(x: 470,y: h-47,width: max(130,w-502),height: 24)
        updateRegions()
    }

    private func advance(_ time: Double) {
        let dt = max(0,min(0.05,time-previousTime))
        previousTime = time
        currentSpacing += (spacing.doubleValue-currentSpacing)*(1-exp(-dt*12))
        updateRegions()
    }

    private func updateRegions() {
        let b = renderer.stage
        let optics = mode.selectedSegment == 1
        let radius = optics ? min(b.width*0.25,b.height*0.40) : min(b.width/5.8,b.height*0.31)
        let centers = optics ? [b.midX] : [b.midX-radius*currentSpacing,b.midX+radius*currentSpacing]
        renderer.regions = centers.map { x in
            GlassRegion(bounds: CGRect(x: x-radius,y: b.midY-radius,width: radius*2,height: radius*2),radius: radius)
        }
        renderer.style.mergeDistance = Float(radius*0.7167)
        foreground.showIcons = !optics
        foreground.regions = renderer.regions
        join.isEnabled = !optics
        spacing.isEnabled = !optics
    }

    @objc private func changeStudyMode() {
        renderer.brickBackdrop = mode.selectedSegment == 1
        if renderer.brickBackdrop { variant.selectedSegment = 1; changeVariant() }
        updateRegions()
    }
    @objc private func changeVariant() {
        renderer.style.variant = variant.selectedSegment == 1 ? .clear : .regular
        saturation.doubleValue = renderer.style.variant == .clear ? 1.3 : 1.5
        changeControls()
    }
    @objc private func toggleJoin() {
        spacing.doubleValue = spacing.doubleValue < 1.35 ? 1.7 : 1
        changeControls()
    }
    @objc private func changeControls() {
        renderer.animate = animate.state == .on
        renderer.style.reducedTransparency = contrast.state == .on
        renderer.style.tint = tint.state == .on ? SIMD4(1,0.18,0.36,0.18) : .zero
        renderer.style.saturation = Float(saturation.doubleValue)
        saturationLabel.stringValue = String(format: "Saturation %.2f",saturation.doubleValue)
        join.title = spacing.doubleValue < 1.35 ? "Separate" : "Join"
    }
}

struct LaunchOptions {
    var frames = 0
    var clear = false
    var optics = false
    var saturation: Float?
    init(_ arguments: [String]) throws {
        var index = 0
        while index < arguments.count {
            let argument = arguments[index]
            switch argument {
            case "--clear": clear = true
            case "--optics": optics = true
            case "--frames", "--saturation":
                index += 1
                guard index < arguments.count else { throw Self.invalid(argument) }
                if argument == "--frames" {
                    guard let value = Int(arguments[index]), value >= 0 else { throw Self.invalid(argument) }
                    frames = value
                } else {
                    guard let value = Float(arguments[index]), value.isFinite, (0...3).contains(value) else { throw Self.invalid(argument) }
                    saturation = value
                }
            default: throw Self.invalid(argument)
            }
            index += 1
        }
        if optics { clear = true }
    }
    private static func invalid(_ flag: String) -> NSError {
        NSError(domain: "LiquidGlass",code: 2,userInfo: [NSLocalizedDescriptionKey:"Invalid argument: \(flag). Use --frames N, --clear, --optics, or --saturation 0...3."])
    }
}

@MainActor
final class ApplicationDelegate: NSObject, NSApplicationDelegate {
    private var window: NSWindow?
    let options: LaunchOptions
    init(options: LaunchOptions) { self.options = options }
    func applicationDidFinishLaunching(_ notification: Notification) {
        do {
            let content = try StudyView(frame: CGRect(x: 0,y: 0,width: 1060,height: 760),options: options)
            let window = NSWindow(contentRect: content.bounds,styleMask: [.titled,.closable,.miniaturizable,.resizable],backing: .buffered,defer: false)
            window.title = "Liquid Glass · Swift + Metal"
            window.appearance = NSAppearance(named: .aqua)
            window.contentView = content
            window.contentMinSize = CGSize(width: 640,height: 520)
            window.center()
            window.makeKeyAndOrderFront(nil)
            self.window = window
            NSApplication.shared.activate(ignoringOtherApps: true)
        } catch {
            fputs("Liquid Glass: \(error.localizedDescription)\n",stderr)
            exit(1)
        }
    }
    func applicationShouldTerminateAfterLastWindowClosed(_ sender: NSApplication) -> Bool { true }
}

@main
@MainActor
struct LiquidGlassApplication {
    static func main() {
        if CommandLine.arguments.contains("--help") {
            print("Liquid Glass — independent Swift + Metal material study\nOptions: --frames N, --clear, --optics, --saturation 0...3")
            return
        }
        do {
            let options = try LaunchOptions(Array(CommandLine.arguments.dropFirst()))
            let app = NSApplication.shared
            app.setActivationPolicy(.regular)
            let delegate = ApplicationDelegate(options: options)
            app.delegate = delegate
            let menu = NSMenu()
            let appItem = NSMenuItem()
            let appMenu = NSMenu()
            appMenu.addItem(withTitle: "Quit Liquid Glass",action: #selector(NSApplication.terminate(_:)),keyEquivalent: "q")
            appItem.submenu = appMenu
            menu.addItem(appItem)
            app.mainMenu = menu
            withExtendedLifetime(delegate) { app.run() }
        } catch {
            fputs("\(error.localizedDescription)\n",stderr)
            exit(2)
        }
    }
}
