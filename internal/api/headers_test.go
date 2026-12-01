package api

import (
	"testing"

	"openplex.dev/openplex/internal/db"
	"openplex.dev/openplex/internal/ssl"
)

func TestSiteHeadersAPI(t *testing.T) {
	h := newHarness(t)
	admin := h.login("admin").AccessToken
	cust := h.mkUser("cust", db.RoleCustomer, nil)
	custTok := h.login("cust").AccessToken
	var d db.Domain
	if c := h.do("POST", "/domains", admin, map[string]any{"name": "shop.test", "owner_id": cust.ID}, &d); c != 201 {
		t.Fatalf("create: %d", c)
	}
	base := "/domains/" + itoa(d.ID) + "/headers"

	var v headersView
	if c := h.do("GET", base, admin, nil, &v); c != 200 || len(v.Headers) != 0 || len(v.Recommended) == 0 {
		t.Fatalf("get: %d %+v", c, v)
	}
	in := []ssl.Header{
		{Name: " Content-Security-Policy ", Value: " default-src 'self'; frame-ancestors 'none' "},
		{Name: "X-Frame-Options", Value: "DENY"},
	}
	if c := h.do("PUT", base, admin, map[string]any{"headers": in}, &v); c != 200 {
		t.Fatalf("put: %d", c)
	}
	if len(v.Headers) != 2 || v.Headers[0].Name != "Content-Security-Policy" || v.Headers[0].Value != "default-src 'self'; frame-ancestors 'none'" {
		t.Fatalf("saved: %+v", v.Headers)
	}

	// The owner of the website can neither read nor change them.
	if c := h.do("GET", base, custTok, nil, nil); c != 403 {
		t.Fatalf("customer get: %d", c)
	}
	if c := h.do("PUT", base, custTok, map[string]any{"headers": []ssl.Header{}}, nil); c != 403 {
		t.Fatalf("customer put: %d", c)
	}

	for i, bad := range [][]ssl.Header{
		{{Name: "X-A", Value: "a\"\n}\nevil.test {"}},
		{{Name: "X Bad", Value: "1"}},
		{{Name: "-Server", Value: "1"}},
		{{Name: "X-A", Value: "1"}, {Name: "x-a", Value: "2"}},
	} {
		if c := h.do("PUT", base, admin, map[string]any{"headers": bad}, nil); c != 400 {
			t.Errorf("bad case %d: %d", i, c)
		}
	}
	// A refused list leaves the saved one alone; an empty list clears it.
	if c := h.do("GET", base, admin, nil, &v); c != 200 || len(v.Headers) != 2 {
		t.Fatalf("after refused: %d %+v", c, v.Headers)
	}
	if c := h.do("PUT", base, admin, map[string]any{"headers": []ssl.Header{}}, &v); c != 200 || len(v.Headers) != 0 {
		t.Fatalf("clear: %d %+v", c, v.Headers)
	}
}
