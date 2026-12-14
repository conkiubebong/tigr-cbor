# Compatibility

## Platforms

Windows x64 and Linux x64. The module is pure Tigr with no operating system calls.

## Against ciborium and Go fxamacker/cbor

The [differential tests](../../tests/diff/README.md) compare this module with Rust `ciborium` 0.2.2 and Go `fxamacker/cbor` v2.10.0:

| Here | Matches |
|---|---|
| `SORT_NONE` | `ciborium` preferred encoding (insertion order) |
| `SORT_CORE` | Go `CoreDetEncOptions` |
| `SORT_LEN_FIRST` | Go `CanonicalEncOptions` |

The known differences come from the other libraries: `ciborium` has no simple values, turns tags 2 and 3 into integers and accepts nested indefinite chunks and `f816`; `fxamacker/cbor` converts tags 0 to 3 into Go types. The full list is in the test README. `CoreDetEncOptions` by itself turns every NaN into `f97e00`, whereas this module keeps NaN payloads.

## Not provided

- Go-style struct tags and serde-style mapping of your own types.
- Big-number arithmetic: tags 2 and 3 stay `K_TAG` with a byte string.
- Date conversion: tags 0 and 1 stay tags.
- Incremental (streaming) input or output: a whole item is held in memory.

## Performance

Recorded with DaoMai 0.2.4, native release build, Windows x64, one core, on a document of 1000 maps with 6 keys each (86 925 bytes): encoding about 48 MB/s, decoding about 11 MB/s. The benchmark is `tests/bench_cbor.tg`; see [Development](development.md#benchmark).
