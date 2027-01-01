// swift encode.swift FRAMES_FOLDER OUT.mp4 : joins 00001.jpg, 00002.jpg, ... into H.264 at 60 frames a second,
// at most 1920 wide. Needs nothing but the Xcode command line tools.
import AVFoundation
import CoreGraphics
import Foundation
import ImageIO

func fail(_ s: String) -> Never { FileHandle.standardError.write((s + "\n").data(using: .utf8)!); exit(1) }
let args = CommandLine.arguments
if args.count != 3 { fail("usage: swift encode.swift FOLDER OUT.mp4") }
let folder = URL(fileURLWithPath: args[1], isDirectory: true), out = URL(fileURLWithPath: args[2])
let names = ((try? FileManager.default.contentsOfDirectory(atPath: folder.path)) ?? []).filter { $0.hasSuffix(".jpg") }.sorted()
func load(_ n: String) -> CGImage? {
    guard let s = CGImageSourceCreateWithURL(folder.appendingPathComponent(n) as CFURL, nil) else { return nil }
    return CGImageSourceCreateImageAtIndex(s, 0, nil)
}
guard let first = names.first, let one = load(first) else { fail("no frames in \(folder.path)") }
let scale = min(1.0, 1920.0 / Double(one.width))
let w = Int(Double(one.width) * scale) / 2 * 2, h = Int(Double(one.height) * scale) / 2 * 2
try? FileManager.default.removeItem(at: out)
guard let writer = try? AVAssetWriter(outputURL: out, fileType: .mp4) else { fail("can't write \(out.path)") }
let input = AVAssetWriterInput(mediaType: .video, outputSettings: [
    AVVideoCodecKey: AVVideoCodecType.h264, AVVideoWidthKey: w, AVVideoHeightKey: h,
    AVVideoCompressionPropertiesKey: [AVVideoAverageBitRateKey: 45_000_000, AVVideoExpectedSourceFrameRateKey: 60,
                                      AVVideoMaxKeyFrameIntervalKey: 60, AVVideoProfileLevelKey: AVVideoProfileLevelH264HighAutoLevel],
])
input.expectsMediaDataInRealTime = false
let adaptor = AVAssetWriterInputPixelBufferAdaptor(assetWriterInput: input, sourcePixelBufferAttributes: [
    kCVPixelBufferPixelFormatTypeKey as String: kCVPixelFormatType_32BGRA,
    kCVPixelBufferWidthKey as String: w, kCVPixelBufferHeightKey as String: h,
])
writer.add(input)
if !writer.startWriting() { fail("\(String(describing: writer.error))") }
writer.startSession(atSourceTime: .zero)
let space = CGColorSpace(name: CGColorSpace.sRGB)!
for (i, n) in names.enumerated() {
    autoreleasepool {
        while !input.isReadyForMoreMediaData { usleep(2000) }
        guard let pic = load(n), let pool = adaptor.pixelBufferPool else { fail("can't read \(n): \(String(describing: writer.error))") }
        var made: CVPixelBuffer?
        CVPixelBufferPoolCreatePixelBuffer(nil, pool, &made)
        guard let buf = made else { fail("no buffer") }
        CVPixelBufferLockBaseAddress(buf, [])
        let ctx = CGContext(data: CVPixelBufferGetBaseAddress(buf), width: w, height: h, bitsPerComponent: 8,
                            bytesPerRow: CVPixelBufferGetBytesPerRow(buf), space: space,
                            bitmapInfo: CGImageAlphaInfo.noneSkipFirst.rawValue | CGBitmapInfo.byteOrder32Little.rawValue)!
        ctx.interpolationQuality = .high
        ctx.draw(pic, in: CGRect(x: 0, y: 0, width: w, height: h))
        CVPixelBufferUnlockBaseAddress(buf, [])
        if !adaptor.append(buf, withPresentationTime: CMTime(value: CMTimeValue(i), timescale: 60)) {
            fail("frame \(n): \(String(describing: writer.error))")
        }
    }
}
input.markAsFinished()
let done = DispatchSemaphore(value: 0)
writer.finishWriting { done.signal() }
done.wait()
if writer.status != .completed { fail("\(String(describing: writer.error))") }
print("\(out.lastPathComponent): \(names.count) frames, \(w)x\(h)")
