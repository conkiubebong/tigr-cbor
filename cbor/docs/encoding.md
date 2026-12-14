# Encoding

```
cbor_encode(v, sort=SORT_NONE, shortest_floats=True, max_depth=128) -> CborEncoded
cbor_encode_into(out, v, sort=SORT_NONE, shortest_floats=True, max_depth=128) -> int
```

`CborEncoded` has `err` and `data`. `data` stays empty when `err` is not 0.

The encoder always writes the shortest head for integers, lengths and tags, and only definite lengths (preferred serialisation, RFC 8949 section 4.1).

## Map key order

| `sort` | Order |
|---|---|
| `SORT_NONE` (default) | insertion order, as `ciborium` does |
| `SORT_CORE` | bytewise order of the encoded keys (RFC 8949 section 4.2.1, core deterministic encoding) |
| `SORT_LEN_FIRST` | shorter encoded key first, then bytewise (RFC 7049 section 3.9; Go `fxamacker/cbor` `CanonicalEncOptions`) |

The encoder does not remove or reject repeated keys.

```tigr
import tigr_cbor as cbor
import tigr_binformat as bf

def main() -> None:
    doc = bf.value_from_text("M3 i100 i1 i-1 i2 i10 i3").value
    print(bf.bytes_to_hex(cbor.cbor_encode(doc).data))                        # a318640120020a03
    print(bf.bytes_to_hex(cbor.cbor_encode(doc, cbor.SORT_CORE).data))        # a30a031864012002
    print(bf.bytes_to_hex(cbor.cbor_encode(doc, cbor.SORT_LEN_FIRST).data))   # a30a032002186401

main()
```

## Floats

With `shortest_floats=True` a float is written as binary16 or binary32 when that holds the value exactly. So the quiet NaN becomes `f97e00`, while a NaN with a payload keeps the shortest width that preserves it. With `shortest_floats=False` the width of the value is kept (`K_F64` as binary64, `K_F32` as binary32).

```tigr
import tigr_cbor as cbor
import tigr_binformat as bf

def main() -> None:
    one = bf.v_f64(1.0)
    print(bf.bytes_to_hex(cbor.cbor_encode(one).data))                            # f93c00
    print(bf.bytes_to_hex(cbor.cbor_encode(one, cbor.SORT_NONE, False).data))     # fb3ff0000000000000

main()
```

## Appending to a buffer

`cbor_encode_into` appends to `out` and returns the error code. Call it repeatedly to write a CBOR sequence. On error, `out` may already hold part of the item.

```tigr
import tigr_cbor as cbor
import tigr_binformat as bf

def main() -> None:
    out: list[int] = []
    assert cbor.cbor_encode_into(out, bf.v_int(1)) == cbor.ERR_OK
    assert cbor.cbor_encode_into(out, bf.v_str("a")) == cbor.ERR_OK
    print(bf.bytes_to_hex(out))     # 016161

main()
```

## When encoding fails

| Code | Cause |
|---|---|
| `ERR_UNSUPPORTED` | a `K_EXT` value, or a simple value of 20 to 22, 24 to 31, or outside 0 to 255 |
| `ERR_DEPTH` | arrays, maps and tags nested more than `max_depth` |

Text is written as stored. A `K_STR` built with `v_str_bytes` is not checked for valid UTF-8; use `tigr_binformat.text_is_valid` if the bytes come from outside.
