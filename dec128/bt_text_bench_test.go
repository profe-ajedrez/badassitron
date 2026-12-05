package dec128

import "testing"

var btString string
var btValue Dec128

func BenchmarkBTText(b *testing.B) {
	for _, tc := range []struct{ name, text string }{{"small", "12.3400"}, {"zero", "-0.000"}, {"wide", "-3402823669209384634633746074317682114.55"}, {"fraction", "0.000000000000000001"}} {
		d := FromString(tc.text)
		if d.IsNaN() {
			b.Fatal(tc.text)
		}
		b.Run(tc.name+"/parse", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				btValue = FromString(tc.text)
			}
		})
		b.Run(tc.name+"/fixed", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				btString = d.StringFixed()
			}
		})
		b.Run(tc.name+"/canonical", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				btString = d.String()
			}
		})
	}
}
