package main

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestRepeat(t *testing.T) {
	in := []string{"a", "b"}
	got := Repeat(in, 3)
	want := []string{"a", "a", "a", "b", "b", "b"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestRepeatOne(t *testing.T) {
	in := []string{"a"}
	got := Repeat(in, 1)
	if !reflect.DeepEqual(got, in) {
		t.Errorf("n=1 should be unchanged: %v", got)
	}
}

func TestRepeatSep(t *testing.T) {
	in := []string{"x"}
	got := RepeatSep(in, 3, ",")
	if got[0] != "x,x,x" {
		t.Errorf("got %q", got[0])
	}
}

func TestRepeatReaderOnly(t *testing.T) {
	in := strings.NewReader("abc\n123\nxyz\n")
	var sb strings.Builder
	re := regexp.MustCompile(`^\d+$`)
	if err := RepeatReader(in, &sb, 2, "", re); err != nil {
		t.Fatal(err)
	}
	out := sb.String()
	// 只有 123 被重复，其余原样。
	if !strings.Contains(out, "123\n123\n") {
		t.Errorf("digit line not repeated: %q", out)
	}
	if strings.Count(out, "abc") != 1 {
		t.Errorf("non-matching line should appear once: %q", out)
	}
}
