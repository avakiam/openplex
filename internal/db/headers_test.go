package db

import (
	"context"
	"testing"
)

func TestSiteHeaders(t *testing.T) {
	ctx := context.Background()
	d := OpenMemory(t)
	u := &User{Username: "ana", PasswordHash: "x", Role: RoleCustomer}
	if err := d.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	a := &Domain{OwnerID: u.ID, Name: "a.example", Kind: KindPrimary, Runtime: "static", DocumentRoot: "public"}
	b := &Domain{OwnerID: u.ID, Name: "b.example", Kind: KindPrimary, Runtime: "static", DocumentRoot: "public"}
	for _, dom := range []*Domain{a, b} {
		if err := d.CreateDomain(ctx, dom); err != nil {
			t.Fatal(err)
		}
	}
	names := func(id *int64) []string {
		t.Helper()
		hs, err := d.ListSiteHeaders(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, h := range hs {
			out = append(out, h.Name+"="+h.Value)
		}
		return out
	}
	if got := names(&a.ID); len(got) != 0 {
		t.Fatalf("new website has headers: %v", got)
	}
	if err := d.SetSiteHeaders(ctx, a.ID, []SiteHeader{{Name: "X-Z", Value: "1"}, {Name: "X-A", Value: "2"}}); err != nil {
		t.Fatal(err)
	}
	if err := d.SetSiteHeaders(ctx, b.ID, []SiteHeader{{Name: "X-B", Value: "3"}}); err != nil {
		t.Fatal(err)
	}
	if got := names(&a.ID); len(got) != 2 || got[0] != "X-Z=1" || got[1] != "X-A=2" {
		t.Fatalf("order not kept: %v", got)
	}
	// Replacing keeps only the new list.
	if err := d.SetSiteHeaders(ctx, a.ID, []SiteHeader{{Name: "X-A", Value: "4"}}); err != nil {
		t.Fatal(err)
	}
	if got := names(nil); len(got) != 2 || got[0] != "X-A=4" || got[1] != "X-B=3" {
		t.Fatalf("all headers: %v", got)
	}
	// Deleting a website deletes its headers.
	if err := d.DeleteDomain(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	if got := names(nil); len(got) != 1 {
		t.Fatalf("headers of a deleted website remain: %v", got)
	}
}
