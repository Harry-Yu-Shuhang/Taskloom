//go:build desktop

package main

import (
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestLocalDesktopBoundary(t *testing.T) {
	const host = "127.0.0.1:45000"
	const local = "http://" + host
	const token = "session"
	var last atomic.Int64
	root := t.TempDir()
	dir, err := installSkills(root)
	if err != nil {
		t.Fatal(err)
	}
	h := handler(newStore(root, root, dir), host, token, &last)
	for _, test := range []struct {
		host, method, origin, key, op string
		status                        int
	}{
		{host, "GET", local, token, "start", 403},
		{host, "POST", "https://example.test", token, "start", 403},
		{host, "POST", local, "", "start", 403},
		{"example.test", "POST", local, token, "start", 403},
		{host, "POST", local, token, "unsupported", 404},
		{host, "POST", local, token, "start", 200},
	} {
		r := httptest.NewRequest(test.method, local+"/rpc", strings.NewReader(`{"op":"`+test.op+`"}`))
		r.Host = test.host
		r.Header.Set("Origin", test.origin)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Taskloom", test.key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != test.status || (w.Code == 200 && !strings.Contains(w.Body.String(), "tl-scope")) {
			t.Fatalf("%+v => %d", test, w.Code)
		}
	}
}
