package manual

import (
	"strings"
	"testing"
)

func B1enchmarkBuilderStrings(b *testing.B) {
	buf := &strings.Builder{}
	for i := 0; i < b.N; i++ {
		buf.WriteString("Hello World")
	}
	_ = buf.String()
}
func B1enchmarkConcatStrings(b *testing.B) {
	var str string
	for i := 0; i < b.N; i++ {
		str += "Hello World"
	}
	_ = str
}

type Big struct {
	data [1024]int
}

func bad() func() int {
	b := Big{} // ⛔ уходит в кучу

	return func() int {
		return b.data[0]
	}
}

func good() int {
	b := Big{} // ✅ stack
	return b.data[0]
}

func BenchmarkBad(b *testing.B) {
	for i := 0; i < b.N; i++ {
		f := bad()
		_ = f()
	}
}

func BenchmarkGood(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = good()
	}
}

//go test ./pkg/manual -bench=BenchmarkGood -benchmem
//go test ./pkg/manual -bench=. -benchmem
