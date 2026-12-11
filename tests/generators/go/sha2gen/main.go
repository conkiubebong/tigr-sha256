// Generates tests/vectors/sha2.txt with Go's standard library.
// Run from this directory: go run ./sha2gen > ../../vectors/sha2.txt
// Line format: algorithm<TAB>input hex<TAB>digest hex
package main

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
)

type rng uint64

func (r *rng) next() byte {
	*r ^= *r << 13
	*r ^= *r >> 7
	*r ^= *r << 17
	return byte(*r >> 24)
}

func main() {
	r := rng(0x9e3779b97f4a7c15)
	lengths := []int{}
	for i := 0; i <= 300; i++ {
		lengths = append(lengths, i)
	}
	lengths = append(lengths, 511, 512, 513, 1000, 1023, 1024, 1025, 4096, 10007)
	for _, n := range lengths {
		in := make([]byte, n)
		for i := range in {
			in[i] = r.next()
		}
		h := hex.EncodeToString(in)
		s224 := sha256.Sum224(in)
		s256 := sha256.Sum256(in)
		s384 := sha512.Sum384(in)
		s512 := sha512.Sum512(in)
		s512224 := sha512.Sum512_224(in)
		s512256 := sha512.Sum512_256(in)
		fmt.Printf("sha224\t%s\t%x\n", h, s224)
		fmt.Printf("sha256\t%s\t%x\n", h, s256)
		fmt.Printf("sha384\t%s\t%x\n", h, s384)
		fmt.Printf("sha512\t%s\t%x\n", h, s512)
		fmt.Printf("sha512_224\t%s\t%x\n", h, s512224)
		fmt.Printf("sha512_256\t%s\t%x\n", h, s512256)
	}
}

