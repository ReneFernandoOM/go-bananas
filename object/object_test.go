package object

import "testing"

func TestStringHashKey(t *testing.T) {
	hash1 := &String{"Hello world"}
	hash2 := &String{"Hello world"}

	diff1 := &String{"My name is Johny"}
	diff2 := &String{"My name is Johny"}

	if hash1.HashKey() != hash2.HashKey() {
		t.Fatalf("hash1 and hash2 havesame content different hashes")
	}

	if diff1.HashKey() != diff2.HashKey() {
		t.Fatalf("hash1 and hash2 havesame content different hashes")
	}

	if hash1.HashKey() == diff1.HashKey() {
		t.Fatalf("hash1 and diff1 have different content but same hashes")
	}
}

func TestBoolHashKey(t *testing.T) {
	hash1 := &Boolean{true}
	hash2 := &Boolean{true}

	diff1 := &Boolean{false}
	diff2 := &Boolean{false}

	if hash1.HashKey() != hash2.HashKey() {
		t.Fatalf("hash1 and hash2 havesame content different hashes")
	}

	if diff1.HashKey() != diff2.HashKey() {
		t.Fatalf("hash1 and hash2 havesame content different hashes")
	}

	if hash1.HashKey() == diff1.HashKey() {
		t.Fatalf("hash1 and diff1 have different content but same hashes")
	}
}

func TestIntegerHashKey(t *testing.T) {
	hash1 := &Integer{10}
	hash2 := &Integer{10}

	diff1 := &Integer{20}
	diff2 := &Integer{20}

	if hash1.HashKey() != hash2.HashKey() {
		t.Fatalf("hash1 and hash2 havesame content different hashes")
	}

	if diff1.HashKey() != diff2.HashKey() {
		t.Fatalf("hash1 and hash2 havesame content different hashes")
	}

	if hash1.HashKey() == diff1.HashKey() {
		t.Fatalf("hash1 and diff1 have different content but same hashes")
	}
}
