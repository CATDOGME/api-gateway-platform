package proxy

import (
	"errors"
	"hash/fnv"
	"net/url"
	"sync/atomic"
)

// LoadBalanceMode：负载均衡模式
type LoadBalanceMode string

const (
	LBRoundRobin LoadBalanceMode = "rr"
	LBHash       LoadBalanceMode = "hash"
	LBWeightRR   LoadBalanceMode = "weight" // C 档：预留（v0 做占位）
)

// Picker：从 upstreams 中选择一个 upstream URL
type Picker interface {
	Pick(key string) (*url.URL, error)
}

// RoundRobinPicker：轮询
type RoundRobinPicker struct {
	upstreams []*url.URL
	idx       uint64
}

func NewRoundRobinPicker(upstreams []*url.URL) *RoundRobinPicker {
	return &RoundRobinPicker{upstreams: upstreams}
}

func (p *RoundRobinPicker) Pick(key string) (*url.URL, error) {
	_ = key
	if p == nil || len(p.upstreams) == 0 {
		return nil, errors.New("no upstreams")
	}
	i := atomic.AddUint64(&p.idx, 1)
	return p.upstreams[int(i)%len(p.upstreams)], nil
}

// HashPicker：一致性弱化版（对 key 做 hash -> index）
// v0：足够用于灰度/粘性；一致性哈希环后续可新增文件实现。
type HashPicker struct {
	upstreams []*url.URL
}

func NewHashPicker(upstreams []*url.URL) *HashPicker {
	return &HashPicker{upstreams: upstreams}
}

func (p *HashPicker) Pick(key string) (*url.URL, error) {
	if p == nil || len(p.upstreams) == 0 {
		return nil, errors.New("no upstreams")
	}
	if key == "" {
		// key 空时降级轮询
		return p.upstreams[0], nil
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	i := int(h.Sum32() % uint32(len(p.upstreams)))
	return p.upstreams[i], nil
}

// BuildPicker：按 mode 构造 picker
func BuildPicker(mode LoadBalanceMode, upstreams []*url.URL) Picker {
	switch mode {
	case LBHash:
		return NewHashPicker(upstreams)
	default:
		return NewRoundRobinPicker(upstreams)
	}
}
