package transport

import "testing"

func TestURLEncoding(t *testing.T) {
	if got := urlEncode("отчёт 1.pdf"); got != "%D0%BE%D1%82%D1%87%D1%91%D1%82%201.pdf" {
		t.Fatalf("urlEncode returned %q", got)
	}
}
