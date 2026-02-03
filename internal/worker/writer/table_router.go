package writer

import (
	"fmt"
	"time"
)

// TableRouter 决定审计数据落到哪个表。
// 生产常见两种：
// - single：固定表 audit_events
// - daily：按日分表 audit_events_20260107（结合分区/归档策略）
type TableRouter interface {
	TableFor(t time.Time) string
}

// SingleTableRouter 固定表名。
type SingleTableRouter struct {
	Table string
}

func NewSingleTableRouter(table string) *SingleTableRouter {
	if table == "" {
		table = "audit_events"
	}
	return &SingleTableRouter{Table: table}
}

func (r *SingleTableRouter) TableFor(_ time.Time) string {
	return r.Table
}

// DailyTableRouter 按天分表。
type DailyTableRouter struct {
	Prefix string // audit_events_
	Loc    *time.Location
}

func NewDailyTableRouter(prefix string, loc *time.Location) *DailyTableRouter {
	if prefix == "" {
		prefix = "audit_events_"
	}
	if loc == nil {
		loc = time.Local
	}
	return &DailyTableRouter{Prefix: prefix, Loc: loc}
}

func (r *DailyTableRouter) TableFor(t time.Time) string {
	tt := t.In(r.Loc)
	return fmt.Sprintf("%s%04d%02d%02d", r.Prefix, tt.Year(), int(tt.Month()), tt.Day())
}
