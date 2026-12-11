# Module map

Generated from the current .tg source tree for **tigr-sha256**.

- Distribution/import identifiers: `sha256`

## Capabilities

Install with `daomai install tigr-sha256`. Imports: `sha256`. Dependencies: `tigr-bytesutil` (`byteints`, `hexcodec`). Verified targets: Windows x64 and Linux x64. See the [install commands and example](README.md#install-and-import).

| Task | Public API | Source owner |
| --- | --- | --- |
| Hash a binary buffer | `sha256`, `sha256_hex` | `sha256.tg` |
| Initialize SHA-256 state and compress a 64-byte block | `sha256_h0`, `sha256_compress` | `sha256.tg` |

Input is a complete buffer of bytes in `0..255`. The block API requires caller-supplied padding.

## Source ownership

- `sha256.tg`

## Public API

- `sha256.tg` — `be_word_from(data: list[int], total_len: int, base: int)`
- `sha256.tg` — `rotr32(x: u32, n: int)`
- `sha256.tg` — `sha256_compress(h_in: Array[u32, 8], data: list[int], total_len: int, block_offset: int)`
- `sha256.tg` — `sha256_h0()`
- `sha256.tg` — `sha256_hex(data: list[int])`
- `sha256.tg` — `sha256_k(i: int)`
- `sha256.tg` — `sha256(data: list[int])`
- `sha256.tg` — `u32_to_be_bytes(v: u32, out: list[int])`

## Dependencies

- `sha256.tg` → `byteints`
- `sha256.tg` → `hexcodec`
