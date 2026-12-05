package dec256

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/profe-ajedrez/badassitron/dec128/errors"
	"github.com/profe-ajedrez/badassitron/dec256/uint256"
	"github.com/profe-ajedrez/badassitron/internal/decimalwide"
)

// Compare against the unchanged wide reference used by Dec512 and formerly Dec256.
func checkBTParse(t *testing.T, text string) {
	t.Helper()
	oracle := decimalwide.Parse(text, 256, int(MaxPrecision))
	want := wrap(oracle)
	got := FromString(text)
	if got != want || FromString([]byte(text)) != want {
		t.Fatalf("parse %q: got %#v want %#v", text, got, want)
	}
	if got.StringFixed() != decimalwide.Format(oracle, true) || got.String() != decimalwide.Format(oracle, false) {
		t.Fatalf("format %q: %q / %q", text, got.StringFixed(), got.String())
	}
}

func TestBTParseAndFormat(t *testing.T) {
	max := uint256.Max.String()
	for _, s := range []string{"", "+", "-", "-0", "-00", "-0.000", "+0.00", ".1", "1.", "1..2", "1e3", " 1", "1\x00", "١", "1_0", max, max + "0", max[:len(max)-1] + "6", strings.Repeat("0", 10000) + "1.20", strings.Repeat("9", 1000) + "x", "1." + strings.Repeat("0", 78), "0." + strings.Repeat("0", 76) + "1"} {
		checkBTParse(t, s)
	}
	r := rand.New(rand.NewSource(512))
	for i := 0; i < 10000; i++ {
		var raw [32]byte
		if _, err := r.Read(raw[:]); err != nil {
			t.Fatal(err)
		}
		d := New(uint256.FromBytes(raw), uint8(r.Intn(int(MaxPrecision)+1)), i%2 == 0)
		oracle := d.core()
		fixed := decimalwide.Format(oracle, true)
		if d.StringFixed() != fixed || d.String() != decimalwide.Format(oracle, false) {
			t.Fatal("format mismatch", d, fixed)
		}
		checkBTParse(t, fixed)
		if i%10 == 0 {
			checkBTParse(t, fixed+"x")
		}
	}
}

func TestBTStoredZero(t *testing.T) {
	for p := uint8(0); p <= MaxPrecision; p++ {
		d := NewStoredZero(p, true)
		if !d.IsZero() || !d.StoredNegative() || d.IsNegative() || d.Sign() != 0 || d.Precision() != p || d.Abs().StoredNegative() || d.Neg().StoredNegative() || !d.Equal(Zero) {
			t.Fatalf("zero at %d", p)
		}
		if d.String() != "0" || d.StringFixed() != NewStoredZero(p, false).StringFixed() {
			t.Fatal("zero output compatibility")
		}
	}
	if !NewStoredZero(MaxPrecision+1, true).IsNaN() || NaN(errors.Overflow).StoredNegative() || New(uint256.Zero, 0, true).StoredNegative() {
		t.Fatal("stored zero constructor contract")
	}
}

func TestBTAppendFixed(t *testing.T) {
	for _, d := range []Dec256{Zero, NewStoredZero(77, true), FromString("-12.3400"), New(uint256.Max, 77, true), New(uint256.Max, 0, false), NaN(errors.Overflow)} {
		var buf [MaxStrLen + 4]byte
		copy(buf[:], "pre:")
		got := d.AppendFixed(buf[:4])
		if string(got) != "pre:"+d.StringFixed() || &got[0] != &buf[0] {
			t.Fatal("append mismatch")
		}
		if string(d.AppendFixed(nil)) != d.StringFixed() {
			t.Fatal("nil append")
		}
		if n := testing.AllocsPerRun(100, func() { _ = d.AppendFixed(buf[:4]) }); n != 0 {
			t.Fatalf("append allocations: %v", n)
		}
	}
	for _, s := range []string{"12.3400", "-0", uint256.Max.String(), "0." + strings.Repeat("0", 76) + "1"} {
		bytes := []byte(s)
		if n := testing.AllocsPerRun(100, func() { btValue = FromString(bytes) }); n != 0 {
			t.Fatalf("parse allocations %q: %v", s, n)
		}
	}
}

func FuzzBTParse(f *testing.F) {
	for _, s := range []string{"", "-0", "123.4500", "1..2", "1e3", uint256.Max.String(), strings.Repeat("0", 200) + "1", "1." + strings.Repeat("0", 78)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) { checkBTParse(t, s) })
}

var btBytes []byte

func BenchmarkBTAppendFixed(b *testing.B) {
	for _, tc := range []struct{ name, text string }{{"small", "12.3400"}, {"wide", uint256.Max.String()}, {"zero", "-0.000"}} {
		d := FromString(tc.text)
		b.Run(tc.name, func(b *testing.B) {
			var buf [MaxStrLen]byte
			b.ReportAllocs()
			for b.Loop() {
				btBytes = d.AppendFixed(buf[:0])
			}
		})
	}
}
