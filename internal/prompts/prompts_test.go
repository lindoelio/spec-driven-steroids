package prompts

import "testing"

func TestChecksumIsStableAndVersioned(t *testing.T) {
	if Version == "" {
		t.Fatal("the prompt version is empty")
	}
	first, err := Checksum()
	if err != nil {
		t.Fatal(err)
	}
	second, err := Checksum()
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatal("the prompt checksum is not deterministic")
	}
	if len(first) != 64 {
		t.Fatalf("checksum length = %d, want 64", len(first))
	}
}
