package bitstr

import (
	"github.com/ipfs/go-libdht/kad/key"
	"testing"

	"github.com/ipfs/go-libdht/kad/key/test"
)

// TestBitStrKey7 tests a strange 7-bit Kademlia key
func TestBitStrKey7(t *testing.T) {
	tester := &test.KeyTester[Key]{
		Key0:     Key("0000000"),
		Key1:     Key("0000001"),
		Key2:     Key("0000010"),
		Key1xor2: Key("0000011"),
		Key100:   Key("1000000"),
		Key010:   Key("0100000"),
		KeyX:     Key("1010110"),
	}

	tester.RunTests(t)
}

func TestBitOutOfRangeAtLen(t *testing.T) {
	k := Key("1010")
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic for index == len(k)")
		}
		if r != key.BitPanicMsg {
			t.Fatalf("expected panic %q, got %v", key.BitPanicMsg, r)
		}
	}()
	_ = k.Bit(len(k))
}
