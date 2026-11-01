package cli

import (
	"strings"
	"testing"
)

func TestGet(t *testing.T) {
	t.Run("writes the format asked for to a file", func(t *testing.T) {
		h := newHarness(t)
		h.run("--no-wait", rickLink)
		got := h.run("get", "tr_1", "-f", "srt", "-o", "talk.srt")
		if got.code != 0 {
			t.Fatalf("code %d stdout %q stderr %q", got.code, got.stdout, got.stderr)
		}

		if got.stdout != "" {
			t.Fatalf("code %d stdout %q stderr %q", got.code, got.stdout, got.stderr)
		}

		expectContains(t, h.read("talk.srt"), "-->")
	})

	t.Run("prints one json line", func(t *testing.T) {
		h := newHarness(t)
		h.run("--no-wait", rickLink)
		got := h.run("get", "--json", "tr_1")
		if got.code != 0 {
			t.Fatalf("code %d stdout %q stderr %q", got.code, got.stdout, got.stderr)
		}

		if got.stderr != "" {
			t.Fatalf("code %d stdout %q stderr %q", got.code, got.stdout, got.stderr)
		}

		if strings.Count(got.stdout, "\n") != 1 {
			t.Fatalf("code %d stdout %q stderr %q", got.code, got.stdout, got.stderr)
		}

		expectContains(t, got.stdout, `"id":"tr_1"`, `"transcript"`)
	})

	t.Run("fails with the API error for an unknown id", func(t *testing.T) {
		h := newHarness(t)
		got := h.run("get", "tr_99")
		if got.code != 1 {
			t.Fatalf("code %d stderr %q", got.code, got.stderr)
		}

		expectContains(t, got.stderr, "transcript1: tr_99: not_found")
	})
}

func TestNoWaitWritesNothing(t *testing.T) {
	h := newHarness(t)
	got := h.run("--no-wait", "--jobs", "1", rickLink, otherURL)
	if got.code != 0 {
		t.Fatalf("code %d stdout %q stderr %q", got.code, got.stdout, got.stderr)
	}

	if got.stdout != "tr_1 queued\ntr_2 queued\n" {
		t.Fatalf("code %d stdout %q stderr %q", got.code, got.stdout, got.stderr)
	}

	if h.exists("transcripts") {
		t.Fatal("created the default folder")
	}
}

func TestTranslate(t *testing.T) {
	t.Run("rejects bad flags with exit 2", func(t *testing.T) {
		h := newHarness(t)
		for _, args := range [][]string{
			{"--translate", "deu", rickLink},
			{"--translate", "DE", rickLink},
			{"--translation", "only", rickLink},
			{"--translate", "de", "--translation", "x", rickLink},
		} {
			if got := h.run(args...); got.code != 2 {
				t.Fatalf("%v: code %d stderr %q", args, got.code, got.stderr)
			}
		}
	})

	t.Run("sends translate_to and names both-mode files", func(t *testing.T) {
		h := newHarness(t)
		got := h.run("--translate", "de", "-f", "srt", "-o", "out", rickLink, otherURL)
		if got.code != 0 {
			t.Fatalf("code %d stderr %q", got.code, got.stderr)
		}

		expectContains(t, h.read("out/Video "+rickID+" ["+rickID+"].en-de.srt"), "Welcome to the show.\n[de] Welcome to the show.")
		posts := 0
		for _, r := range h.srv.Requests() {
			if r.Method == "POST" && r.Path == "/v1/transcriptions" {
				expectContains(t, string(r.Body), `"translate_to":"de"`)
				posts++
			}
		}

		if posts == 0 {
			t.Fatal("no create POST")
		}
	})

	t.Run("only mode names files by language and skips existing", func(t *testing.T) {
		h := newHarness(t)
		got := h.run("--translate", "de", "--translation", "only", "-o", "out", rickLink, otherURL)
		if got.code != 0 {
			t.Fatalf("code %d stderr %q", got.code, got.stderr)
		}

		expectContains(t, h.read("out/Video "+rickID+" ["+rickID+"].de.txt"), "[de] Welcome to the show.")
		before := len(h.srv.Requests())
		h.run("--translate", "de", "--translation", "only", "-o", "out", rickLink, otherURL)
		for _, r := range h.srv.Requests()[before:] {
			if r.Method == "POST" {
				t.Fatalf("created again: %+v", r)
			}
		}
	})

	t.Run("get requests the translation and waits", func(t *testing.T) {
		h := newHarness(t)
		h.srv.TranslatePolls = 3
		h.run("--no-wait", rickLink)
		got := h.run("get", "--translate", "fr", "tr_1")
		if got.code != 0 {
			t.Fatalf("code %d stderr %q", got.code, got.stderr)
		}

		if got.stdout != "Welcome to the show.\n[fr] Welcome to the show.\nThanks for having me.\n[fr] Thanks for having me.\n" {
			t.Fatalf("stdout %q", got.stdout)
		}

		posted := false
		for _, r := range h.srv.Requests() {
			if r.Method == "POST" && r.Path == "/v1/transcriptions/tr_1/translations" {
				posted = true
			}
		}

		if !posted {
			t.Fatal("no POST translations")
		}
	})

	t.Run("a failed translation exits 1 and the others continue", func(t *testing.T) {
		h := newHarness(t)
		h.srv.TranslateFail = "model_error"
		h.srv.TranslateFailVideos = []string{otherID}
		got := h.run("--translate", "de", "-o", "out", rickLink, otherURL)
		if got.code != 1 {
			t.Fatalf("code %d stderr %q", got.code, got.stderr)
		}

		expectContains(t, got.stderr, "translation failed: model_error")
		expectContains(t, h.read("out/Video "+rickID+" ["+rickID+"].en-de.txt"), "[de] Welcome to the show.")
		if h.exists("out/Video " + otherID + " [" + otherID + "].en-de.txt") {
			t.Fatal("wrote the failed input")
		}
	})

	t.Run("retries a missing translation row", func(t *testing.T) {
		h := newHarness(t)
		h.srv.TranslateNotFound = 3
		got := h.run("--translate", "de", rickLink)
		if got.code != 0 || !strings.Contains(got.stdout, "[de] Welcome") {
			t.Fatalf("code %d stdout %q stderr %q", got.code, got.stdout, got.stderr)
		}
	})

	t.Run("reports a translation that never appears", func(t *testing.T) {
		h := newHarness(t)
		h.srv.TranslateNotFound = 1000
		got := h.run("--translate", "de", rickLink)
		if got.code != 1 {
			t.Fatalf("code %d stderr %q", got.code, got.stderr)
		}

		expectContains(t, got.stderr, "no de translation for tr_1")
	})

	t.Run("json carries translation", func(t *testing.T) {
		h := newHarness(t)
		got := h.run("--translate", "de", "--translation", "only", "--json", rickLink)
		if got.code != 0 {
			t.Fatalf("code %d stderr %q", got.code, got.stderr)
		}

		expectContains(t, got.stdout, `[de] Welcome to the show.`)
	})
}
