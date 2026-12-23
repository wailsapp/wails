# jbig2

In-repository JBIG2 (ITU-T T.88) decoder support for the FluidUI PDF reader.

```go
dec, err := jbig2.NewDecoderEmbedded(stream, globals) // PDF JBIG2Decode bytes
img, err := dec.Decode()
```

`NewDecoderEmbedded` accepts the headerless segment stream used by PDF and the
decoded `/JBIG2Globals` bytes. The package also provides `NewDecoder` for
standalone JBIG2 files and `DecodeConfig` for image registration. It includes
generic, MMR, arithmetic, Huffman, symbol-dictionary, text-region and halftone
decoding. See `LICENSE` and `NOTICE` for the retained Apache-2.0 notices.
