// Package store is the local launcher database (spec §18: launcher.db).
//
// It persists installation metadata, user settings, download cache state,
// and session metadata. Passwords are never stored (§18). bbolt is used
// because it is embedded, transactional, and requires no external service.
package store

import (
	"encoding/json"
	"fmt"
	"time"

	bolt "go.etcd.io/bbolt"
)

// Bucket names.
var (
	bucketSettings = []byte("settings")
	bucketInstall  = []byte("install")
	bucketSession  = []byte("session")
	bucketCache    = []byte("cache")
)

// Store is a thin typed wrapper over a bbolt database.
type Store struct {
	db *bolt.DB
}

// Open opens (creating if needed) the launcher database at path.
func Open(path string) (*Store, error) {
	db, err := bolt.Open(path, 0o600, &bolt.Options{Timeout: 5 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}
	err = db.Update(func(tx *bolt.Tx) error {
		for _, b := range [][]byte{bucketSettings, bucketInstall, bucketSession, bucketCache} {
			if _, e := tx.CreateBucketIfNotExists(b); e != nil {
				return e
			}
		}
		return nil
	})
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init store: %w", err)
	}
	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// PutJSON serializes v as JSON under key in the named bucket.
func (s *Store) PutJSON(bucket []byte, key string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	return s.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(bucket).Put([]byte(key), data)
	})
}

// GetJSON loads JSON at key from the named bucket into out. Returns
// (false, nil) when the key is absent.
func (s *Store) GetJSON(bucket []byte, key string, out any) (bool, error) {
	var data []byte
	err := s.db.View(func(tx *bolt.Tx) error {
		data = tx.Bucket(bucket).Get([]byte(key))
		return nil
	})
	if err != nil {
		return false, err
	}
	if data == nil {
		return false, nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return false, fmt.Errorf("unmarshal: %w", err)
	}
	return true, nil
}

// Delete removes a key from a bucket.
func (s *Store) Delete(bucket []byte, key string) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(bucket).Delete([]byte(key))
	})
}

// Bucket accessors for callers that want raw access.
func (s *Store) Settings() []byte { return bucketSettings }
func (s *Store) Install() []byte  { return bucketInstall }
func (s *Store) Session() []byte  { return bucketSession }
func (s *Store) Cache() []byte    { return bucketCache }
