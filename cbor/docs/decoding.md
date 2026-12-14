# Decoding

```
cbor_decode(data, max_depth=128, max_items=16777216, max_bytes=268435456,
            strict_utf8=True, canonical=False, reject_duplicate_keys=False, sort=SORT_CORE) -> CborDecoded
cbor_decode_prefix(data, start=0, max_depth=128, max_items=16777216,
                   strict_utf8=True, canonical=False, reject_duplicate_keys=False, sort=SORT_CORE) -> CborDecoded
```

`CborDecoded` has `err`, `value` and `consumed`. When `err` is not 0, `value` is null and `consumed` is 0.

`cbor_decode` expects exactly one item; extra bytes give `ERR_TRAILING`. All major types 0 to 7, definite and indefinite lengths, tags and simple values are accepted. Indefinite strings, arrays and maps are read into ordinary definite values.

## Malformed input

Always rejected: reserved additional information 28 to 30, a break outside an indefinite item, an indefinite integer or tag, a string chunk of the wrong type or a nested indefinite chunk, a missing break, a two-byte simple value below 32 (`f8 00` to `f8 1f`), and truncated input. Declared lengths are compared with the bytes left before anything is allocated.

## Limits

| Argument | Default | Applies to | Error |
|---|---|---|---|
| `max_depth` | 128 | nested arrays, maps and tags | `ERR_DEPTH` |
| `max_items` | 16777216 | elements of one array, or pairs of one map (not a total for the document) | `ERR_LIMIT` |
| `max_bytes` | 268435456 | size of the input, in `cbor_decode` only | `ERR_LIMIT` |

For untrusted input, lower the limits to what your format needs.

```tigr
import tigr_cbor as cbor
import tigr_binformat as bf

def main() -> None:
    data = bf.hex_to_bytes("83010203")                  # [1, 2, 3]
    r = cbor.cbor_decode(data, 8, 2)                    # max_depth 8, max_items 2
    print(cbor.error_name(r.err))                       # length or count limit exceeded
    huge = cbor.cbor_decode(bf.hex_to_bytes("9bffffffffffffffff"))
    assert huge.err == cbor.ERR_LIMIT

main()
```

## Strictness options

- `strict_utf8=True` (default): text strings must be UTF-8, otherwise `ERR_UTF8`. With `False` the bytes are passed through.
- `canonical=True`: rejects non-shortest heads and floats, indefinite lengths, and map keys that are unsorted or repeated (`ERR_NOT_CANONICAL`). `sort` selects the key order, `SORT_CORE` or `SORT_LEN_FIRST`.
- `reject_duplicate_keys=True`: rejects maps with equal keys (RFC 8949 section 5.6) with `ERR_DUPLICATE_KEY`. Keys are compared by their encoding, so two keys that are maps with the same entries in a different order count as different.

Neither `canonical` nor `reject_duplicate_keys` is on by default, because `ciborium` and Go accept such input by default.

```tigr
import tigr_cbor as cbor
import tigr_binformat as bf

def main() -> None:
    unsorted = bf.hex_to_bytes("a203040102")            # {3: 4, 1: 2}
    assert cbor.cbor_decode(unsorted).err == cbor.ERR_OK
    strict = cbor.cbor_decode(unsorted, 128, 16777216, 268435456, True, True, True)
    print(cbor.error_name(strict.err))                  # not in canonical form

    repeated = bf.hex_to_bytes("a201020102")            # {1: 2, 1: 2}
    dup = cbor.cbor_decode(repeated, 128, 16777216, 268435456, True, False, True)
    print(cbor.error_name(dup.err))                     # duplicate map key

main()
```

## Several items in one buffer

`cbor_decode_prefix` decodes the item at `start` and ignores what follows. Advance by `consumed` to read a CBOR sequence. It has no `max_bytes` argument, so check the buffer size yourself.

```tigr
import tigr_cbor as cbor
import tigr_binformat as bf

def main() -> None:
    data = bf.hex_to_bytes("016161820203")      # 1, "a", [2, 3]
    pos: int = 0
    while pos < len(data):
        r = cbor.cbor_decode_prefix(data, pos)
        if r.err != cbor.ERR_OK:
            print(cbor.error_name(r.err))
            return
        print(bf.value_to_text(r.value))
        pos += r.consumed

main()
```

This prints `i1`, `s61` and `A2 i2 i3`.

## Decoder object

`CborDecoder(data, start, end)` holds the position and the options as fields: `max_depth`, `max_items`, `strict_utf8`, `canonical`, `reject_dups`, `sort`. `item(0)` reads one item at `pos`; check `err` after each call. The whole input must already be in `data`: it is not an incremental parser. After an error, `err` stays set, so stop using that decoder.

```tigr
import tigr_cbor as cbor
import tigr_binformat as bf

def main() -> None:
    data = bf.hex_to_bytes("0102")
    d = cbor.CborDecoder(data, 0, len(data))
    d.max_depth = 16
    while d.pos < d.end:
        v = d.item(0)
        if d.err != cbor.ERR_OK:
            print(cbor.error_name(d.err))
            return
        print(bf.value_to_text(v))              # i1, then i2

main()
```
