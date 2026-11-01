package files

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/transcript1-com/cli/internal/inputs"
)

func touch(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestExisting(t *testing.T) {
	t.Run("finds the output of a file input", func(t *testing.T) {
		dir := t.TempDir()
		want := touch(t, dir, "lecture.txt")
		got, ok := Existing(dir, buildFileInput("/m/lecture.mp3"), "text", false)
		if !ok {
			t.Fatalf("got %q, %v", got, ok)
		}

		if got != want {
			t.Fatalf("got %q, %v", got, ok)
		}
	})

	t.Run("finds the output of a link by its video id", func(t *testing.T) {
		dir := t.TempDir()
		want := touch(t, dir, "Anything [dQw4w9WgXcQ].txt")
		got, ok := Existing(dir, buildLinkInput(), "text", false)
		if !ok {
			t.Fatalf("got %q, %v", got, ok)
		}

		if got != want {
			t.Fatalf("got %q, %v", got, ok)
		}
	})

	t.Run("ignores another format", func(t *testing.T) {
		dir := t.TempDir()
		touch(t, dir, "lecture.srt")
		touch(t, dir, "Anything [dQw4w9WgXcQ].srt")
		if got, ok := Existing(dir, buildFileInput("/m/lecture.mp3"), "text", false); ok {
			t.Fatalf("found %q", got)
		}

		if got, ok := Existing(dir, buildLinkInput(), "text", false); ok {
			t.Fatalf("found %q", got)
		}
	})

	t.Run("finds nothing for a link without a local id", func(t *testing.T) {
		dir := t.TempDir()
		touch(t, dir, "Anything [].txt")
		touch(t, dir, "Anything [tr_1].txt")
		in := inputs.Input{Kind: inputs.Link, Platform: "tiktok", URL: "https://vm.tiktok.com/ZMabcdEF"}
		if got, ok := Existing(dir, in, "text", false); ok {
			t.Fatalf("found %q", got)
		}
	})

	t.Run("finds the output of a link whose media id has a slash", func(t *testing.T) {
		dir := t.TempDir()
		want := touch(t, dir, "Post [alice.bsky.social-3l6oveex3ii2l].txt")
		in := inputs.Input{Kind: inputs.Link, VideoID: "alice.bsky.social/3l6oveex3ii2l"}
		got, ok := Existing(dir, in, "text", false)
		if !ok {
			t.Fatalf("got %q, %v", got, ok)
		}

		if got != want {
			t.Fatalf("got %q, %v", got, ok)
		}
	})

	t.Run("ignores another video id", func(t *testing.T) {
		dir := t.TempDir()
		touch(t, dir, "Anything [aaaaaaaaaaa].txt")
		if got, ok := Existing(dir, buildLinkInput(), "text", false); ok {
			t.Fatalf("found %q", got)
		}
	})

	t.Run("uses the full name when asked", func(t *testing.T) {
		dir := t.TempDir()
		touch(t, dir, "lecture.txt")
		if got, ok := Existing(dir, buildFileInput("/m/lecture.mp3"), "text", true); ok {
			t.Fatalf("found %q", got)
		}

		want := touch(t, dir, "lecture.mp3.txt")
		got, ok := Existing(dir, buildFileInput("/m/lecture.mp3"), "text", true)
		if !ok {
			t.Fatalf("got %q, %v", got, ok)
		}

		if got != want {
			t.Fatalf("got %q, %v", got, ok)
		}
	})

	t.Run("works in a folder with brackets in its name", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "[2026] talks")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}

		want := touch(t, dir, "Anything [dQw4w9WgXcQ].txt")
		got, ok := Existing(dir, buildLinkInput(), "text", false)
		if !ok {
			t.Fatalf("got %q, %v", got, ok)
		}

		if got != want {
			t.Fatalf("got %q, %v", got, ok)
		}
	})

	t.Run("reports nothing for a missing folder", func(t *testing.T) {
		if got, ok := Existing(filepath.Join(t.TempDir(), "none"), buildLinkInput(), "text", false); ok {
			t.Fatalf("found %q", got)
		}
	})
}

func TestExistingTranslated(t *testing.T) {
	t.Run("matches the only-mode name", func(t *testing.T) {
		dir := t.TempDir()
		touch(t, dir, "lecture.txt")
		want := touch(t, dir, "lecture.de.txt")
		got, ok := ExistingTranslated(dir, buildFileInput("/m/lecture.mp3"), "text", false, Translation{Lang: "de", Only: true})
		if !ok || got != want {
			t.Fatalf("got %q, %v", got, ok)
		}
	})

	t.Run("matches any original language in both mode when unknown", func(t *testing.T) {
		dir := t.TempDir()
		want := touch(t, dir, "Anything [dQw4w9WgXcQ].en-de.txt")
		got, ok := ExistingTranslated(dir, buildLinkInput(), "text", false, Translation{Lang: "de"})
		if !ok || got != want {
			t.Fatalf("got %q, %v", got, ok)
		}
	})

	t.Run("does not match a plain or other-language file", func(t *testing.T) {
		dir := t.TempDir()
		touch(t, dir, "Anything [dQw4w9WgXcQ].txt")
		touch(t, dir, "Anything [dQw4w9WgXcQ].en-fr.txt")
		touch(t, dir, "Anything [dQw4w9WgXcQ].de.txt")
		if got, ok := ExistingTranslated(dir, buildLinkInput(), "text", false, Translation{Lang: "de"}); ok {
			t.Fatalf("found %q", got)
		}
	})

	t.Run("a known original is exact", func(t *testing.T) {
		dir := t.TempDir()
		touch(t, dir, "lecture.en-de.txt")
		in := buildFileInput("/m/lecture.mp3")
		if _, ok := ExistingTranslated(dir, in, "text", false, Translation{Lang: "de", Orig: "fr"}); ok {
			t.Fatal("matched the wrong original")
		}

		if _, ok := ExistingTranslated(dir, in, "text", false, Translation{Lang: "de", Orig: "en"}); !ok {
			t.Fatal("missed the exact name")
		}
	})
}
