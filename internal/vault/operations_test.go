package vault

import (
	"math"
	"slices"
	"testing"
	"time"
)

func TestAdd(t *testing.T) {
	doc := NewDocument()
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.FixedZone("test", 3600))

	if err := doc.Add("demo/token", "example-secret", now); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	if doc.Revision != 2 || len(doc.Entries) != 1 {
		t.Fatalf("expected revision 2 and one entry, got revision %d and %d entries",
			doc.Revision, len(doc.Entries))
	}

	entry := doc.Entries[0]
	if entry.Key != "demo/token" || entry.Value != "example-secret" {
		t.Error("the stored key or value differs from the input")
	}
	if entry.CreatedAt != now.UTC() || entry.UpdatedAt != now.UTC() {
		t.Error("both timestamps should match the supplied time in UTC")
	}
}

func TestAddRejectsDuplicateKey(t *testing.T) {
	doc := NewDocument()
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

	if err := doc.Add("demo/token", "original-value", now); err != nil {
		t.Fatalf("first Add failed: %v", err)
	}

	err := doc.Add("demo/token", "different-value", now.Add(time.Hour))
	if err != ErrDuplicateKey {
		t.Fatalf("expected ErrDuplicateKey, got %v", err)
	}

	if doc.Revision != 2 || len(doc.Entries) != 1 {
		t.Fatalf("expected revision 2 and one entry, got revision %d and %d entries",
			doc.Revision, len(doc.Entries))
	}

	if doc.Entries[0].Value != "original-value" {
		t.Error("expected the original value")
	}
}

func TestFind(t *testing.T) {
	doc := NewDocument()
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

	if err := doc.Add("demo/token", "example-secret", now); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	entry, err := doc.Find("demo/token")
	if err != nil {
		t.Fatalf("Find failed: %v", err)
	}
	if entry.Key != "demo/token" || entry.Value != "example-secret" {
		t.Error("Find returned the wrong entry")
	}

	if _, err := doc.Find("Demo/token"); err != ErrEntryNotFound {
		t.Fatalf("expected ErrEntryNotFound, got %v", err)
	}
}

func TestListKeys(t *testing.T) {
	doc := NewDocument()
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

	for _, key := range []string{"work/email", "demo/token"} {
		if err := doc.Add(key, "example-secret", now); err != nil {
			t.Fatalf("Add failed: %v", err)
		}
	}

	got := doc.ListKeys()
	want := []string{"demo/token", "work/email"}

	if !slices.Equal(got, want) {
		t.Errorf("ListKeys() = %v, want %v", got, want)
	}
}

func TestReplaceValue(t *testing.T) {
	doc := NewDocument()
	created := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	edited := created.Add(time.Hour)

	if err := doc.Add("demo/token", "old-value", created); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	if err := doc.ReplaceValue("demo/token", "new-value", edited); err != nil {
		t.Fatalf("ReplaceValue failed: %v", err)
	}

	entry, err := doc.Find("demo/token")
	if err != nil {
		t.Fatalf("Find failed: %v", err)
	}
	if entry.Value != "new-value" || entry.CreatedAt != created || entry.UpdatedAt != edited {
		t.Error("expected the new value, original creation time, and new update time")
	}
	if doc.Revision != 3 {
		t.Errorf("revision = %d, want 3", doc.Revision)
	}
}

func TestDelete(t *testing.T) {
	doc := NewDocument()
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

	for _, key := range []string{"demo/token", "work/email"} {
		if err := doc.Add(key, "example-secret", now); err != nil {
			t.Fatalf("Add failed: %v", err)
		}
	}

	if err := doc.Delete("demo/token"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	if got := doc.ListKeys(); !slices.Equal(got, []string{"work/email"}) {
		t.Errorf("remaining keys = %v, want [work/email]", got)
	}

	if err := doc.Delete("demo/token"); err != ErrEntryNotFound {
		t.Fatalf("expected ErrEntryNotFound, got %v", err)
	}
	if doc.Revision != 4 {
		t.Errorf("revision = %d, want 4", doc.Revision)
	}
}

func TestWriteRejectsRevisionOverflow(t *testing.T) {
	doc := NewDocument()
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

	if err := doc.Add("demo/token", "original-value", now); err != nil {
		t.Fatalf("setup Add failed: %v", err)
	}
	original := doc.Entries[0]
	doc.Revision = math.MaxUint64

	if err := doc.Add("work/email", "example-secret", now); err != ErrRevisionOverflow {
		t.Fatalf("Add error = %v, want ErrRevisionOverflow", err)
	}
	if err := doc.ReplaceValue("demo/token", "new-value", now.Add(time.Hour)); err != ErrRevisionOverflow {
		t.Fatalf("ReplaceValue error = %v, want ErrRevisionOverflow", err)
	}
	if err := doc.Delete("demo/token"); err != ErrRevisionOverflow {
		t.Fatalf("Delete error = %v, want ErrRevisionOverflow", err)
	}

	if doc.Revision != math.MaxUint64 {
		t.Error("expected revision to stay at the maximum")
	}
	if len(doc.Entries) != 1 || doc.Entries[0] != original {
		t.Error("expected to keep the original entry with its value and timestamps")
	}
}
