package dec256

import "testing"

var btString string
var btValue Dec256

func BenchmarkBTText(b *testing.B) {
	for _, tc := range []struct{ name, text string }{{"small", "12.3400"}, {"zero", "-0.000"}, {"wide", "-1157920892373161954235709850086879078532699846656405640394575840079131296399.35"}, {"fraction", "0.000000000000000001"}} {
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
