// Generates tests/vectors/legacy.txt (MD5 and SHA-1) with Go's standard library.
// Run from this directory: go run ./legacygen > ../../vectors/legacy.txt
// Line format: algorithm<TAB>input hex<TAB>digest hex
package main

import (
	"crypto/md5"
	"crypto/sha1"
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
		fmt.Printf("md5\t%s\t%x\n", h, md5.Sum(in))
		fmt.Printf("sha1\t%s\t%x\n", h, sha1.Sum(in))
	}
}
