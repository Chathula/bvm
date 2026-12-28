package command

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/chathula/bvm/util"
	"github.com/fatih/color"
)

func TestFailPreservesCause(t *testing.T) {
	cause := &os.PathError{Op: "open", Path: "100% done", Err: os.ErrNotExist}
	for _, noColor := range []bool{false, true} {
		t.Run(map[bool]string{true: "plain", false: "colored"}[noColor], func(t *testing.T) {
			original := color.NoColor
			color.NoColor = noColor
			t.Cleanup(func() { color.NoColor = original })

			err := fail("install %s: %w", "1.2.3", cause)
			if !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("lost underlying error: %v", err)
			}
			var pathErr *os.PathError
			if !errors.As(err, &pathErr) || pathErr != cause {
				t.Fatalf("lost path error: %v", err)
			}
			if want := color.RedString("install %s: %v", "1.2.3", cause); err.Error() != want {
				t.Fatalf("got %q, want %q", err, want)
			}
		})
	}
}

func TestResolveVersionArgExplicitWins(t *testing.T) {
	tmp := t.TempDir()
	t.Chdir(tmp)
	os.WriteFile(filepath.Join(tmp, rcFileName), []byte("1.0.0\n"), 0o644)

	if got := resolveVersionArg("2.0.0"); got != "2.0.0" {
		t.Fatalf("resolveVersionArg(2.0.0) = %q, want explicit arg to win", got)
	}
}

func TestResolveVersionArgReadsRCFile(t *testing.T) {
	cases := map[string]string{
		"1.2.3\n":                 "1.2.3",
		"\n# comment\n v1.4.0 \n": "v1.4.0",
		"latest":                  "latest",
	}
	for content, want := range cases {
		tmp := t.TempDir()
		t.Chdir(tmp)
		os.WriteFile(filepath.Join(tmp, rcFileName), []byte(content), 0o644)

		if got := resolveVersionArg(""); got != want {
			t.Fatalf("rc %q resolved to %q, want %q", content, got, want)
		}
	}
}

func TestResolveVersionArgEmptyCases(t *testing.T) {
	t.Run("no file yields empty", func(t *testing.T) {
		t.Chdir(t.TempDir())
		if got := resolveVersionArg(""); got != "" {
			t.Fatalf("resolveVersionArg() = %q, want empty", got)
		}
	})
	t.Run("comment-only file yields empty", func(t *testing.T) {
		tmp := t.TempDir()
		t.Chdir(tmp)
		os.WriteFile(filepath.Join(tmp, rcFileName), []byte("\n# only comments\n"), 0o644)
		if got := resolveVersionArg(""); got != "" {
			t.Fatalf("resolveVersionArg() = %q, want empty", got)
		}
	})
}

func TestUseReadsRCWithAndWithoutVPrefix(t *testing.T) {
	setupCommandEnv(t)
	quietShim(t)

	for _, rcValue := range []string{"v1.4.0", "1.4.0"} {
		t.Run(rcValue, func(t *testing.T) {
			fakeInstall(t, "v1.4.0")
			t.Chdir(t.TempDir())

			if err := Use(false, true, rcValue); err != nil {
				t.Fatalf("Use(--save %q) error = %v", rcValue, err)
			}
			_, pin := util.FindRCHere()
			if pin != "v1.4.0" {
				t.Fatalf("pin = %q, want v1.4.0", pin)
			}
		})
	}
}
