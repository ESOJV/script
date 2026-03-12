package main

import (
	"bytes"
	"github.com/ESOJV/script/count"
	"testing"
)

func TestLineCount(t *testing.T) {
	t.Parallel()
	c, _ := count.NewCounter(count.WithInput(bytes.NewBufferString("1\n2\n3")))
	want := 3
	got := c.Lines()
	if want != got {
		t.Errorf("want %d, got %d", want, got)
	}
}

func TestWithInputFromArgs_SetsInputToGivenPath(t *testing.T) {
	t.Parallel()
	args := []string{"testdata/three_lines.txt"}
	c, err := count.NewCounter(count.WithInputFromArgs(args))
	if err != nil {
		t.Fatal(err)
	}
	want := 3
	got := c.Lines()
	if want != got {
		t.Errorf("want %d, got %d", want, got)
	}
}
