// Cross-checks tests/vectors/sha2.txt (made by the Go generator) with the
// RustCrypto `sha2` crate. Usage: cargo run --release -- ../../vectors/sha2.txt ../../vectors/sha3.txt
use sha3::digest::{ExtendableOutput, Update, XofReader};
use sha3::{Sha3_224, Sha3_256, Sha3_384, Sha3_512, Shake128, Shake256};
use sha2::{Digest, Sha224, Sha256, Sha384, Sha512, Sha512_224, Sha512_256};

fn main() {
    let path = std::env::args().nth(1).expect("vector file");
    let text = std::fs::read_to_string(path).unwrap();
    let mut n = 0;
    for line in text.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        let input = hex::decode(f[1]).unwrap();
        let want = f[2];
        let got = match f[0] {
            "sha224" => hex::encode(Sha224::digest(&input)),
            "sha256" => hex::encode(Sha256::digest(&input)),
            "sha384" => hex::encode(Sha384::digest(&input)),
            "sha512" => hex::encode(Sha512::digest(&input)),
            "sha512_224" => hex::encode(Sha512_224::digest(&input)),
            "sha512_256" => hex::encode(Sha512_256::digest(&input)),
            other => panic!("unknown {}", other),
        };
        assert_eq!(got, want, "{} len {}", f[0], input.len());
        n += 1;
    }
    println!("rust sha2 agrees on {} vectors", n);
    let text = std::fs::read_to_string(std::env::args().nth(2).expect("sha3 vector file")).unwrap();
    let mut m = 0;
    for line in text.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        let input = hex::decode(f[1]).unwrap();
        let got = match f[0] {
            "sha3_224" => hex::encode(Sha3_224::digest(&input)),
            "sha3_256" => hex::encode(Sha3_256::digest(&input)),
            "sha3_384" => hex::encode(Sha3_384::digest(&input)),
            "sha3_512" => hex::encode(Sha3_512::digest(&input)),
            "shake128" => {
                let mut x = Shake128::default();
                x.update(&input);
                let mut out = vec![0u8; 200];
                x.finalize_xof().read(&mut out);
                hex::encode(out)
            }
            "shake256" => {
                let mut x = Shake256::default();
                x.update(&input);
                let mut out = vec![0u8; 200];
                x.finalize_xof().read(&mut out);
                hex::encode(out)
            }
            other => panic!("unknown {}", other),
        };
        assert_eq!(got, f[2], "{} len {}", f[0], input.len());
        m += 1;
    }
    println!("rust sha3 agrees on {} vectors", m);
}

