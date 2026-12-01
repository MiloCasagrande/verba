// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package compiler

import (
	"encoding/binary"
	"math/bits"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MiloCasagrande/verba/internal/po"
)

func TestHashStreamingMatchesXxhash64WithSeedZero(t *testing.T) {
	hasher := NewHasher(0)
	cases := []struct {
		msgctxt string
		msgid   string
	}{
		{"", "hello_world"},
		{"cart", "items_count"},
		// >= 64 bytes to exercise the 32-byte stripe loop in xxhash64WithSeed
		{"checkout_flow_navigation_header", strings.Repeat("long_message_identifier_", 4)},
	}

	for _, tc := range cases {
		gotStream := hasher.HashStreaming(tc.msgctxt, tc.msgid)
		gotSeeded := xxhash64WithSeed(tc.msgctxt, tc.msgid, 0)
		if gotStream != gotSeeded {
			t.Errorf("HashStreaming(%q, %q) = %#x, xxhash64WithSeed(..., 0) = %#x", tc.msgctxt, tc.msgid, gotStream, gotSeeded)
		}
	}
}

// invRound64 inverts round64(acc, val) for a known accumulator acc and target state.
func invRound64(acc, target uint64) uint64 {
	// Modular multiplicative inverses mod 2^64 for prime64_1 and prime64_2
	const invPrime1 uint64 = 0x0887493432badb37
	const invPrime2 uint64 = 0x0ba79078168d4baf
	x := target * invPrime1
	x = bits.RotateLeft64(x, -31)
	return (x - acc) * invPrime2
}

func TestCompileRejectsHashCollisions(t *testing.T) {
	// Runtimes always hash with seed 0, so a collision cannot be worked
	// around by changing the seed; the compiler must refuse the catalog.
	// ponytail: algebraic 2-block xxHash64 collision avoids brute-force search or mock interfaces
	var seed uint64
	v1Init := seed + prime64_1 + prime64_2
	makeCollidingEntry := func(midState uint64) po.Entry {
		var buf [64]byte
		p1 := invRound64(v1Init, midState)
		q1 := invRound64(midState, 0x123456789abcdef0)
		binary.LittleEndian.PutUint64(buf[0:8], p1)
		binary.LittleEndian.PutUint64(buf[32:40], q1)
		// buf[31] == 0x00, so MsgCtxt (buf[0:31]) + "\x00" + MsgID (buf[32:64]) == buf[0:64]
		return po.Entry{
			MsgCtxt: string(buf[0:31]),
			MsgID:   string(buf[32:64]),
		}
	}

	e1 := makeCollidingEntry(0)
	e2 := makeCollidingEntry(bits.RotateLeft64(^uint64(0), 31) * prime64_1)

	h0 := NewHasher(0)
	if h0.HashStreaming(e1.MsgCtxt, e1.MsgID) != h0.HashStreaming(e2.MsgCtxt, e2.MsgID) {
		t.Fatalf("expected synthetic entries to collide at seed 0")
	}

	err := NewCompiler("en").CompileEntries([]po.Entry{e1, e2}, filepath.Join(t.TempDir(), "x.smo"))
	if err == nil || !strings.Contains(err.Error(), "collision") {
		t.Errorf("CompileEntries err = %v, want a hash collision error", err)
	}
}
