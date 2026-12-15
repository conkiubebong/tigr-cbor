# Getting started

## Install

```
daomai install tigr-binformat-0.2.1
daomai install tigr_cbor
```

`tigr_cbor` needs `tigr_binformat`, and installing does not pull dependencies.

To use a clone of the repository instead, pass both module folders:

```
daomai run --path <tigr_cbor> --path <tigr_binformat> app.tg
```

## Imports

- `tigr_cbor` holds the whole API and works with the released v0.1.0.
- `cbor` re-exports the same API under the main module name. It is in the repository but not in v0.1.0; it comes with the next release.

`tigr_binformat` supplies the [`Value` tree](values.md) and the hex helpers.

## Encode and decode

```tigr
import tigr_cbor as cbor
import tigr_binformat as bf

def main() -> None:
    doc = bf.v_map()
    bf.map_put(doc, bf.v_str("name"), bf.v_str("tigr"))
    bf.map_put(doc, bf.v_str("size"), bf.v_int(3))

    enc = cbor.cbor_encode(doc)
    if enc.err != cbor.ERR_OK:
        print(cbor.error_name(enc.err))
        return
    print(bf.bytes_to_hex(enc.data))                # a2646e616d6564746967726473697a6503

    dec = cbor.cbor_decode(enc.data)
    if dec.err != cbor.ERR_OK:
        print(cbor.error_name(dec.err))
        return
    print(bf.as_text(bf.map_get_str(dec.value, "name")))   # tigr
    print(bf.map_get_str(dec.value, "size").i)             # 3

main()
```

Failures are reported as codes in `err`, not as exceptions. Check `err` before using `data` or `value`.

Next: [Encoding](encoding.md), [Decoding](decoding.md).
