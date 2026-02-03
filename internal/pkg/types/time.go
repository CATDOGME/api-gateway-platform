package types

import "time"

// UnixMilli 用于 JSON/DB 里表示毫秒时间戳
type UnixMilli int64

func NowUnixMilli() UnixMilli {
	return UnixMilli(time.Now().UnixMilli())
}

func (u UnixMilli) Time() time.Time {
	return time.UnixMilli(int64(u))
}
