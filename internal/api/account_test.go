package api

import (
	"context"
	"net/http"
	"testing"
)

func TestAccount(t *testing.T) {
	var got *http.Request
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got = r
		writeJSON(w, 200, `{"object":"account","user":{"id":"u1","email":"a@b.c"},"plan":{"id":"p1","name":"Pro"},`+
			`"credits":{"remaining":12042,"cycle":12000,"topup":42,"topup_usable":true,"resets_at":null},"renews_at":null,`+
			`"limits":{"requests_per_minute":60,"max_active_jobs":4}}`)
	})

	acc, err := c.Account(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	t.Run("reads the account endpoint", func(t *testing.T) {
		if got.Method != "GET" {
			t.Fatalf("got %s %s", got.Method, got.URL.Path)
		}

		if got.URL.Path != "/v1/account" {
			t.Fatalf("got %s %s", got.Method, got.URL.Path)
		}
	})

	t.Run("parses user, plan, credits and limits", func(t *testing.T) {
		if acc.User.Email != "a@b.c" {
			t.Fatalf("got %+v", acc)
		}

		if acc.Plan.Name != "Pro" {
			t.Fatalf("got %+v", acc)
		}

		if acc.Credits.Remaining != 12042 || acc.Credits.Cycle != 12000 || acc.Credits.Topup != 42 {
			t.Fatalf("got %+v", acc)
		}

		if acc.Limits.MaxActiveJobs != 4 {
			t.Fatalf("got %+v", acc)
		}
	})

	t.Run("leaves the plan nil when there is none", func(t *testing.T) {
		c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, 200, `{"user":{"email":"a@b.c"},"plan":null,"credits":{"remaining":1000,"cycle":1000,"topup":0},"limits":{"max_active_jobs":1}}`)
		})

		free, err := c.Account(context.Background())
		if err != nil {
			t.Fatalf("got %+v, %v", free, err)
		}

		if free.Plan != nil {
			t.Fatalf("got %+v, %v", free, err)
		}

		if free.Credits.Remaining != 1000 {
			t.Fatalf("got %+v, %v", free, err)
		}
	})
}
