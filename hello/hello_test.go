package hello

import (
	"bytes"
	"testing"
)

func TestPrintPrintsHelloMessageToOutput(t *testing.T) {
	t.Parallel()
	buf := new(bytes.Buffer)

	p := NewPrinter()
	p.Output = buf
	p.Print()

	want := "Hello, world\n"
	got := buf.String()

	if want != got {
		t.Errorf("want %q, got %q", want, got)
	}
}
