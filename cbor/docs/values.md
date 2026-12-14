# Values

The encoder takes, and the decoder returns, a `tigr_binformat.Value`. Its `kind` says which fields are meaningful.

| CBOR item | `kind` | Build with | Read from |
|---|---|---|---|
| integer in the signed 64-bit range | `K_INT` | `v_int(n)` | `i` |
| integer 2**63 to 2**64-1 | `K_UINT` | `v_uint(bits)` | `i` (unsigned bit pattern) |
| integer -2**64 to -2**63-1 | `K_NEGBIG` | `v_negbig(n)` | `i` = `n`, the value is `-1 - n` |
| byte string | `K_BYTES` | `v_bytes(data)` | `b` |
| text string | `K_STR` | `v_str(s)`, `v_str_bytes(data)` | `b` (UTF-8 bytes), `as_text(v)` |
| array | `K_ARRAY` | `v_array()`, `array_push` | `items` |
| map (ordered pairs, any key type) | `K_MAP` | `v_map()`, `map_put` | `keys`, `items`, `map_get_str` |
| tag | `K_TAG` | `v_tag(number, content)` | `i`, `items[0]` |
| false, true | `K_BOOL` | `v_bool(flag)` | `i` (0 or 1) |
| null | `K_NIL` | `v_nil()` | - |
| undefined and other simple values | `K_SIMPLE` | `v_simple(n)` (undefined is 23) | `i` |
| float | `K_F64` | `v_f64(x)`, `v_f64_bits(bits)` | `i` (binary64 bits) |

Notes:

- The decoder returns every float as `K_F64`: half and single precision are widened exactly, and NaN payloads are kept. The encoder also accepts `K_F32` (`v_f32_bits`).
- The decoder returns one representation per number.
- Bignum tags 2 and 3 stay `K_TAG` with a byte string as content.
- `K_EXT` (a MessagePack extension) has no CBOR form; encoding it fails.

## Text notation

`tigr_binformat` can parse and print a compact notation, convenient for tests and debugging: `N T F` for null, true, false; `i<dec>`, `u<dec>`, `m<dec>` for integers; `d<16 hex>` for float bits; `s<hex>` and `b<hex>` for strings; `A<n>` and `M<n>` followed by the elements; `X<dec>` followed by the tagged value; `P<dec>` for a simple value.

```tigr
import tigr_cbor as cbor
import tigr_binformat as bf

def main() -> None:
    item = bf.v_tag(1, bf.v_int(1363896240))
    list_value = bf.v_array()
    bf.array_push(list_value, item)
    bf.array_push(list_value, bf.v_bytes([1, 255]))
    bf.array_push(list_value, bf.v_simple(23))

    enc = cbor.cbor_encode(list_value)
    print(bf.bytes_to_hex(enc.data))                                  # 83c11a514b67b04201fff7
    print(bf.value_to_text(cbor.cbor_decode(enc.data).value))         # A3 X1 i1363896240 b01ff P23

main()
```
