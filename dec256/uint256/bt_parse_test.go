package uint256

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/profe-ajedrez/badassitron/dec128/errors"
)

// Original digit-by-digit parser, kept only as a differential test oracle.
func oldBTParse(s string) (Uint256, errors.Error) {
	var v Uint256
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return Zero, errors.InvalidFormat
		}
		x, e := v.Mul64(10)
		if e != errors.None {
			return Zero, e
		}
		v, e = x.Add64(uint64(s[i] - '0'))
		if e != errors.None {
			return Zero, e
		}
	}
	return v, errors.None
}

func TestBTChunkedParse(t *testing.T) {
	check := func(s string) {
		t.Helper()
		want, e := oldBTParse(s)
		got, err := FromString(s)
		gotBytes, errBytes := FromString([]byte(s))
		if got != want || err != e || gotBytes != want || errBytes != e {
			t.Fatalf("%q: %v %v want %v %v", s, got, err, want, e)
		}
	}
	for _, s := range []string{"", "0", "000", "x", "123x", Max.String(), Max.String() + "0x", strings.Repeat("9", 79) + "x", strings.Repeat("0", 200) + Max.String(), strings.Repeat("9", 19), strings.Repeat("9", 20)} {
		check(s)
	}
	r := rand.New(rand.NewSource(256))
	for i := 0; i < 10000; i++ {
		n := r.Intn(120)
		s := make([]byte, n)
		for j := range s {
			s[j] = byte('0' + r.Intn(10))
		}
		if i%3 == 0 && n > 0 {
			s[r.Intn(n)] = 'x'
		}
		check(string(s))
	}
}
