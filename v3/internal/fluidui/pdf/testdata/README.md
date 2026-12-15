# PDF test fixtures

These small fixtures exercise the native reader without network access or
external PDF tools. Unless noted, they were generated for this repository from
the synthetic page in `buildTestPDF` and the content streams in the tests.

| Fixture | Covers |
| --- | --- |
| `rc4-40.pdf`, `rc4-128.pdf`, `aes-128.pdf`, `aes-256.pdf`, `aes-256-owner-only.pdf` | Standard Security Handler revisions 2-5, user/owner password paths, RC4 and AES-128/256. Generated with pdfcpu. |
| `aes-256-r6.pdf`, `aes-256-r6-empty-user.pdf` | Revision 6 AES-256, owner-password and empty-user-password paths, chained xref streams and object streams. Samples from the qpdf test suite (Apache-2.0). |
| `crypt-filter-aes256.pdf` | `/Crypt` filter, `/StmF /Identity`, cleartext metadata and a linearized xref chain. Sample from the qpdf test suite (Apache-2.0). |
| `cff-type1c.pdf` | Bare CFF `/FontFile3` Type1C font, wrapped for `golang.org/x/image/font/sfnt`. CFF data extracted from URW Nimbus Sans. |
| `ccitt-image.pdf` | Group 4 CCITT fax image. The payload is the Go `x/image/ccitt` test image (BSD-3-Clause). |
| `jpx-image.pdf`, `jpx-lossy.j2k`, `jpx-odd-lossless.jp2`, `jpx-gray-lossy.j2k` | JPEG 2000 (`JPXDecode`) codestreams and JP2 containers: lossless/lossy RGB, tiled codestreams, odd dimensions and grayscale. |
| `jbig2-image.pdf`, `jbig2-symbol.jb2` | Headerless PDF JBIG2 stream with a symbol dictionary and text region, plus the raw embedded segment stream used by the decoder test. |
| `axial-shading.pdf`, `radial-shading.pdf`, `mesh-shading.pdf`, `freeform-mesh-shading.pdf` | Axial/radial shading functions, a type 5 lattice mesh, a type 4 free-form triangle mesh, and type 6/7 Coons and tensor patch meshes. |
| `inline-image.pdf` | Inline image with the `/W`, `/H`, `/CS`, `/BPC`, `/F` abbreviations and ASCIIHex data. |

`pdf/testdata` is intentionally small (well under 200 KiB). Larger real-world
documents are opened from their host path rather than committed here.
