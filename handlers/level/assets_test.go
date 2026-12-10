package level

import (
	"bytes"
	"testing"
)

func TestAssetOffsets(t *testing.T) {
	placeholder := bytes.Repeat([]byte("X"), levelPasswordLen)

	for id, lvl := range levels {
		if lvl.asset == nil {
			continue
		}
		got := lvl.asset.data[lvl.asset.offset : lvl.asset.offset+levelPasswordLen]
		if !bytes.Equal(got, placeholder) {
			t.Fatalf("level %d (%s): got %q at offset %d, want %d X's", id, lvl.asset.name, got, lvl.asset.offset, levelPasswordLen)
		}
	}
}
