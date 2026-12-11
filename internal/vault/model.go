package vault

import "time"

type Document struct {
	SchemaVersion int
	Revision      uint64
	Entries       []Entry
}

type Entry struct {
	Key       string
	Value     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewDocument() Document {
	return Document{
		SchemaVersion: 1,
		Revision:      1,
		Entries:       []Entry{},
	}
}
