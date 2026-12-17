package text

import "testing"

func TestTitle(t *testing.T) {
	if got := Title("hello wide world"); got != "Hello Wide World" {
		t.Fatalf("Title = %q", got)
	}
}
