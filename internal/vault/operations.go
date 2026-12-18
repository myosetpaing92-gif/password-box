package vault

import (
	"errors"
	"math"
	"slices"
	"time"
)

var (
	ErrDuplicateKey     = errors.New("entry key already exists")
	ErrRevisionOverflow = errors.New("vault revision cannot be incremented")
	ErrEntryNotFound    = errors.New("entry not found")
)

func (d *Document) Add(key, value string, now time.Time) error {
	if err := validateKey(key); err != nil {
		return err
	}
	if err := validateValue(value); err != nil {
		return err
	}

	for _, entry := range d.Entries {
		if entry.Key == key {
			return ErrDuplicateKey
		}
	}

	if d.Revision == math.MaxUint64 {
		return ErrRevisionOverflow
	}

	timestamp := now.UTC()
	d.Entries = append(d.Entries, Entry{
		Key:       key,
		Value:     value,
		CreatedAt: timestamp,
		UpdatedAt: timestamp,
	})
	d.Revision++

	return nil
}

func (d *Document) Find(key string) (Entry, error) {
	if err := validateKey(key); err != nil {
		return Entry{}, err
	}

	for _, entry := range d.Entries {
		if entry.Key == key {
			return entry, nil
		}
	}

	return Entry{}, ErrEntryNotFound
}

func (d *Document) ListKeys() []string {
	keys := make([]string, 0, len(d.Entries))
	for _, entry := range d.Entries {
		keys = append(keys, entry.Key)
	}

	slices.Sort(keys)
	return keys
}

func (d *Document) ReplaceValue(key, value string, now time.Time) error {
	if err := validateKey(key); err != nil {
		return err
	}
	if err := validateValue(value); err != nil {
		return err
	}

	for i := range d.Entries {
		if d.Entries[i].Key != key {
			continue
		}
		if d.Revision == math.MaxUint64 {
			return ErrRevisionOverflow
		}

		d.Entries[i].Value = value
		d.Entries[i].UpdatedAt = now.UTC()
		d.Revision++
		return nil
	}

	return ErrEntryNotFound
}

func (d *Document) Delete(key string) error {
	if err := validateKey(key); err != nil {
		return err
	}

	for i := range d.Entries {
		if d.Entries[i].Key != key {
			continue
		}
		if d.Revision == math.MaxUint64 {
			return ErrRevisionOverflow
		}

		d.Entries = slices.Delete(d.Entries, i, i+1)
		d.Revision++
		return nil
	}

	return ErrEntryNotFound
}
