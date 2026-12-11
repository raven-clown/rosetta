package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHello(t *testing.T) {
	srv := httptest.NewServer(handler())
	t.Cleanup(srv.Close)
	tests := []struct {
		name, path, header, value, body, want string
	}{
		{
			name: "agui stream",
			path: "/agui/hello",
			body: `{"threadId":"t1","runId":"r1","messages":[{"id":"u1","role":"user","content":"Ada"}],"tools":[],"context":[],"state":null}`,
			want: `"delta":"Hello, Ada!"`,
		},
		{
			name:   "a2a message",
			path:   "/a2a/hello",
			header: "A2A-Version", value: "1.0",
			body: `{"jsonrpc":"2.0","id":1,"method":"SendMessage","params":{"message":{"messageId":"m1","role":"ROLE_USER","parts":[{"text":"Ada"}]}}}`,
			want: `"text":"Hello, Ada!"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL+tt.path, strings.NewReader(tt.body))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			if tt.header != "" {
				req.Header.Set(tt.header, tt.value)
			}
			resp, err := srv.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), tt.want) {
				t.Errorf("status %d, body %s, want it to contain %s", resp.StatusCode, body, tt.want)
			}
		})
	}
}
