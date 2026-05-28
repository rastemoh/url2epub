package slug

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMake(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Hello, World!", "hello-world"},
		{"  spaces   everywhere  ", "spaces-everywhere"},
		{"Unicode: café résumé", "unicode-caf-r-sum"},
		{"", "untitled"},
		{"------", "untitled"},
	}

	for _, c := range cases {
		got := Make(c.in)
		if got != c.want {
			t.Errorf("Make(%q) = %q, want %q", c.in, got, c.want)
		}
		if len(got) > 80 {
			t.Errorf("Make(%q) length = %d, want <= 80", c.in, len(got))
		}
	}
}

func TestMake_Truncates(t *testing.T) {
	long := ""
	for i := 0; i < 200; i++ {
		long += "a"
	}
	got := Make(long)
	if len(got) > 80 {
		t.Errorf("Make(long) length = %d, want <= 80", len(got))
	}
}

func TestUniquePath(t *testing.T) {
	dir := t.TempDir()
	// Pre-create two files to force collisions.
	for _, name := range []string{"foo.epub", "foo-1.epub"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := UniquePath(dir, "foo", ".epub")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "foo-2.epub")
	if got != want {
		t.Errorf("UniquePath = %q, want %q", got, want)
	}
}
