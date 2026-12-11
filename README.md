# tigr-sha256

Hashing for Tigr: the SHA-2 family with a streaming API, SHA-3 and SHAKE, and constant-time comparison helpers.

The module started as a one-function SHA-256. It keeps its name and its original `sha256` import, and now covers the whole hashing domain.

## Capabilities

Install with `daomai install tigr-sha256`. Imports: `sha256`, `sha2`, `sha3`, `subtle`. No dependencies. Verified targets: Windows x64 (interpreter and native release build) and Linux x64 (both test files built with `--target linux-x64` and run natively in WSL Debian).

| Task | Public API | Source owner |
| --- | --- | --- |
| One-shot SHA-224/256/384/512, SHA-512/224, SHA-512/256 | `sha2.sha256`, `sha2.sha512`, `sha2.sha256_hex`, ... | `sha2/__init__.tg` |
| Streaming hash of any of the six | `sha2.Hasher` (`update`, `update_range`, `digest`, `finalize`, `hexdigest`, `copy`, `reset`), `new_sha256()`, `new_hasher("sha384")` | `sha2/_hasher.tg` |
| SHA3-224/256/384/512, SHAKE128/256 (streaming, any output length) | `sha3.sha3_256`, `sha3.shake128(data, n)`, `sha3.Sha3` | `sha3/` |
| Constant-time compare and select, zeroing | `subtle.ct_eq_bytes`, `ct_eq_int`, `ct_select_bytes`, `ct_less_int`, `zeroize` | `subtle.tg` |
| Original API (unchanged names) | `sha256.sha256`, `sha256_hex`, `sha256_h0`, `sha256_compress`, `sha256_k`, `be_word_from`, `rotr32`, `u32_to_be_bytes` | `sha256.tg` |

Data is a `list[int]` of bytes `0..255`.

```tigr
from sha2 import new_sha256, sha512_hex
from sha3 import sha3_256

h = new_sha256()
h.update([97])
h.update([98, 99])
print(h.hexdigest())          # ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad
print(sha512_hex([97, 98, 99]))
print(len(sha3_256([97, 98, 99])))
```

`Hasher.digest()` does not change the state: you can hash a prefix, read the digest and keep going, as with Go's `hash.Hash.Sum`. `copy()` forks the state. Generic code (HMAC in `tigr-hmac`) holds one `Hasher` and reads `block_size` and `digest_size`, so it needs no trait.

## Design

- **Why one `Hasher` class for six algorithms.** Tigr has no traits or interfaces. RustCrypto's `Digest` trait and Go's `hash.Hash` interface exist so that HMAC, HKDF and signatures can be written once. A single class with a variant id gives the same reuse.
- **64-bit rotates are written as two shifts and an or**, not `rotate_right`, because the DaoMai 0.2.4 Linux back end rejects `u64.rotate_right` ("fx_rotr u64"). The speed on Windows is the same.
- **Words are `int` for SHA-256 and `u64` for SHA-512 and Keccak.** Measured with the real compiler: 32-bit words in `int` (masked after each addition) ran about twice as fast as `u32` with `wrapping_add`; `u64` has no masking cost.
- **Round constants are never rebuilt per round** (the v0.1.x code rebuilt a 64-element array in every round). The SHA-3 rotation offsets, lane order and round constants are derived from the FIPS 202 definitions at import time rather than typed in.
- **Whole blocks are hashed straight from the caller's list**, with no copy, through `update_range(data, start, end)`.
- **Dependency removed.** `tigr-bytesutil` is no longer needed; the hex helper is built in.

## Performance

Native release build (`daomai build --release`, DaoMai 0.2.4, Windows x64), 1 MiB buffers, `benchmarks/bench_hash.tg`:

| Algorithm | MB/s |
| --- | --- |
| SHA-256 (v0.1.2 for comparison) | 1.4 |
| SHA-256 | about 35-42 |
| SHA-224 | about 42 |
| SHA-512 | about 58-61 |
| SHA-384 | about 53-61 |
| SHA3-256 | about 14 |

## Constant time: what is and is not claimed

- SHA-2 and Keccak have no secret-dependent branches or table indexes. Round constants are indexed by the round number only. The code uses only data-independent loops, additions, rotations and bitwise operations.
- `subtle.ct_eq_bytes` and the `ct_*` helpers have no early exit and no data-dependent branch in the source. Input lengths are treated as public.
- Not claimed: Tigr gives no guarantee about the machine code, and I did not measure timing on hardware. List indexing includes bounds checks whose outcome does not depend on the secret values. `zeroize` is best effort: earlier copies made by the runtime are out of reach.

## Tests

From a clean checkout, with `daomai` on the path:

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1
```

or one file at a time: `daomai run --path . --path tests tests/test_sha2.tg`. Run from the repository root (the tests read `tests/vectors/`).

- `test_sha2.tg`: 1952 checks. NIST/FIPS 180-4 examples (empty, `abc`, 448 and 896 bit messages, one million `a`), streaming at several splits, copy/reset, the original v0.1 API, `subtle`, and 1860 differential vectors (all six algorithms, lengths 0 to 300 and boundary sizes up to 10007).
- `test_sha3.tg`: 1270 checks. FIPS 202 examples, streaming, SHAKE prefix property and 1254 differential vectors.
- The vectors in `tests/vectors/` were produced by Go's standard library (`crypto/sha256`, `crypto/sha512`, `crypto/sha3`, Go 1.27) and each line was re-checked by the RustCrypto crates `sha2` 0.10 and `sha3` 0.10. Generators: `tests/generators/go` and `tests/generators/rust` (`go run ./sha2gen`, `cargo run --release -- ../../vectors/sha2.txt ../../vectors/sha3.txt`).

## Origin

Implemented from the specifications FIPS 180-4 and FIPS 202. Behavior is compared with Go `crypto/sha256`, `crypto/sha512`, `crypto/sha3` and RustCrypto `sha2`/`sha3` (MIT or Apache-2.0); no code was copied from them. The shape of `subtle` follows Go's `crypto/subtle` and the Rust `subtle` crate.

## Breaking changes and migration

None for importers. Releases from v0.2.0:

- `tigr-bytesutil` is no longer a dependency.
- `sha256_compress` still takes `Array[u32, 8]` and a zero-padded window as before, but it now runs the new core.

## Licenses

- [LICENSE-MIT](LICENSE-MIT)
- [LICENSE-APACHE](LICENSE-APACHE)
