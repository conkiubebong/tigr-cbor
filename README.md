# tigr_cbor

CBOR (RFC 8949) encoder and decoder for Tigr over byte lists, with deterministic encoding, canonical-form validation, and limits on nesting depth and sizes. Values are the `Value` tree of `tigr_binformat`. Tested on Windows x64 and Linux x64.

## Install

```
daomai install tigr-binformat-0.2.1
daomai install tigr_cbor
```

Installing does not pull dependencies, hence the first line.

## Quick start

```tigr
import tigr_cbor as cbor
import tigr_binformat as bf

def main() -> None:
    doc = bf.value_from_text("M2 i3 i4 i1 i2").value      # {3: 4, 1: 2}
    enc = cbor.cbor_encode(doc, cbor.SORT_CORE)            # deterministic encoding
    print(bf.bytes_to_hex(enc.data))                       # a201020304
    dec = cbor.cbor_decode(enc.data)
    print(bf.value_to_text(dec.value))                     # M2 i1 i2 i3 i4

main()
```

## Imports

| Import | Gives | Page |
|---|---|---|
| `tigr_cbor` | the encoder, the decoder, sort modes and error codes | [Encoding](cbor/docs/encoding.md), [Decoding](cbor/docs/decoding.md) |
| `cbor` | the same API under the main name (not in v0.1.0; comes with the next release) | [Getting started](cbor/docs/getting-started.md) |

Full index: [cbor/docs/README.md](cbor/docs/README.md). Licence: MIT or Apache-2.0 ([LICENSE-MIT](cbor/LICENSE-MIT), [LICENSE-APACHE](cbor/LICENSE-APACHE)).
