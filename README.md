# tigr-sha256

SHA-2 (SHA-224, SHA-256, SHA-384, SHA-512), SHA-3 (SHA3-256, SHA3-512, SHAKE), MD5, SHA-1 and constant-time byte comparison. Streaming and one-shot API. Works on Windows x64 and Linux x64.

## Install

```
daomai install tigr-sha256
```

## Quick start

```tigr
# One-shot SHA-256
import sha256
digest = sha256.sha256([97, 98, 99])         # list[int] bytes
print(sha256.sha256_hex([97, 98, 99]))       # "ba7816bf..."

# Streaming SHA-256
import sha2
h = sha2.new_sha256()
h.update([97, 98])
h.update([99])
print(h.hexdigest())    # "ba7816bf..."

# SHA3-256
import sha3
print(sha3.sha3_256_hex([97, 98, 99]))
```

## API

### `sha256(data: list[int]) -> list[int]`
One-shot SHA-256 digest (32 bytes).

### `sha256_hex(data: list[int]) -> str`
One-shot SHA-256 as a lowercase hex string.

### `sha2.new_sha256() -> Hasher` / `sha2.new_sha512() -> Hasher` / etc.
Create a streaming hasher. Also: `new_sha224`, `new_sha384`, `new_sha512_224`, `new_sha512_256`.

### `sha2.new_hasher(name: str) -> Hasher`
Create a hasher by name: `"sha256"`, `"sha512"`, `"sha384"`, `"sha224"`, `"sha512_224"`, `"sha512_256"`.

### `sha2.sha256(data: list[int]) -> list[int]`
One-shot SHA-256. Also: `sha224`, `sha384`, `sha512`, `sha512_224`, `sha512_256`.

### `sha2.sha256_hex(data: list[int]) -> str`
One-shot SHA-256 hex. Also: `sha224_hex`, `sha384_hex`, `sha512_hex`.

### `Hasher.update(data: list[int]) -> None`
Feed bytes to the hasher.

### `Hasher.digest() -> list[int]`
Return the final digest bytes without consuming the hasher.

### `Hasher.hexdigest() -> str`
Return the final digest as a lowercase hex string.

### `sha3.new_sha3_256() -> Sha3` / `sha3.new_sha3_512() -> Sha3` / etc.
Create a SHA-3 streaming hasher. Also: `new_sha3_224`, `new_sha3_384`, `new_shake128`, `new_shake256`.

### `sha3.sha3_256(data: list[int]) -> list[int]`
One-shot SHA3-256. Also: `sha3_224`, `sha3_384`, `sha3_512`.

### `sha3.shake128(data: list[int], n: int) -> list[int]`
SHAKE128 with `n` output bytes. Also: `shake256`.

### `Sha3.update(data: list[int]) -> None`
Feed bytes to the SHA-3 sponge.

### `Sha3.digest() -> list[int]`
Finalize and return the digest.

### `Sha3.read(n: int) -> list[int]`
Squeeze `n` bytes (XOF mode, for SHAKE).

### `md5.md5(data: list[int]) -> list[int]`
One-shot MD5 (legacy — not for security).

### `md5.md5_hex(data: list[int]) -> str`
One-shot MD5 hex.

### `md5.new_md5() -> Hasher`
Streaming MD5 hasher.

### `sha1.sha1(data: list[int]) -> list[int]`
One-shot SHA-1 (legacy — not for security).

### `sha1.sha1_hex(data: list[int]) -> str`
One-shot SHA-1 hex.

### `ct_eq_bytes(a: list[int], b: list[int]) -> bool`
Constant-time byte slice equality (from `subtle`).

### `ct_eq_int(x: int, y: int) -> int`
Constant-time equality: 1 when equal, 0 otherwise.

## Platform support

| Platform | Status |
|----------|--------|
| Windows x64 | ✅ |
| Linux x64 | ✅ |
| Android ARM64 | ❌ |

## License
MIT or Apache-2.0 — see LICENSE files.
