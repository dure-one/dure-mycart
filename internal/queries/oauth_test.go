//go:build !sqlc

package queries

import (
	"testing"

	"github.com/dure-one/dure-mycart/internal/models"
)

func TestOAuthProviders_EmptyDB(t *testing.T) {
	db, ctx := bootstrap(t)
	got, err := db.GetOAuthProviders(ctx)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Errorf("want empty slice, got %+v", got)
	}
}

func TestOAuthProviders_RoundTrip(t *testing.T) {
	db, ctx := bootstrap(t)
	p := models.OAuthProvider{Name: "github", Key: "k", Secret: "s", Enabled: true}
	added, err := db.AddOAuthProvider(ctx, p)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if added.ID == "" {
		t.Fatal("expected ID to be assigned")
	}

	got, err := db.GetOAuthProviders(ctx)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got) != 1 || got[0].Name != "github" {
		t.Errorf("unexpected: %+v", got)
	}
}

func TestOAuthProviders_UpdateDelete(t *testing.T) {
	db, ctx := bootstrap(t)
	p := models.OAuthProvider{Name: "google", Key: "k", Secret: "s", Enabled: true}
	added, err := db.AddOAuthProvider(ctx, p)
	if err != nil {
		t.Fatal(err)
	}

	added.Enabled = false
	if err := db.UpdateOAuthProvider(ctx, *added); err != nil {
		t.Fatal(err)
	}

	list, _ := db.GetOAuthProviders(ctx)
	if list[0].Enabled {
		t.Error("expected Enabled=false after update")
	}

	if err := db.DeleteOAuthProvider(ctx, added.ID); err != nil {
		t.Fatal(err)
	}
	after, _ := db.GetOAuthProviders(ctx)
	if len(after) != 0 {
		t.Errorf("expected empty after delete, got %d", len(after))
	}
}

func TestOAuthProviders_DeleteIdempotent(t *testing.T) {
	db, ctx := bootstrap(t)
	if err := db.DeleteOAuthProvider(ctx, "nonexistent-id"); err != nil {
		t.Errorf("delete nonexistent should be idempotent, got %v", err)
	}
}
