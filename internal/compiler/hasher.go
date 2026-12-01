// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package compiler

import (
	"fmt"
	"math/bits"

	"github.com/MiloCasagrande/verba/internal/po"
	"github.com/cespare/xxhash/v2"
)

const (
	prime64_1 uint64 = 11400714785074694791
	prime64_2 uint64 = 14029467366897019727
	prime64_3 uint64 = 1609587929392839161
	prime64_4 uint64 = 9650029242287828579
	prime64_5 uint64 = 2870177450012600261
)

// Hasher provides streaming 64-bit hashing with collision detection and seed stepping.
type Hasher struct {
	seed   uint64
	digest *xxhash.Digest
}

// NewHasher returns a new Hasher initialized with the given seed.
func NewHasher(seed uint64) *Hasher {
	return &Hasher{
		seed:   seed,
		digest: xxhash.New(),
	}
}

// Seed returns the current seed.
func (h *Hasher) Seed() uint64 {
	return h.seed
}

// SetSeed sets a new seed.
func (h *Hasher) SetSeed(seed uint64) {
	h.seed = seed
}

// HashStreaming computes the 64-bit composite hash for msgctxt + "\x00" + msgid.
// When seed == 0, it uses the zero-allocation streaming xxhash.Digest.
func (h *Hasher) HashStreaming(msgctxt, msgid string) uint64 {
	if h.seed == 0 {
		h.digest.Reset()
		h.digest.WriteString(msgctxt)
		h.digest.WriteString("\x00")
		h.digest.WriteString(msgid)
		return h.digest.Sum64()
	}

	// For non-zero seed, evaluate xxHash64 with custom seed
	return xxhash64WithSeed(msgctxt, msgid, h.seed)
}

func round64(acc, val uint64) uint64 {
	acc += val * prime64_2
	acc = bits.RotateLeft64(acc, 31)
	acc *= prime64_1
	return acc
}

func mergeRound64(acc, val uint64) uint64 {
	val = round64(0, val)
	acc ^= val
	acc = acc*prime64_1 + prime64_4
	return acc
}

// xxhash64WithSeed calculates 64-bit xxHash with an explicit non-zero seed.
func xxhash64WithSeed(msgctxt, msgid string, seed uint64) uint64 {
	data := make([]byte, 0, len(msgctxt)+1+len(msgid))
	data = append(data, msgctxt...)
	data = append(data, 0)
	data = append(data, msgid...)

	length := len(data)
	idx := 0
	var h64 uint64

	if length >= 32 {
		v1 := seed + prime64_1 + prime64_2
		v2 := seed + prime64_2
		v3 := seed
		v4 := seed - prime64_1

		limit := length - 32
		for idx <= limit {
			p1 := uint64(data[idx]) | uint64(data[idx+1])<<8 | uint64(data[idx+2])<<16 | uint64(data[idx+3])<<24 |
				uint64(data[idx+4])<<32 | uint64(data[idx+5])<<40 | uint64(data[idx+6])<<48 | uint64(data[idx+7])<<56
			p2 := uint64(data[idx+8]) | uint64(data[idx+9])<<8 | uint64(data[idx+10])<<16 | uint64(data[idx+11])<<24 |
				uint64(data[idx+12])<<32 | uint64(data[idx+13])<<40 | uint64(data[idx+14])<<48 | uint64(data[idx+15])<<56
			p3 := uint64(data[idx+16]) | uint64(data[idx+17])<<8 | uint64(data[idx+18])<<16 | uint64(data[idx+19])<<24 |
				uint64(data[idx+20])<<32 | uint64(data[idx+21])<<40 | uint64(data[idx+22])<<48 | uint64(data[idx+23])<<56
			p4 := uint64(data[idx+24]) | uint64(data[idx+25])<<8 | uint64(data[idx+26])<<16 | uint64(data[idx+27])<<24 |
				uint64(data[idx+28])<<32 | uint64(data[idx+29])<<40 | uint64(data[idx+30])<<48 | uint64(data[idx+31])<<56

			v1 = round64(v1, p1)
			v2 = round64(v2, p2)
			v3 = round64(v3, p3)
			v4 = round64(v4, p4)
			idx += 32
		}

		h64 = bits.RotateLeft64(v1, 1) + bits.RotateLeft64(v2, 7) + bits.RotateLeft64(v3, 12) + bits.RotateLeft64(v4, 18)
		h64 = mergeRound64(h64, v1)
		h64 = mergeRound64(h64, v2)
		h64 = mergeRound64(h64, v3)
		h64 = mergeRound64(h64, v4)
	} else {
		h64 = seed + prime64_5
	}

	h64 += uint64(length)

	for idx+8 <= length {
		k1 := uint64(data[idx]) | uint64(data[idx+1])<<8 | uint64(data[idx+2])<<16 | uint64(data[idx+3])<<24 |
			uint64(data[idx+4])<<32 | uint64(data[idx+5])<<40 | uint64(data[idx+6])<<48 | uint64(data[idx+7])<<56
		k1 = round64(0, k1)
		h64 ^= k1
		h64 = bits.RotateLeft64(h64, 27)*prime64_1 + prime64_4
		idx += 8
	}

	if idx+4 <= length {
		k1 := uint64(data[idx]) | uint64(data[idx+1])<<8 | uint64(data[idx+2])<<16 | uint64(data[idx+3])<<24
		h64 ^= k1 * prime64_1
		h64 = bits.RotateLeft64(h64, 23)*prime64_2 + prime64_3
		idx += 4
	}

	for idx < length {
		k1 := uint64(data[idx])
		h64 ^= k1 * prime64_5
		h64 = bits.RotateLeft64(h64, 11) * prime64_1
		idx++
	}

	h64 ^= h64 >> 33
	h64 *= prime64_2
	h64 ^= h64 >> 29
	h64 *= prime64_3
	h64 ^= h64 >> 32

	return h64
}

// FindCollisionFreeSeed checks all entries for 64-bit hash collisions.
// If any collision is found, the seed is stepped until zero collisions occur.
func FindCollisionFreeSeed(entries []po.Entry) (*Hasher, error) {
	hasher := NewHasher(0)
	maxIterations := 1000

	for attempt := 0; attempt < maxIterations; attempt++ {
		seen := make(map[uint64]string, len(entries))
		hasCollision := false

		for i := range entries {
			e := &entries[i]
			h := hasher.HashStreaming(e.MsgCtxt, e.MsgID)
			key := e.MsgCtxt + "\x00" + e.MsgID
			if existing, collision := seen[h]; collision && existing != key {
				hasCollision = true
				break
			}
			seen[h] = key
		}

		if !hasCollision {
			return hasher, nil
		}

		// Collision occurred; step seed
		hasher.SetSeed(hasher.Seed() + 1)
	}

	return nil, fmt.Errorf("unable to find collision-free seed after %d attempts", maxIterations)
}
