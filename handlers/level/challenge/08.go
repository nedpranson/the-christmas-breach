package challenge

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/nedpranson/the-christmas-breach/core/assert"
	"github.com/nedpranson/the-christmas-breach/core/user"
	"github.com/nedpranson/the-christmas-breach/ctf"
)

func Serve08(w http.ResponseWriter, r *http.Request, pass string) {
	blob := ctf.ElfRadioLog
	knownOffset := ctf.ElfRadioKnownOffset
	secretOffset := ctf.ElfRadioSecretOffset
	encodedLen := hex.EncodedLen(user.LevelPasswordLen / 2)

	assert.Equal(user.LevelPasswordLen, len(pass), "level password length changed; asset offsets assume a fixed width")
	assert.InBounds(knownOffset, encodedLen, len(blob), "known ciphertext offset %d out of range", knownOffset)
	assert.InBounds(secretOffset, encodedLen, len(blob), "secret ciphertext offset %d out of range", secretOffset)

	password, err := hex.DecodeString(pass)
	assert.NoError(err, "level password must be hex")

	knownPlaintext := []byte("blue_cucumber_is_drinking_milk?!")
	assert.Equal(user.LevelPasswordLen/2, len(knownPlaintext), "known plaintext must match the password byte length")

	// todo: is it ok to use random pad?
	pad := make([]byte, len(password))
	if _, err := rand.Read(pad); err != nil {
		slog.Error("failed to generate one-time pad", "err", err)
		http.Error(w, "Unable to prepare the intercepted log.", http.StatusInternalServerError)
		return
	}

	knownCiphertext := make([]byte, len(pad))
	secretCiphertext := make([]byte, len(pad))
	for i := range pad {
		knownCiphertext[i] = knownPlaintext[i] ^ pad[i]
		secretCiphertext[i] = password[i] ^ pad[i]
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="elf_radio_log.txt"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(blob)))

	w.Write(blob[:knownOffset])
	w.Write([]byte(hex.EncodeToString(knownCiphertext)))
	w.Write(blob[knownOffset+encodedLen : secretOffset])
	w.Write([]byte(hex.EncodeToString(secretCiphertext)))
	w.Write(blob[secretOffset+encodedLen:])
}
