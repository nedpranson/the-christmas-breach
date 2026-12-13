package challenge

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/nedpranson/the-christmas-breach/core/assert"
)

const (
	wsSpace = ' '
	wsTab   = '\t'
	wsLF    = '\n'
)

const (
	wsPushNumber = "  "     // S S
	wsOutputChar = "\t\n  " // T L S S
	wsEnd        = "\n\n\n" // L L L
)

const hexDigits = "0123456789abcdef"

var whitespaceHex = map[byte]string{}

func init() {
	for i := 0; i < len(hexDigits); i++ {
		c := hexDigits[i]
		whitespaceHex[c] = wsPushNumber + wsNum(int(c)) + wsOutputChar
	}
}

func wsNum(n int) string {
	bits := strconv.FormatInt(int64(n), 2)

	var b strings.Builder
	b.WriteByte(wsSpace) // positive sign
	for _, bit := range bits {
		if bit == '1' {
			b.WriteByte(wsTab)
		} else {
			b.WriteByte(wsSpace)
		}
	}
	b.WriteByte(wsLF)

	return b.String()
}

func Serve07(w http.ResponseWriter, r *http.Request, pass string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="elf_poetry.txt"`)

	for i := 0; i < len(pass); i++ {
		seq, ok := whitespaceHex[pass[i]]
		assert.True(ok, "level password is not hex: %q", pass[i])
		io.WriteString(w, seq)
	}
	io.WriteString(w, wsEnd)
}
