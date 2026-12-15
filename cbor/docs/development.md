# Development

## Layout

| Path | Contents |
|---|---|
| `tigr_cbor/_codec.tg` | encoder and decoder |
| `tigr_cbor/__init__.tg` | public re-exports |
| `cbor/__init__.tg` | main import, re-exports `tigr_cbor` |
| `tests/` | known-answer tests, benchmark, differential harness |

See also the [module map](../MODULE_MAP.md).

## Design

- Input and output are byte lists; the module does no I/O.
- Errors are codes, not exceptions, as in the other modules of this family.
- The value tree comes from `tigr_binformat`, so that it can be shared between codecs.
- Well-formedness is checked, and lengths are validated before allocation.

## Tests

Run from the repository root, with `tigr_binformat` next to it:

```sh
daomai run --path . --path ../tigr_binformat tests/test_appendix_a.tg             # RFC 8949 Appendix A: 82 vectors
daomai run --path . --path ../tigr_binformat tests/test_cbor.tg                   # 107 known-answer checks
powershell -NoProfile -ExecutionPolicy Bypass -File tests/diff/run_diff.ps1       # differential
```

`tests/rfc8949_appendix_a.tsv` holds the hexadecimal items of RFC 8949 Appendix A (also published as https://github.com/cbor/test-vectors); `tests/make_appendix_a.ps1` regenerates `tests/test_appendix_a.tg` from it.

The differential run needs Rust and Go; the [test README](../../tests/diff/README.md) lists the environment overrides and the explained library differences. It generates about 4000 values (3305 compared with `ciborium` preferred encoding, 3050 deterministic and 3050 length-first compared with `fxamacker/cbor`) and about 8200 edge inputs for accept or reject decisions, in both directions, and expects no unexplained mismatch.

For Linux, build the known-answer tests with `--target linux-x64` and run them on Linux.

## Benchmark

```sh
daomai build tests/bench_cbor.tg --path . --path ../tigr_binformat --release -o bench
./bench 200 encode
./bench 200 decode
```

The arguments are the iteration count and the mode. The program prints the number of bytes processed; time the run to get MB/s.

## Origin

Implemented from [RFC 8949](https://www.rfc-editor.org/rfc/rfc8949) and RFC 7049 section 3.9. Rust `ciborium` (Apache-2.0) and Go `fxamacker/cbor` (MIT) were studied for their behavior and serve as oracles in the differential tests; no code was copied (see [UPSTREAM.txt](../../tests/diff/UPSTREAM.txt)). Licensed under MIT or Apache-2.0 ([LICENSE-MIT](../LICENSE-MIT), [LICENSE-APACHE](../LICENSE-APACHE)).
