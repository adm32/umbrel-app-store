// Zala Studio Irányítópult – phone codes: six digits that change every 30 seconds (TOTP, RFC 6238),
// known by every authenticator app (iPhone Passwords, Google Authenticator…), and one-time backup codes.

package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/big"
	"net/url"
	"strings"
	"time"
)

// TwoFA is the saved state of the phone-code login. Empty Secret = switched off.
type TwoFA struct {
	Secret string   `json:"secret,omitempty"`
	Codes  []string `json:"backupCodes,omitempty"` // hashes of the backup codes that are still unused
}

func (t TwoFA) On() bool { return t.Secret != "" }

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

const (
	totpStep    = 30
	backupCodes = 8
	backupLen   = 10
)

func newTOTPSecret() string {
	b := make([]byte, 20)
	rand.Read(b)
	return b32.EncodeToString(b)
}

func totpURI(app, secret string) string {
	esc := func(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
	return "otpauth://totp/" + esc(app) + "?secret=" + secret + "&issuer=" + esc(app)
}

func totpCode(secret string, step int64) string {
	key, err := b32.DecodeString(secret)
	if err != nil {
		return ""
	}
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))
	m := hmac.New(sha1.New, key)
	m.Write(msg[:])
	s := m.Sum(nil)
	o := s[len(s)-1] & 15
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(s[o:])&0x7fffffff)%1000000)
}

// checkTOTP allows a clock that is one step (30 s) off. Codes up to step `last` were already used.
func checkTOTP(secret, code string, last int64, now time.Time) (int64, bool) {
	if secret == "" || len(code) != 6 {
		return 0, false
	}
	cur := now.Unix() / totpStep
	for s := cur - 1; s <= cur+1; s++ {
		if s > last && subtle.ConstantTimeCompare([]byte(totpCode(secret, s)), []byte(code)) == 1 {
			return s, true
		}
	}
	return 0, false
}

// newBackupCodes returns the codes to show once, and their hashes to save.
func newBackupCodes(secret string) (plain, hashed []string) {
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(backupLen), nil)
	for i := 0; i < backupCodes; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			panic(err)
		}
		c := fmt.Sprintf("%0*d", backupLen, n)
		plain = append(plain, c[:5]+" "+c[5:])
		hashed = append(hashed, backupHash(secret, c))
	}
	return plain, hashed
}

func backupHash(secret, code string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("backup|" + code))
	return hex.EncodeToString(m.Sum(nil))
}

// digits keeps only the numbers ("123 456" and "123-456" are fine too).
func digits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}
