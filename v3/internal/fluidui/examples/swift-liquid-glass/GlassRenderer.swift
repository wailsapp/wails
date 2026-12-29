import AppKit
import MetalKit
import simd

public enum GlassVariant { case regular, clear }

/// Region coordinates use logical points, with the origin at the view's top left.
public struct GlassRegion {
    public var bounds: CGRect
    public var radius: CGFloat
    public init(bounds: CGRect, radius: CGFloat) {
        self.bounds = bounds
        self.radius = radius
    }
}

/// One style and one union describe a single optical surface, up to eight regions.
public struct GlassStyle {
    public var variant: GlassVariant
    public var saturation: Float
    public var tint = SIMD4<Float>(0, 0, 0, 0)
    public var mergeDistance: Float = 44
    public var reducedTransparency = false
    public init(variant: GlassVariant = .regular, saturation: Float? = nil) {
        self.variant = variant
        self.saturation = saturation ?? (variant == .regular ? 1.5 : 1.3)
    }
}

private struct Parameters {
    var viewport, stage, material, tint, interaction, appearance: SIMD4<Float>
}
private struct GPURegion { var box, radius: SIMD4<Float> }

/// Renders a procedural backdrop and a glass union entirely on Metal.
/// Overlay ordinary AppKit views after this view for sharp foreground content.
@MainActor
public final class GlassRenderer: NSObject, MTKViewDelegate {
    public var regions: [GlassRegion] = []
    public var style = GlassStyle()
    public var stage = CGRect.zero
    public var animate = false
    public var brickBackdrop = false
    public var pointer = SIMD4<Float>(0, 0, 0, 0)
    public var beforeDraw: ((TimeInterval) -> Void)?
    public var frameLimit = 0

    private let device: MTLDevice
    private let queue: MTLCommandQueue
    private let pipelines: [String: MTLRenderPipelineState]
    private var scene, ping, pong: MTLTexture?
    private let started = ProcessInfo.processInfo.systemUptime
    private var frames = 0

    public init(view: MTKView, shaderURL: URL) throws {
        guard view.colorPixelFormat == .bgra8Unorm else {
            throw Self.failure("GlassRenderer requires MTKView.colorPixelFormat = .bgra8Unorm")
        }
        guard let device = view.device, let queue = device.makeCommandQueue() else {
            throw Self.failure("Metal is unavailable on this Mac")
        }
        self.device = device
        self.queue = queue
        let source = try String(contentsOf: shaderURL, encoding: .utf8)
        let library = try device.makeLibrary(source: source, options: nil)
        var compiled: [String: MTLRenderPipelineState] = [:]
        for name in ["backdrop", "downsample", "blur", "material"] {
            let descriptor = MTLRenderPipelineDescriptor()
            descriptor.vertexFunction = library.makeFunction(name: "fullscreen")
            descriptor.fragmentFunction = library.makeFunction(name: name)
            descriptor.colorAttachments[0].pixelFormat = view.colorPixelFormat
            compiled[name] = try device.makeRenderPipelineState(descriptor: descriptor)
        }
        pipelines = compiled
        super.init()
        view.delegate = self
    }

    private static func failure(_ message: String) -> NSError {
        NSError(domain: "LiquidGlass", code: 1, userInfo: [NSLocalizedDescriptionKey: message])
    }

    private func texture(width: Int, height: Int) throws -> MTLTexture {
        let descriptor = MTLTextureDescriptor.texture2DDescriptor(pixelFormat: .bgra8Unorm,
            width: width, height: height, mipmapped: false)
        descriptor.usage = [.renderTarget, .shaderRead]
        descriptor.storageMode = .private
        guard let texture = device.makeTexture(descriptor: descriptor) else {
            throw Self.failure("Could not allocate \(width) × \(height) render target")
        }
        return texture
    }

    private func ensureTargets(_ size: CGSize) throws {
        let width = max(1, Int(size.width)), height = max(1, Int(size.height))
        if scene?.width == width && scene?.height == height { return }
        scene = try texture(width: width, height: height)
        ping = try texture(width: (width+1)/2, height: (height+1)/2)
        pong = try texture(width: (width+1)/2, height: (height+1)/2)
    }

    public func mtkView(_ view: MTKView, drawableSizeWillChange size: CGSize) {}

    public func draw(in view: MTKView) {
        let elapsed = ProcessInfo.processInfo.systemUptime-started
        beforeDraw?(elapsed)
        guard view.bounds.width > 0, view.bounds.height > 0,
              let drawable = view.currentDrawable, let command = queue.makeCommandBuffer() else { return }
        do {
            try ensureTargets(view.drawableSize)
            try encode(command, drawable: drawable.texture, view: view, elapsed: elapsed)
        } catch {
            view.isPaused = true
            fputs("Liquid Glass: \(error.localizedDescription)\n", stderr)
            exit(1)
        }
        command.present(drawable)
        frames += 1
        let finished = frameLimit > 0 && frames >= frameLimit
        if finished {
            view.isPaused = true
        }
        command.addCompletedHandler { completed in
            if completed.status == .error {
                let message = completed.error?.localizedDescription ?? "Unknown Metal command-buffer failure"
                DispatchQueue.main.async {
                    fputs("Liquid Glass: \(message)\n", stderr)
                    exit(1)
                }
            } else if finished {
                DispatchQueue.main.async { NSApplication.shared.terminate(nil) }
            }
        }
        command.commit()
    }

    private func encode(_ command: MTLCommandBuffer, drawable: MTLTexture, view: MTKView, elapsed: Double) throws {
        guard let scene, let ping, let pong else { return }
        let scale = Float(view.drawableSize.width/view.bounds.width)
        let validRegions = regions.prefix(8).filter {
            $0.bounds.width > 0 && $0.bounds.height > 0 && $0.radius.isFinite &&
            [$0.bounds.minX, $0.bounds.minY, $0.bounds.width, $0.bounds.height].allSatisfy(\.isFinite)
        }
        var geometry = validRegions.map { region -> GPURegion in
            let b = region.bounds
            return GPURegion(box: SIMD4(Float(b.midX),Float(b.midY),Float(b.width/2),Float(b.height/2))*scale,
                radius: SIMD4(Float(max(0,min(region.radius,min(b.width,b.height)/2)))*scale,0,0,0))
        }
        if geometry.isEmpty { geometry = [GPURegion(box: .zero, radius: .zero)] }
        let saturation = style.saturation.isFinite ? min(3,max(0,style.saturation)) : (style.variant == .regular ? 1.5 : 1.3)
        let merge = style.mergeDistance.isFinite ? max(0,style.mergeDistance)*scale : 0
        var parameters = Parameters(
            viewport: SIMD4(Float(scene.width),Float(scene.height),scale,animate ? Float(elapsed) : 0),
            stage: SIMD4(Float(stage.minX),Float(stage.minY),Float(max(1,stage.width)),Float(max(1,stage.height)))*scale,
            material: SIMD4(merge,style.variant == .clear ? 1 : 0,style.reducedTransparency ? 1 : 0,Float(validRegions.count)),
            tint: style.tint, interaction: pointer, appearance: SIMD4(saturation,brickBackdrop ? 1 : 0,0,0))
        try pass(command, target: scene, pipeline: "backdrop") { encoder in
            encoder.setFragmentBytes(&parameters,length: MemoryLayout<Parameters>.stride,index: 0)
        }
        try pass(command, target: ping, pipeline: "downsample") { $0.setFragmentTexture(scene,index: 0) }
        let sigma: Float = style.variant == .clear ? 4.5 : 7
        var horizontal = SIMD2<Float>(sigma*scale/3.4,0)
        var vertical = SIMD2<Float>(0,sigma*scale/3.4)
        try pass(command, target: pong, pipeline: "blur") { encoder in
            encoder.setFragmentTexture(ping,index: 0)
            encoder.setFragmentBytes(&horizontal,length: MemoryLayout<SIMD2<Float>>.stride,index: 0)
        }
        try pass(command, target: ping, pipeline: "blur") { encoder in
            encoder.setFragmentTexture(pong,index: 0)
            encoder.setFragmentBytes(&vertical,length: MemoryLayout<SIMD2<Float>>.stride,index: 0)
        }
        try pass(command, target: drawable, pipeline: "material") { encoder in
            encoder.setFragmentTexture(scene,index: 0)
            encoder.setFragmentTexture(ping,index: 1)
            encoder.setFragmentBytes(&parameters,length: MemoryLayout<Parameters>.stride,index: 0)
            geometry.withUnsafeBytes { bytes in
                encoder.setFragmentBytes(bytes.baseAddress!,length: bytes.count,index: 1)
            }
        }
    }

    private func pass(_ command: MTLCommandBuffer, target: MTLTexture, pipeline: String,
                      configure: (MTLRenderCommandEncoder) -> Void) throws {
        let descriptor = MTLRenderPassDescriptor()
        descriptor.colorAttachments[0].texture = target
        descriptor.colorAttachments[0].loadAction = .dontCare
        descriptor.colorAttachments[0].storeAction = .store
        guard let encoder = command.makeRenderCommandEncoder(descriptor: descriptor), let state = pipelines[pipeline] else {
            throw Self.failure("Could not encode \(pipeline) pass")
        }
        encoder.label = "Liquid Glass · \(pipeline)"
        encoder.setRenderPipelineState(state)
        configure(encoder)
        encoder.drawPrimitives(type: .triangle, vertexStart: 0, vertexCount: 3)
        encoder.endEncoding()
    }
}
