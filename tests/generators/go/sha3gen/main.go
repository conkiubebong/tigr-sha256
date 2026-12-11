// Generates tests/vectors/sha3.txt with Go's standard library (crypto/sha3).
// Run from this directory: go run ./sha3gen > ../../vectors/sha3.txt
// Line format: algorithm<TAB>input hex<TAB>output hex (SHAKE outputs are 200 bytes).
package main

import (
	"crypto/sha3"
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
	r := rng(0x2545f4914f6cdd1d)
	lengths := []int{}
	for i := 0; i <= 200; i++ {
		lengths = append(lengths, i)
	}
	lengths = append(lengths, 271, 272, 273, 335, 336, 337, 1000, 4096)
	for _, n := range lengths {
		in := make([]byte, n)
		for i := range in {
			in[i] = r.next()
		}
		h := hex.EncodeToString(in)
		a := sha3.Sum224(in)
		b := sha3.Sum256(in)
		c := sha3.Sum384(in)
		d := sha3.Sum512(in)
		fmt.Printf("sha3_224\t%s\t%x\n", h, a)
		fmt.Printf("sha3_256\t%s\t%x\n", h, b)
		fmt.Printf("sha3_384\t%s\t%x\n", h, c)
		fmt.Printf("sha3_512\t%s\t%x\n", h, d)
		fmt.Printf("shake128\t%s\t%x\n", h, sha3.SumSHAKE128(in, 200))
		fmt.Printf("shake256\t%s\t%x\n", h, sha3.SumSHAKE256(in, 200))
	}
}
