# CBOR differential tests

Tigr (this module) against Rust `ciborium` and Go `fxamacker/cbor`, byte for byte.

    powershell -NoProfile -ExecutionPolicy Bypass -File tests/diff/run_diff.ps1

It builds the Rust and Go programs, generates cases with `gen.tg` (about 4000 values and 7900 edge inputs,
deterministic), runs both libraries and `check.tg`, and exits 1 when anything unexplained differs.
Environment overrides: `DAOMAI`, `CARGO`, `RUSTUP_HOME`, `CARGO_HOME`, `MINGW_BIN`.

What is compared
- `enc_preferred`: Tigr preferred encoding (insertion order) against ciborium (every case) and Go (cases whose maps
  have at most one entry, because Go maps are unordered).
- `enc_core` and `enc_lenfirst`: Tigr SORT_CORE (RFC 8949 4.2.1) against fxamacker `CoreDetEncOptions`, and SORT_LEN_FIRST
  (RFC 7049 3.9) against `CanonicalEncOptions`.
- `dec_*`: each library decodes Tigr's bytes to the same value; Tigr decodes each library's bytes to the same value.
- `edge_decision_*`: accept or reject on truncated, mutated, indefinite-length and malformed inputs, with the same
  nesting limit (128) and item limit; invalid UTF-8 text strings are in `edge_utf8.txt`.

Documented library differences (counted as `explained`, never silently dropped)
- ciborium: decodes simple values and `undefined` to null or rejects them (no simple values in its Value); decodes tags 2 and 3
  holding byte strings to integers; quiets signalling NaN when narrowing or widening floats; accepts nested indefinite
  chunks inside indefinite strings and two-byte simple values below 32 (RFC 8949 forbids both).
- fxamacker: decodes tags 0 and 1 to time.Time and tags 2 and 3 to big.Int, drops tag 55799, cannot use arrays, maps, tags
  or integers beyond int64 as interface{} map keys, has no simple values in interface{} (those cases are skipped).
- Go and Rust encoders are compared with NaN payload preservation (`NaNConvertPreserveSignal`); `CoreDetEncOptions` itself
  converts every NaN to 0xf97e00.
