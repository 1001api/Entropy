package store

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/cockroachdb/pebble/v2"
	"github.com/cockroachdb/pebble/v2/objstorage/objstorageprovider"
	"github.com/cockroachdb/pebble/v2/sstable"
	"github.com/cockroachdb/pebble/v2/vfs"
)

// Stage sorted visitor runs outside the live keyspace. Ingest publishes all
// files (including session and intent changes) in a single manifest edit.
type population struct {
	dir    string
	files  []string
	writer *sstable.Writer
	size   int
}

func (p *population) close() {
	if p.writer != nil {
		p.writer.Close()
	}
	os.RemoveAll(p.dir)
}
func (p *population) finish() error {
	if p.writer == nil {
		return nil
	}
	w := p.writer
	p.writer = nil
	p.size = 0
	return w.Close()
}
func (p *population) begin() error {
	if err := os.MkdirAll(p.dir, 0700); err != nil {
		return err
	}
	path := filepath.Join(p.dir, fmt.Sprintf("%d.sst", len(p.files)))
	f, err := vfs.Default.Create(path, vfs.WriteCategoryUnspecified)
	if err != nil {
		return err
	}
	p.files = append(p.files, path)
	p.writer = sstable.NewWriter(objstorageprovider.NewFileWritable(f), sstable.WriterOptions{})
	return nil
}
func (p *population) user(u *LocalUser) error {
	data, err := json.Marshal(u)
	if err != nil {
		return err
	}
	if p.writer == nil {
		if err := p.begin(); err != nil {
			return err
		}
	}
	if err := p.writer.Set(userKey("u", u.User.ID), data); err != nil {
		return err
	}
	p.size += len(data)
	if p.size >= 16<<20 {
		return p.finish()
	}
	return nil
}

func (p *population) commit(ctx context.Context, db *pebble.DB, b *pebble.Batch, reset bool) error {
	if err := p.finish(); err != nil {
		return err
	}
	// The remaining keys all sort before u/. Their order depends on session start times.
	type entry struct {
		key, value []byte
		kind       pebble.InternalKeyKind
	}
	entries := make([]entry, 0, b.Count())
	reader := b.Reader()
	for {
		kind, key, value, ok, err := reader.Next()
		if err != nil {
			return err
		}
		if !ok {
			break
		}
		entries = append(entries, entry{key, value, kind})
	}
	slices.SortFunc(entries, func(a, b entry) int { return bytes.Compare(a.key, b.key) })
	if len(entries) > 0 {
		if err := p.begin(); err != nil {
			return err
		}
		for _, e := range entries {
			var err error
			switch e.kind {
			case pebble.InternalKeyKindSet:
				err = p.writer.Set(e.key, e.value)
			case pebble.InternalKeyKindDelete:
				err = p.writer.Delete(e.key)
			default:
				return fmt.Errorf("unexpected population key kind %v", e.kind)
			}
			if err != nil {
				return err
			}
		}
		if err := p.finish(); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil || len(p.files) == 0 {
		return err
	}
	if reset {
		if db.FormatMajorVersion() < pebble.FormatMinForSharedObjects {
			if err := db.RatchetFormatMajorVersion(pebble.FormatMinForSharedObjects); err != nil {
				return err
			}
		}
		_, err := db.IngestAndExcise(ctx, p.files, nil, nil, pebble.KeyRange{Start: []byte{}, End: []byte{0xff}})
		return err
	}
	return db.Ingest(ctx, p.files)
}

// Advance over sparse intents, including disabled IDs skipped during preparation.
func nextIntent(it *pebble.Iterator, id int64) (*Intent, error) {
	if !it.Valid() {
		return nil, it.Error()
	}
	key := userKey("i", id)
	for it.Valid() && bytes.Compare(it.Key(), key) < 0 {
		it.Next()
	}
	if !it.Valid() || !bytes.Equal(it.Key(), key) {
		return nil, it.Error()
	}
	data, err := it.ValueAndErr()
	if err != nil {
		return nil, err
	}
	var intent Intent
	if err := json.Unmarshal(data, &intent); err != nil {
		return nil, err
	}
	it.Next()
	return &intent, it.Error()
}

func (l *Local) readVisitors(ctx context.Context, first int64, users []LocalUser) error {
	it, err := l.DB.NewIter(&pebble.IterOptions{LowerBound: userKey("u", first), UpperBound: userKey("u", first+int64(len(users)))})
	if err != nil {
		return err
	}
	defer it.Close()
	it.First()
	for i := range users {
		if err := ctx.Err(); err != nil {
			return err
		}
		id := first + int64(i)
		if !it.Valid() {
			if err := it.Error(); err != nil {
				return err
			}
			return pebble.ErrNotFound
		}
		if !bytes.Equal(it.Key(), userKey("u", id)) {
			return pebble.ErrNotFound
		}
		data, err := it.ValueAndErr()
		if err != nil {
			return err
		}
		u := &users[i]
		if err := json.Unmarshal(data, u); err != nil {
			return err
		}
		if u.User.ID != id || u.Generation < 1 {
			return fmt.Errorf("invalid Pebble visitor")
		}
		it.Next()
	}
	return it.Error()
}
