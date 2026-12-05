package dec128_test

import (
	"math/rand"
	"testing"

	d "github.com/profe-ajedrez/badassitron/dec128"
	"github.com/profe-ajedrez/badassitron/dec128/errors"
	"github.com/profe-ajedrez/badassitron/dec128/uint128"
	"github.com/profe-ajedrez/badassitron/internal/decimalwide"
)

func TestBTAppendAndFormat(t *testing.T) {
	r := rand.New(rand.NewSource(128))
	check := func(v d.Dec128) {
		t.Helper()
		oracle := decimalwide.New(v.Coefficient().BigInt(), int(v.Precision()), v.StoredNegative())
		want := decimalwide.Format(oracle, true)
		if v.IsNaN() {
			want = "NaN"
		}
		var buf [48]byte
		copy(buf[:], "pre:")
		got := v.AppendFixed(buf[:4])
		if string(got) != "pre:"+want || &got[0] != &buf[0] || v.StringFixed() != want || string(v.AppendFixed(nil)) != want {
			t.Fatalf("append %v want %s", v, want)
		}
	}
	for _, v := range []d.Dec128{d.Zero, d.NewStoredZero(19, true), d.NaN(errors.Overflow), d.New(uint128.Max, 0, true), d.New(uint128.Max, 19, false)} {
		check(v)
	}
	for i := 0; i < 10000; i++ {
		check(d.New(uint128.Uint128{Hi: r.Uint64(), Lo: r.Uint64()}, uint8(r.Intn(20)), i%2 == 0))
	}
}

func TestBTStoredZero(t *testing.T) {
	for p := uint8(0); p <= d.MaxPrecision; p++ {
		v := d.NewStoredZero(p, true)
		if !v.IsZero() || !v.StoredNegative() || v.IsNegative() || v.Sign() != 0 || v.Neg().StoredNegative() || v.Abs().StoredNegative() {
			t.Fatalf("zero at %d", p)
		}
	}
	if d.FromString("-0").StoredNegative() {
		t.Fatal("legacy parsing must normalize short negative zero")
	}
}

func TestBTAppendAllocations(t *testing.T) {
	for _, v := range []d.Dec128{d.Zero, d.NewStoredZero(19, true), d.NaN(errors.Overflow), d.New(uint128.Max, 0, true), d.New(uint128.Max, 19, false)} {
		var buf [48]byte
		if n := testing.AllocsPerRun(100, func() { _ = v.AppendFixed(buf[:0]) }); n != 0 {
			t.Fatalf("append allocations: %v", n)
		}
	}
}

var btBytes []byte

func BenchmarkBTAppendFixed(b *testing.B) {
	for _, tc := range []struct{ name, text string }{{"small", "12.3400"}, {"wide", uint128.Max.String()}, {"zero", "-0.000"}} {
		v := d.FromString(tc.text)
		b.Run(tc.name, func(b *testing.B) {
			var buf [48]byte
			b.ReportAllocs()
			for b.Loop() {
				btBytes = v.AppendFixed(buf[:0])
			}
		})
	}
}
