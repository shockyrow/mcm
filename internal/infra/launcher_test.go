package infra

import (
	"reflect"
	"testing"
)

func TestSplitCommandPreservesWindowsPathSeparators(t *testing.T) {
	got, err := splitCommand(`"C:\Program Files\Editor\editor.exe" --wait`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{`C:\Program Files\Editor\editor.exe`, "--wait"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitCommand() = %#v, want %#v", got, want)
	}
}

func TestSplitCommandSupportsEscapedSpaces(t *testing.T) {
	got, err := splitCommand(`editor path\ with\ spaces/file`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"editor", "path with spaces/file"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitCommand() = %#v, want %#v", got, want)
	}
}
