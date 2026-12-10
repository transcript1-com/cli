package api

import (
	"context"
	"io"
	"net/http"
	"testing"
)

func TestGet(t *testing.T) {
	var got *http.Request
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got = r
		writeJSON(w, 200, `{"id":"tr_1","status":"failed","error":{"code":"media_private","message":"Video is private"}}`)
	})

	t.Run("sends wait when positive", func(t *testing.T) {
		tr, err := c.Get(context.Background(), "tr_1", 60)
		if err != nil {
			t.Fatal(err)
		}

		if got.Method != "GET" {
			t.Fatalf("got %s %s", got.Method, got.URL)
		}

		if got.URL.Path != "/v1/transcriptions/tr_1" {
			t.Fatalf("got %s %s", got.Method, got.URL)
		}

		if got.URL.Query().Get("wait") != "60" {
			t.Fatalf("got %s %s", got.Method, got.URL)
		}

		if tr.Error == nil {
			t.Fatalf("got %+v", tr)
		}

		if tr.Error.Code != CodeMediaPrivate {
			t.Fatalf("got %+v", tr)
		}

		if !tr.Terminal() {
			t.Fatalf("got %+v", tr)
		}
	})

	t.Run("omits wait when zero", func(t *testing.T) {
		if _, err := c.Get(context.Background(), "tr_1", 0); err != nil {
			t.Fatal(err)
		}

		if got.URL.RawQuery != "" {
			t.Fatalf("query %q", got.URL.RawQuery)
		}
	})

	t.Run("escapes the id in the path", func(t *testing.T) {
		if _, err := c.Get(context.Background(), "tr_1/../x", 0); err != nil {
			t.Fatal(err)
		}

		if got.URL.EscapedPath() != "/v1/transcriptions/tr_1%2F..%2Fx" {
			t.Fatalf("path %q", got.URL.EscapedPath())
		}
	})
}

func TestGetTranslated(t *testing.T) {
	var got *http.Request
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got = r
		writeJSON(w, 200, `{"id":"tr_1","status":"completed","translation":{"language":"de","status":"processing"},"translations":[{"language":"de","status":"failed","error":"boom"}]}`)
	})

	tr, err := c.GetTranslated(context.Background(), "tr_1", 60, TranslationQuery{Language: "de", Mode: "only"})
	if err != nil {
		t.Fatal(err)
	}

	q := got.URL.Query()
	if q.Get("translation") != "only" || q.Get("translation_language") != "de" || q.Get("wait") != "60" {
		t.Fatalf("got %s", got.URL)
	}

	if tr.Translation == nil || tr.Translation.Status != "processing" {
		t.Fatalf("got %+v", tr)
	}

	if len(tr.Translations) != 1 || tr.Translations[0].Error != "boom" {
		t.Fatalf("got %+v", tr)
	}

	if _, err := c.Get(context.Background(), "tr_1", 0); err != nil {
		t.Fatal(err)
	}

	if got.URL.Query().Has("translation_language") {
		t.Fatalf("plain get sent %s", got.URL)
	}
}

func TestTranslate(t *testing.T) {
	var got *http.Request
	var body []byte
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got = r
		body, _ = io.ReadAll(r.Body)
		writeJSON(w, 202, `{"transcription_id":"tr_1","language":"de","status":"processing"}`)
	})

	tr, err := c.Translate(context.Background(), "tr_1", "de")
	if err != nil {
		t.Fatal(err)
	}

	if got.Method != "POST" || got.URL.Path != "/v1/transcriptions/tr_1/translations" {
		t.Fatalf("got %s %s", got.Method, got.URL)
	}

	if string(body) != `{"language":"de"}` {
		t.Fatalf("body %s", body)
	}

	if tr.Status != "processing" || tr.Language != "de" {
		t.Fatalf("got %+v", tr)
	}
}

func TestGetLiveTranscription(t *testing.T) {
	body := `{"id":"tr_live","object":"transcription","status":"live",` +
		`"source":{"platform":"live","session_id":"lv_abc"},"media":null,` +
		`"transcript_source":"live","language":null,"billed_minutes":null,"error":null}`
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, body)
	})

	t.Run("decodes a running session as not terminal", func(t *testing.T) {
		tr, err := c.Get(context.Background(), "tr_live", 0)
		if err != nil {
			t.Fatal(err)
		}

		if tr.Status != "live" || tr.Source.Platform != "live" {
			t.Fatalf("got %+v", tr)
		}

		if tr.TranscriptSource == nil || *tr.TranscriptSource != "live" {
			t.Fatalf("got %+v", tr)
		}

		if tr.Media != nil || tr.Terminal() {
			t.Fatalf("got %+v", tr)
		}

		if string(tr.Raw) != body {
			t.Fatalf("raw %s", tr.Raw)
		}
	})

	t.Run("decodes a saved session as completed", func(t *testing.T) {
		saved, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, 200, `{"id":"tr_live","status":"completed","source":{"platform":"live","session_id":"lv_abc"},`+
				`"media":{"duration_seconds":125.5},"transcript_source":"live","language":"en","billed_minutes":3}`)
		})
		tr, err := saved.Get(context.Background(), "tr_live", 0)
		if err != nil {
			t.Fatal(err)
		}

		if !tr.Terminal() || tr.Source.Platform != "live" || tr.Source.URL != "" || tr.Source.Filename != "" {
			t.Fatalf("got %+v", tr)
		}

		if tr.BilledMinutes == nil || *tr.BilledMinutes != 3 || tr.Media == nil || *tr.Media.DurationSeconds != 125.5 {
			t.Fatalf("got %+v", tr)
		}

		if seconds, ok := tr.Billed(); !ok || seconds != 180 {
			t.Fatalf("billed %d %v", seconds, ok)
		}
	})

	t.Run("prefers billed seconds and has none while nothing is billed", func(t *testing.T) {
		billed, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, 200, `{"id":"tr_1","status":"completed","source":{"platform":"upload"},"billed_minutes":13,"billed_seconds":755}`)
		})
		tr, err := billed.Get(context.Background(), "tr_1", 0)
		if err != nil {
			t.Fatal(err)
		}

		if seconds, ok := tr.Billed(); !ok || seconds != 755 {
			t.Fatalf("billed %d %v", seconds, ok)
		}

		if _, ok := (&Transcription{}).Billed(); ok {
			t.Fatal("an unbilled transcription reports a charge")
		}
	})
}
