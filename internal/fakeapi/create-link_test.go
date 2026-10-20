package fakeapi

import (
	"fmt"
	"testing"
)

func TestQualifiedPlatforms(t *testing.T) {
	s := New(t)
	for platform, url := range map[string]string{
		"twitch":      "https://clips.twitch.tv/SomeClip?t=30",
		"dailymotion": "https://www.dailymotion.com/video/x123?t=30",
		"pinterest":   "https://www.pinterest.com/pin/123/",
		"linkedin":    "https://www.linkedin.com/feed/update/urn:li:activity:123/",
		"snapchat":    "https://www.snapchat.com/spotlight/Ab_C",
	} {
		t.Run(platform, func(t *testing.T) {
			r := postLink(t, s, fmt.Sprintf(`{"platform":%q,"url":%q,"source":"stt"}`, platform, url))
			if r.status != 202 || getSource(r)["platform"] != platform || getSource(r)["url"] != url {
				t.Fatalf("got %d %v", r.status, r.body)
			}
			if getSource(r)["media_id"] != nil {
				t.Fatalf("fake must not infer new-platform media IDs from URL segments: %v", getSource(r))
			}
			done := call(t, "GET", s.URL+"/v1/transcriptions/"+r.body["id"].(string), s.Key, nil, nil)
			if done.body["transcript_source"] != "speech_to_text" {
				t.Fatalf("got provenance %v", done.body)
			}
			r = postLink(t, s, fmt.Sprintf(`{"platform":%q,"url":%q,"source":"captions"}`, platform, url))
			if platform == "dailymotion" || platform == "linkedin" {
				if r.status != 202 {
					t.Fatalf("got %d %v", r.status, r.body)
				}
			} else if r.status != 422 || getError(r)["code"] != "invalid_request" {
				t.Fatalf("got %d %v", r.status, r.body)
			}
		})
	}
}

func postLink(t *testing.T, s *Server, body string) reply {
	t.Helper()

	return call(t, "POST", s.URL+"/v1/transcriptions", s.Key, nil, []byte(body))
}

func getSource(r reply) map[string]any {
	source, _ := r.body["source"].(map[string]any)
	return source
}

func TestCreateLinkPlatforms(t *testing.T) {
	s := New(t)

	t.Run("accepts a YouTube link without a platform", func(t *testing.T) {
		r := postLink(t, s, `{"url":"https://youtu.be/dQw4w9WgXcQ"}`)
		if r.status != 202 {
			t.Fatalf("got %d %v", r.status, r.body)
		}

		if getSource(r)["platform"] != "youtube" {
			t.Fatalf("got %v", r.body)
		}
	})

	t.Run("detects an X link and returns its media id", func(t *testing.T) {
		r := postLink(t, s, `{"url":"https://x.com/jack/status/20"}`)
		if r.status != 202 {
			t.Fatalf("got %d %v", r.status, r.body)
		}

		source := getSource(r)
		if source["platform"] != "x" {
			t.Fatalf("got %v", r.body)
		}

		if source["media_id"] != "20" {
			t.Fatalf("got %v", r.body)
		}

		if source["url"] != "https://x.com/jack/status/20" {
			t.Fatalf("got %v", r.body)
		}
	})

	t.Run("a short link has a null media id", func(t *testing.T) {
		r := postLink(t, s, `{"url":"https://vm.tiktok.com/ZMabcdEF"}`)
		if r.status != 202 {
			t.Fatalf("got %d %v", r.status, r.body)
		}

		source := getSource(r)
		if source["platform"] != "tiktok" {
			t.Fatalf("got %v", r.body)
		}

		if source["media_id"] != nil {
			t.Fatalf("got %v", r.body)
		}
	})

	t.Run("a platform that is not the detected one answers invalid_url", func(t *testing.T) {
		r := postLink(t, s, `{"platform":"youtube","url":"https://vm.tiktok.com/ZMabcdEF"}`)
		e := getError(r)
		if r.status != 422 {
			t.Fatalf("got %d %v", r.status, r.body)
		}

		if e["code"] != "invalid_url" {
			t.Fatalf("got %v", r.body)
		}

		if e["message"] != "This link is from TikTok, not YouTube." {
			t.Fatalf("got %v", r.body)
		}
	})

	t.Run("an unknown platform answers unsupported_platform", func(t *testing.T) {
		r := postLink(t, s, `{"platform":"vimeo","url":"https://x.com/jack/status/20"}`)
		if r.status != 422 {
			t.Fatalf("got %d %v", r.status, r.body)
		}

		if getError(r)["code"] != "unsupported_platform" {
			t.Fatalf("got %v", r.body)
		}
	})

	t.Run("a link from another site answers invalid_url", func(t *testing.T) {
		r := postLink(t, s, `{"url":"https://vimeo.com/76979871"}`)
		e := getError(r)
		if r.status != 422 {
			t.Fatalf("got %d %v", r.status, r.body)
		}

		want := "Not a supported link. Use a supported public video link."
		if e["code"] != "invalid_url" {
			t.Fatalf("got %v", r.body)
		}

		if e["message"] != want {
			t.Fatalf("got %v", r.body)
		}
	})

	t.Run("captions are refused on unqualified Instagram", func(t *testing.T) {
		r := postLink(t, s, `{"url":"https://www.instagram.com/reel/C0abcDEF123","source":"captions"}`)
		if r.status != 422 {
			t.Fatalf("got %d %v", r.status, r.body)
		}

		if getError(r)["code"] != "invalid_request" {
			t.Fatalf("got %v", r.body)
		}
	})
}

func TestCaptionProvenanceMatrix(t *testing.T) {
	for platform, url := range map[string]string{
		"x":           "https://x.com/jack/status/20",
		"tiktok":      "https://www.tiktok.com/@example/video/6718335390845095173",
		"bluesky":     "https://bsky.app/profile/alice.bsky.social/post/3lbpqwzq2bk2j",
		"dailymotion": "https://www.dailymotion.com/video/x123",
		"linkedin":    "https://www.linkedin.com/feed/update/urn:li:activity:123/",
	} {
		for _, source := range []string{"auto", "captions", "stt"} {
			t.Run(platform+"/"+source, func(t *testing.T) {
				s := New(t)
				r := postLink(t, s, fmt.Sprintf(`{"url":%q,"source":%q}`, url, source))
				if r.status != 202 {
					t.Fatalf("got %d %v", r.status, r.body)
				}
				done := call(t, "GET", s.URL+"/v1/transcriptions/"+r.body["id"].(string), s.Key, nil, nil)
				want := platform + "_captions"
				if source == "stt" {
					want = "speech_to_text"
				}
				kind, present := done.body["caption_kind"]
				if done.body["transcript_source"] != want || !present || kind != nil {
					t.Fatalf("got provenance %v", done.body)
				}
			})
		}
	}
}
