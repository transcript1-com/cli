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
