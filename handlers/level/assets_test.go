package level

import (
	"bytes"
	"testing"
)

func TestAssetOffsets(t *testing.T) {
	placeholder := bytes.Repeat([]byte("X"), 64)

	for id, asset := range assets {
		got := asset.data[asset.offset : asset.offset+64]
		if !bytes.Equal(got, placeholder) {
			t.Fatalf("level %d (%s): got %q at offset %d, want 64 X's", id, asset.name, got, asset.offset)
		}
	}
}
