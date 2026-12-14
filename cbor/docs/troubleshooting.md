# Troubleshooting

## Error codes

`error_name(code)` returns the text in the second column.

| Code | Name | Typical cause |
|---|---|---|
| `ERR_OK` (0) | ok | success |
| `ERR_TRUNCATED` (1) | truncated input | the buffer ends inside an item, or a declared count or length is larger than what is left |
| `ERR_MALFORMED` (2) | malformed CBOR | reserved head, stray break, bad chunk, bad simple value |
| `ERR_DEPTH` (3) | nesting too deep | more than `max_depth` levels |
| `ERR_UTF8` (4) | invalid UTF-8 in text string | text that is not UTF-8 with `strict_utf8=True` |
| `ERR_LIMIT` (5) | length or count limit exceeded | over `max_items` or `max_bytes`, or a length of 2**63 or more |
| `ERR_TRAILING` (6) | bytes after the data item | `cbor_decode` on a buffer with more than one item |
| `ERR_UNSUPPORTED` (7) | value kind has no CBOR form | encoding `K_EXT` or a disallowed simple value |
| `ERR_DUPLICATE_KEY` (8) | duplicate map key | `reject_duplicate_keys=True` |
| `ERR_NOT_CANONICAL` (9) | not in canonical form | `canonical=True` |

## Common surprises

**`module not found: tigr_binformat`.** Installing `tigr-cbor` does not install its dependency. Run `daomai install tigr-binformat-0.2.1`, or add `--path <tigr-binformat>`.

**`module not found: cbor`.** The installed v0.1.0 has only `tigr_cbor`.

**`ERR_TRAILING` on data that looks right.** The buffer holds a sequence of items; use [`cbor_decode_prefix`](decoding.md#several-items-in-one-buffer).

**Output differs from another library only in map order.** Pick the matching [`sort` mode](encoding.md#map-key-order).

**Canonical check fails for output of `SORT_LEN_FIRST`.** Pass `sort=SORT_LEN_FIRST` to the decoder too; it expects `SORT_CORE` by default.
