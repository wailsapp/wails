# jpx

In-repository, decode-only JPEG 2000 support for the FluidUI PDF reader.

```go
img, err := jpx.Decode(reader) // raw .j2k/.j2c or JP2 container
```

The decoder handles the reversible 5/3 and irreversible 9/7 inverse wavelet
transforms, single and tiled codestreams, component subsampling, and the RCT /
ICT color transforms used by PDF `JPXDecode` images. Encoding is intentionally
out of scope. See `LICENSE` and `NOTICE` for the retained Apache-2.0 notices.
