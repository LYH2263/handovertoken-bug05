package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type TokenRecord struct {
	ID             string    `json:"id"`
	Subject        string    `json:"subject"`
	Issuer         string    `json:"issuer"`
	Holder         string    `json:"holder"`
	Payload        []byte    `json:"payload"`
	State          string    `json:"state"`
	Secret         string    `json:"secret,omitempty"`
	IssuedAt       time.Time `json:"issued_at"`
	LeaseExpiresAt time.Time `json:"lease_expires_at"`
	ConsumedAt     time.Time `json:"consumed_at,omitempty"`
	RevokedAt      time.Time `json:"revoked_at,omitempty"`
	Consumer       string    `json:"consumer,omitempty"`
	RenewCount     int       `json:"renew_count"`
	TTLNanos       int64     `json:"ttl_nanos"`
	RevokeReason   string    `json:"revoke_reason,omitempty"`
}

func (r TokenRecord) TTL() time.Duration { return time.Duration(r.TTLNanos) }

type Snapshot struct {
	Namespace string        `json:"namespace"`
	Tokens    []TokenRecord `json:"tokens"`
}

type Store interface {
	PutToken(TokenRecord) error
	Close() error
}

type dirStore struct{ root string }

func OpenDir(root string) (Store, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &dirStore{root: root}, nil
}

func (d *dirStore) PutToken(t TokenRecord) error {
	if t.ID == "" {
		return nil
	}
	b, err := json.Marshal(t)
	if err != nil {
		return err
	}
	name := filepath.Join(d.root, "token-"+t.ID+".json")
	tmp := name + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, name)
}

func (d *dirStore) Close() error { return nil }

func SaveSnapshot(path string, snap Snapshot) error {
	if d := filepath.Dir(path); d != "." {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	b, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func LoadSnapshot(path string) (Snapshot, error) {
	var snap Snapshot
	b, err := os.ReadFile(path)
	if err != nil {
		return snap, err
	}
	if err := json.Unmarshal(b, &snap); err != nil {
		return snap, err
	}
	return snap, nil
}
