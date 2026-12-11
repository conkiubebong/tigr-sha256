# tigr-sha256

Compute SHA-256 digests of binary buffers in Tigr.

## Capabilities

Install with `daomai install tigr-sha256`. Imports: `sha256`. Dependencies: `tigr-bytesutil` (`byteints`, `hexcodec`). Verified targets: Windows x64 and Linux x64. See the [install commands and example](#install-and-import).

| Task | Public API | Source owner |
| --- | --- | --- |
| Hash a binary buffer | `sha256`, `sha256_hex` | `sha256.tg` |
| Initialize SHA-256 state and compress a 64-byte block | `sha256_h0`, `sha256_compress` | `sha256.tg` |

Input is a complete buffer of bytes in `0..255`. The block API requires caller-supplied padding.

## Install and import

Run both commands in your project:

```sh
daomai install tigr-bytesutil-0.1.5
daomai install tigr-sha256
```

The distribution exposes `sha256.tg` as `sha256`. It uses `byteints` and `hexcodec` from `tigr-bytesutil`. DaoMai 0.2.2 and 0.2.3 require the explicit dependency installation. Save this as `app.tg` and run `daomai run app.tg`.

```tigr
from sha256 import sha256_hex

print(sha256_hex([97, 98, 99]))
```

This prints `ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad`.

Verified native test hosts: windows-x64, linux-x64.
To run the known-answer vectors from this checkout, use `daomai run --path . --path ../tigr-bytesutil --path ../tigr-bytesutil/bytes_utils/exports tests/test_vectors.tg` with `tigr-bytesutil` checked out alongside it.

## Licenses

- [LICENSE-MIT](LICENSE-MIT)
- [LICENSE-APACHE](LICENSE-APACHE)

## API reference

Import each function with `from sha256 import <name>`. Byte buffers use integers from `0` through `255`.

| API | Behavior |
| --- | --- |
| `sha256(data)` | Hash a complete buffer, applying SHA-256 padding internally. Return a 32-byte digest. |
| `sha256_hex(data)` | Hash a complete buffer and return its 64-character lowercase hexadecimal digest. |
| `sha256_h0()` | Return the eight initial SHA-256 chaining words. |
| `sha256_compress(h_in, data, total_len, block_offset)` | Compress one caller-prepared 64-byte block and return the new eight-word state. Pass the logical buffer length and a valid block offset. Padding and final digest serialization are caller responsibilities. |
| `sha256_k(i)` | Get the round constant at zero-based index `0..63`. |
| `rotr32(x, n)` | Rotate a 32-bit word right by `n` bits. |
| `be_word_from(data, total_len, base)` | Read four big-endian bytes from `base`, substituting zero past the logical end. |
| `u32_to_be_bytes(v, out)` | Append four big-endian bytes to the destination list. |


## Module map

See [MODULE_MAP.md](MODULE_MAP.md) for source ownership, public API signatures and import/dependency edges.

