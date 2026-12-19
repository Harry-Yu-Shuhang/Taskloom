import AppKit
guard let image = NSImage(contentsOfFile: "Assets/Mark.svg") else { fatalError("Missing icon") }
let folder = URL(fileURLWithPath:".build/Taskloom.iconset")
try FileManager.default.createDirectory(at:folder,withIntermediateDirectories:true)
for size in [16,32,128,256,512] {
    for factor in [1,2] {
        let dim = size * factor
        let bmp = NSBitmapImageRep(bitmapDataPlanes: nil,pixelsWide: dim,pixelsHigh: dim,bitsPerSample:8,samplesPerPixel:4,hasAlpha:true,isPlanar:false,colorSpaceName:.deviceRGB, bytesPerRow:0, bitsPerPixel:0)!
        let n = CGFloat(dim)
        NSGraphicsContext.saveGraphicsState()
        NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep:bmp)
        let shadow = NSShadow()
        shadow.shadowBlurRadius = n * 0.027
        shadow.shadowColor = NSColor.black.withAlphaComponent(0.28)
        shadow.shadowOffset = .init(width:0,height:-n*0.014)
        shadow.set()
        image.draw(in:NSRect(x:n*0.09,y:n*0.09,width:n*0.82,height:n*0.82))
        NSGraphicsContext.restoreGraphicsState()
        let name = "icon_\(size)x\(size)" + (factor == 2 ? "@2x" : "") + ".png"
        try bmp.representation(using:.png,properties:[:])!.write(to:folder.appendingPathComponent(name))
    }
}
