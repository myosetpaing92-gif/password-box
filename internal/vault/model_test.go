package vault

import "testing"

func TestNewDocument(t *testing.T) {
	doc := NewDocument()

	if doc.SchemaVersion != 1 || doc.Revision != 1 || len(doc.Entries) != 0 {
		t.Fatalf("expected schema 1, revision 1, and zero entries, got %+v", doc)
	}
}
