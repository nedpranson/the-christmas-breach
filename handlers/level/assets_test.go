package level

import (
	"bytes"
	"testing"
)

func TestAssetOffsets(t *testing.T) {
	placeholder := bytes.Repeat([]byte("X"), 64)

	for id, lvl := range levels {
		if lvl.asset == nil {
			continue
		}
		got := lvl.asset.data[lvl.asset.offset : lvl.asset.offset+64]
		if !bytes.Equal(got, placeholder) {
			t.Fatalf("level %d (%s): got %q at offset %d, want 64 X's", id, lvl.asset.name, got, lvl.asset.offset)
		}
	}
}
