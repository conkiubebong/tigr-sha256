# Module map

Generated from the current .tg source tree for **tigr-sha256**.

- Distribution/import identifiers: `sha256`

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
