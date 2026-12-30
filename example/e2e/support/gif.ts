import gifenc from "gifenc";
import { PNG } from "pngjs";

const { GIFEncoder, quantize, applyPalette } = gifenc;

export interface Frame {
  png: Buffer;
  delay: number; // milliseconds this frame stays on screen
}

const TRANSPARENT = 255; // the palette slot after the 255 real colors
const SAMPLE_EVERY = 8; // frames used to build the shared palette

// Encodes screenshots of one size as a looping GIF. Pixels that did not change
// since the previous frame are written as transparent, which keeps it small.
export function encodeGif(frames: Frame[]): Uint8Array {
  const images = frames.map((f) => ({ ...PNG.sync.read(f.png), delay: f.delay }));
  const { width, height } = images[0];

  const sample = images.filter((_, i) => i % SAMPLE_EVERY === 0 || i === images.length - 1);
  const colors = quantize(Buffer.concat(sample.map((i) => i.data)), TRANSPARENT);
  const palette = [...colors, ...Array.from({ length: 256 - colors.length }, () => [0, 0, 0])];

  const changes: { index: Uint8Array; delay: number }[] = [];
  let previous: Uint8Array | undefined;
  for (const image of images) {
    const index = applyPalette(image.data, colors);
    const diff = previous ? index.map((color, i) => (color === previous![i] ? TRANSPARENT : color)) : index;
    if (previous && diff.every((color) => color === TRANSPARENT)) {
      changes[changes.length - 1].delay += image.delay;
    } else {
      changes.push({ index: diff, delay: image.delay });
    }
    previous = index;
  }

  const gif = GIFEncoder();
  changes.forEach(({ index, delay }, i) => {
    gif.writeFrame(index, width, height, {
      delay,
      dispose: 1, // keep the previous frame under the transparent pixels
      ...(i === 0 ? { palette } : { transparent: true, transparentIndex: TRANSPARENT }),
    });
  });
  gif.finish();
  return gif.bytes();
}
