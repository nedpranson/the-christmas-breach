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

func Serve06(w http.ResponseWriter, r *http.Request, pass string) {
	blob := ctf.ElfRadioLog
	knownOffset := ctf.ElfRadioKnownOffset
	secretOffset := ctf.ElfRadioSecretOffset
	encodedLen := hex.EncodedLen(user.LevelPasswordLen / 2)

	assert.True(len(pass) == user.LevelPasswordLen, "level password length changed; asset offsets assume a fixed width")
	assert.True(knownOffset >= 0 && knownOffset+encodedLen <= len(blob), "known ciphertext offset %d out of range", knownOffset)
	assert.True(secretOffset >= 0 && secretOffset+encodedLen <= len(blob), "secret ciphertext offset %d out of range", secretOffset)

	password, err := hex.DecodeString(pass)
	assert.NoError(err, "level password must be hex")

	knownPlaintext := []byte("blue_cucumber_is_drinking_milk?!")
	assert.True(len(knownPlaintext) == user.LevelPasswordLen/2, "known plaintext must match the password byte length")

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
