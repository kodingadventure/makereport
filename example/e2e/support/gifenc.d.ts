// gifenc ships no types. It is CommonJS, so Node gives ESM callers one default export.
declare module "gifenc" {
  type Palette = number[][];

  interface FrameOptions {
    palette?: Palette;
    delay?: number; // milliseconds
    transparent?: boolean;
    transparentIndex?: number;
    dispose?: number;
  }

  const gifenc: {
    GIFEncoder(): {
      writeFrame(index: Uint8Array, width: number, height: number, options?: FrameOptions): void;
      finish(): void;
      bytes(): Uint8Array;
    };
    quantize(rgba: Uint8Array, maxColors: number): Palette;
    applyPalette(rgba: Uint8Array, palette: Palette): Uint8Array;
  };
  export default gifenc;
}
