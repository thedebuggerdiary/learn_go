package greet_test

import (
	"testing"

	"github.com/debuggerdiary/greet"
)

func TestHello(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"with name", "Alice", "Hello, Alice!"},
		{"empty name", "", "Hello, World!"},
		{"unicode", "世界", "Hello, 世界!"},
		{"emoji", "🤖", "Hello, 🤖!"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := greet.Hello(tc.input)
			if got != tc.want {
				t.Errorf("Hello(%q) = %q; want %q", tc.input, got, tc.want)
			}
		})
	}
}

func BenchmarkHello(b *testing.B) {
	for i := 0; i < b.N; i++ {
		greet.Hello("Alice")
	}
}
