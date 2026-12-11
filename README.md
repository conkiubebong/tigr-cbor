# tigr-cbor

CBOR (RFC 8949) encoder and decoder for Tigr over byte lists, with deterministic encoding, canonical-form
validation and strict limits. It builds on the `Value` tree of `tigr-binformat`: integers over the whole CBOR
range (-2**64 .. 2**64-1), float bit patterns, byte and text strings, ordered maps with any key type, tags and
simple values all round trip.

## Capabilities

Install with `daomai install tigr-binformat-0.2.1` and then `daomai install tigr-cbor` (installs do not pull dependencies) and import `tigr_cbor`.
Verified on Windows x64 and Linux x64.

| Task | Public API |
| --- | --- |
| Encode with preferred serialisation (shortest heads, definite lengths, shortest exact floats) | `cbor_encode(v, sort=0, shortest_floats=True, max_depth=128) -> CborEncoded`, `cbor_encode_into` |
| Deterministic encoding: sorted map keys | `SORT_CORE` (RFC 8949 4.2.1, bytewise), `SORT_LEN_FIRST` (RFC 7049 3.9, length first), `SORT_NONE` (insertion order) |
| Decode exactly one item, or one item from the front of a buffer | `cbor_decode(data, max_depth, max_items, max_bytes, strict_utf8, canonical, reject_duplicate_keys, sort) -> CborDecoded`, `cbor_decode_prefix` |
| Streaming-style decoder object | `CborDecoder` |
| Error codes | `ERR_TRUNCATED`, `ERR_MALFORMED`, `ERR_DEPTH`, `ERR_UTF8`, `ERR_LIMIT`, `ERR_TRAILING`, `ERR_UNSUPPORTED`, `ERR_DUPLICATE_KEY`, `ERR_NOT_CANONICAL`, `error_name` |

## Example

```tigr
import tigr_cbor as cbor
import tigr_binformat as bf

doc = bf.value_from_text("M2 i3 i4 i1 i2").value        # {3: 4, 1: 2}, written out of order
enc = cbor.cbor_encode(doc, cbor.SORT_CORE)              # deterministic encoding
print(bf.bytes_to_hex(enc.data))                         # a201020304

strict = cbor.cbor_decode(enc.data, 128, 16777216, 268435456, True, True, True)
assert strict.err == 0                                   # canonical, no duplicate keys
```

## Design

* **Value tree.** A decoded item is a `tigr_binformat.Value`: `K_INT`/`K_UINT`/`K_NEGBIG` for major types 0 and 1
  (one representation per number), `K_BYTES`, `K_STR` (bytes; text is validated on decode by default),
  `K_ARRAY`, `K_MAP` (ordered pairs), `K_TAG` (any tag number, bignum tags 2/3 included), `K_SIMPLE`
  (`undefined` is simple 23), floats as `K_F64` bits (half and single are widened exactly, NaN payloads kept).
  Indefinite lengths are accepted and read into definite values.
* **Preferred serialisation** (RFC 8949 4.1) always: the shortest head for integers, lengths and tags; a float is
  written as binary16 or binary32 when that holds the value exactly (`shortest_floats=False` keeps the width of the
  value). `SORT_CORE` additionally sorts map keys by their encoded bytes (4.2.1); `SORT_LEN_FIRST` is the older
  canonical order of RFC 7049 (Go `fxamacker/cbor` `CanonicalEncOptions`); `SORT_NONE` keeps insertion order
  (`ciborium`'s behavior). The 4.2.2 NaN rule falls out of exactness: the quiet NaN becomes `f97e00`, a NaN with a
  payload stays in the shortest width that preserves it.
* **Well-formedness is enforced**, not trusted: reserved additional information 28-30, a break outside an
  indefinite item, an indefinite integer or tag, chunks of the wrong type or nested chunks, a missing break,
  `f8` simple values below 32, truncated input, all fail. Declared lengths are compared with the bytes left
  before allocation, so a nine-byte `9b ffffffffffffffff` is `ERR_LIMIT` immediately.
* **Bounded:** nesting depth 128 (arrays, maps, tags, indefinite containers all count), element count 16 777 216,
  input size 256 MiB; all arguments of `cbor_decode`.
* **Validity options.** `canonical=True` rejects what RFC 8949 4.2 would not produce: non-shortest heads or floats,
  indefinite lengths, unsorted or repeated keys (`sort` selects the order). `reject_duplicate_keys=True` implements
  5.6 (O(n log n)). Neither is the default, because ciborium and Go accept such input by default.
* **Strict text:** text strings must be UTF-8 (`ERR_UTF8`), as in ciborium and fxamacker; `strict_utf8=False`
  passes the bytes through.
* **Sans-IO and codes, not exceptions**, as the other modules of this family.
* Not provided: Go-style struct tags, serde, big-number arithmetic (tags 2/3 stay `K_TAG` with a byte string), date
  conversion (tags 0/1 stay tags).

## API reference

| API | Behavior |
| --- | --- |
| `cbor_encode(v, sort=SORT_NONE, shortest_floats=True, max_depth=128)` | `CborEncoded` with `err`, `data`. Fails for MessagePack `K_EXT`, simple values 20-22 and 24-31, nesting past `max_depth`. |
| `cbor_encode_into(out, v, sort, shortest_floats, max_depth) -> int` | Append to `out`, return the error code. |
| `cbor_decode(data, max_depth=128, max_items=16777216, max_bytes=268435456, strict_utf8=True, canonical=False, reject_duplicate_keys=False, sort=SORT_CORE)` | `CborDecoded` with `err`, `value`, `consumed`. |
| `cbor_decode_prefix(data, start=0, ...)` | Same for the item at `start`; later bytes are ignored. |

## Performance

Windows x64, DaoMai 0.2.4 native release build, one core, a document of 1000 maps with 6 keys each (86 925 bytes):
encode about 48 MB/s, decode about 11 MB/s. Reproduce with `tests/bench_cbor.tg`.

## Test

```sh
daomai run --path . --path ../tigr-binformat tests/test_appendix_a.tg             # RFC 8949 Appendix A: 82 vectors
daomai run --path . --path ../tigr-binformat tests/test_cbor.tg                   # 107 known-answer checks
powershell -NoProfile -ExecutionPolicy Bypass -File tests/diff/run_diff.ps1       # differential
```

`tests/rfc8949_appendix_a.tsv` holds the hexadecimal items of RFC 8949 Appendix A (also published as
https://github.com/cbor/test-vectors); `tests/make_appendix_a.ps1` regenerates `tests/test_appendix_a.tg`. The
differential run (needs Rust and Go) compares about 4000 random and edge-value cases (3305 against `ciborium` 0.2.2
preferred encoding, 3050 deterministic and 3050 length-first against `fxamacker/cbor` v2.10.0) and 7866 mutated
inputs for accept/reject decisions, in both directions: no unexplained mismatch. The explained differences (libraries
that lack simple values or keep tags 2/3 as integers, ciborium accepting nested chunks and `f816`, fxamacker
converting tags 0/1/2/3 and NaN) are listed in `tests/diff/README.md`. Linux x64: the known-answer tests
cross-built with `--target linux-x64` pass in WSL Debian.

## Origin

Implemented from RFC 8949 (https://www.rfc-editor.org/rfc/rfc8949) and RFC 7049 section 3.9. Rust `ciborium`
(Apache-2.0) and Go `fxamacker/cbor` (MIT) were studied for their behavior and are used as oracles by the
differential tests; no code was copied (see `tests/diff/UPSTREAM.txt`). Licensed under MIT or Apache-2.0 ([LICENSE-MIT](LICENSE-MIT), [LICENSE-APACHE](LICENSE-APACHE)).
See [MODULE_MAP.md](MODULE_MAP.md).
