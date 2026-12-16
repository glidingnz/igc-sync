package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUpdateNotice(t *testing.T) {
	cases := []struct {
		name, version, body string
		status              int
		wantNotice          bool
	}{
		{"newer release", "v1.0.1", `{"tag_name":"v1.1.0"}`, 200, true},
		{"up to date", "v1.1.0", `{"tag_name":"v1.1.0"}`, 200, false},
		{"dev build", "dev", `{"tag_name":"v1.1.0"}`, 200, false},
		{"check fails", "v1.0.1", `{"message":"rate limited"}`, 403, false},
		{"no tag", "v1.0.1", `{}`, 200, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			cfg := PollConfig{Version: tc.version, Client: srv.Client()}
			m, _ := newPollModel(cfg).Update(checkUpdateCmd(cfg, srv.URL)())

			if got := strings.Contains(m.View(), "v1.1.0 is available"); got != tc.wantNotice {
				t.Errorf("notice shown = %v, want %v\n%s", got, tc.wantNotice, m.View())
			}
		})
	}
}
