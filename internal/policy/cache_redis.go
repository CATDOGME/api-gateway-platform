package policy

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

// SnapshotCache：快照缓存（Redis）抽象
// v0：只定义最小 get/set；底层由 internal/cache 适配 go-redis。
type SnapshotCache interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}

// SnapshotCodec：快照序列化（json + 可选 gzip）
type SnapshotCodec struct {
	Compression string // "none" / "gzip"
}

func NewSnapshotCodec(compress string) *SnapshotCodec {
	return &SnapshotCodec{Compression: compress}
}

func (c *SnapshotCodec) Encode(s *Snapshot) ([]byte, error) {
	if s == nil {
		return nil, fmt.Errorf("nil snapshot")
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	switch c.Compression {
	case "gzip":
		var buf bytes.Buffer
		zw := gzip.NewWriter(&buf)
		if _, err := zw.Write(raw); err != nil {
			_ = zw.Close()
			return nil, err
		}
		if err := zw.Close(); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	default:
		return raw, nil
	}
}

func (c *SnapshotCodec) Decode(b []byte) (*Snapshot, error) {
	if len(b) == 0 {
		return nil, fmt.Errorf("empty bytes")
	}
	var raw []byte
	switch c.Compression {
	case "gzip":
		zr, err := gzip.NewReader(bytes.NewReader(b))
		if err != nil {
			return nil, err
		}
		defer zr.Close()
		raw, err = io.ReadAll(zr)
		if err != nil {
			return nil, err
		}
	default:
		raw = b
	}

	var s Snapshot
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, err
	}
	// 反序列化后需要重新编译 matcher
	ApplySnapshotDefaults(&s)
	if err := CompileSnapshot(&s); err != nil {
		return nil, err
	}
	if err := ValidateSnapshot(&s); err != nil {
		return nil, err
	}
	return &s, nil
}

// RedisSnapshotCacheStore：基于 SnapshotCache 的 Store 实现（只实现快照读写）
//
// 版本 key：prefix + version
// latest key：prefix + "latest" （可选）
// v0：LoadLatest 优先读 latest；没有则返回错误由上层回源 mysql
type RedisSnapshotCacheStore struct {
	Cache     SnapshotCache
	KeyPrefix string
	TTL       time.Duration
	Codec     *SnapshotCodec
}

func NewRedisSnapshotCacheStore(cache SnapshotCache, keyPrefix string, ttl time.Duration, codec *SnapshotCodec) *RedisSnapshotCacheStore {
	if codec == nil {
		codec = NewSnapshotCodec("none")
	}
	return &RedisSnapshotCacheStore{
		Cache:     cache,
		KeyPrefix: keyPrefix,
		TTL:       ttl,
		Codec:     codec,
	}
}

func (s *RedisSnapshotCacheStore) LoadLatest(ctx context.Context) (*Snapshot, error) {
	if s == nil || s.Cache == nil {
		return nil, fmt.Errorf("redis snapshot store not configured")
	}
	key := s.KeyPrefix + "latest"
	b, ok, err := s.Cache.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("latest snapshot not found")
	}
	return s.Codec.Decode(b)
}

func (s *RedisSnapshotCacheStore) LoadByVersion(ctx context.Context, v Version) (*Snapshot, error) {
	if s == nil || s.Cache == nil {
		return nil, fmt.Errorf("redis snapshot store not configured")
	}
	key := s.KeyPrefix + v.String()
	b, ok, err := s.Cache.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("snapshot not found for version=%s", v.String())
	}
	return s.Codec.Decode(b)
}

func (s *RedisSnapshotCacheStore) WriteSnapshot(ctx context.Context, snap *Snapshot) error {
	if s == nil || s.Cache == nil {
		return fmt.Errorf("redis snapshot store not configured")
	}
	if snap == nil {
		return fmt.Errorf("nil snapshot")
	}
	b, err := s.Codec.Encode(snap)
	if err != nil {
		return err
	}

	// version key
	vkey := s.KeyPrefix + snap.Version.String()
	if err := s.Cache.Set(ctx, vkey, b, s.TTL); err != nil {
		return err
	}
	// latest key（可选）
	lkey := s.KeyPrefix + "latest"
	return s.Cache.Set(ctx, lkey, b, s.TTL)
}
