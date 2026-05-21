package service

import "testing"

func TestValidLuhn(t *testing.T) {
	tests := []struct {
		name   string
		number string
		want   bool
	}{
		{"валидный 12345678903", "12345678903", true},
		{"валидный 79927398713", "79927398713", true},
		{"невалидный 12345678901", "12345678901", false},
		{"невалидный 12345678902", "12345678902", false},
		{"пустая строка", "", false},
		{"с буквой", "12a45678903", false},
		{"с пробелом", "1234 5678903", false},
		{"с дефисом", "1234-5678903", false},
		{"одна цифра 0", "0", true},
		{"одна цифра 5", "5", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidLuhn(tt.number)
			if got != tt.want {
				t.Errorf("ValidLuhn(%q) = %v, want %v", tt.number, got, tt.want)
			}
		})
	}
}
