package levels

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/nedpranson/the-christmas-breach/core/assert"
	"github.com/nedpranson/the-christmas-breach/core/user"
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
		whitespaceHex[c] = wsPushNumber + whitespaceNumber(int(c)) + wsOutputChar
	}
}

func whitespaceNumber(n int) string {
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

func whitespaceProgram(pass string) []byte {
	var b strings.Builder
	b.Grow(len(pass) * 16)

	for i := 0; i < len(pass); i++ {
		seq, ok := whitespaceHex[pass[i]]
		assert.True(ok, fmt.Sprintf("level password is not hex: %q", pass[i]))
		b.WriteString(seq)
	}
	b.WriteString(wsEnd)

	return []byte(b.String())
}

func Whitespace(w http.ResponseWriter, r *http.Request) {
	u := user.FromContext(r.Context())
	if u == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	id := LevelFromContext(r.Context())

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="elf_poetry.txt"`)
	w.Write(whitespaceProgram(u.GenerateLevelPassword(id)))
}
