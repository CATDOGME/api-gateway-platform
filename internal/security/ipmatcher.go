package security

import (
	"fmt"
	"net"
	"strings"
)

// IPMatcher 用于 CIDR allowlist / denylist 场景（metrics/pprof 等）。
// 设计点：
// 1) 预解析 CIDR，匹配时 O(n)
// 2) 同时支持单 IP（/32 或 /128）与 CIDR
type IPMatcher struct {
	allowAll bool
	nets     []*net.IPNet
}

// NewIPMatcherFromCIDRs 传入 ["127.0.0.1/32","10.0.0.0/8"] 之类。
// cidrs 为空 => 默认不允许（更安全）。
func NewIPMatcherFromCIDRs(cidrs []string) (*IPMatcher, error) {
	m := &IPMatcher{}
	for _, s := range cidrs {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if s == "*" || strings.EqualFold(s, "all") {
			m.allowAll = true
			continue
		}
		// 允许写单 IP：例如 "127.0.0.1"
		if !strings.Contains(s, "/") {
			if ip := net.ParseIP(s); ip != nil {
				bits := 32
				if ip.To4() == nil {
					bits = 128
				}
				s = fmt.Sprintf("%s/%d", s, bits)
			}
		}

		_, ipnet, err := net.ParseCIDR(s)
		if err != nil {
			return nil, fmt.Errorf("parse cidr %q: %w", s, err)
		}
		m.nets = append(m.nets, ipnet)
	}
	return m, nil
}

// Allow 判断 ip 是否允许。
func (m *IPMatcher) Allow(ip net.IP) bool {
	if m == nil {
		return false
	}
	if m.allowAll {
		return true
	}
	if ip == nil {
		return false
	}
	for _, n := range m.nets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// ParseClientIP 解析常见来源的 IP（仅工具函数；是否信任 XFF 由上层策略决定）。
func ParseClientIP(remoteAddr string) net.IP {
	// remoteAddr 可能是 "1.2.3.4:5678"
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	return net.ParseIP(host)
}
