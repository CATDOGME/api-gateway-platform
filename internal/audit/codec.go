package audit

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
)

// Codec：事件编解码（json/msgpack 可扩展）
//
// v0：默认 JSON；后续要 msgpack 只新增文件实现，不改接口。
type Codec interface {
	Encode(e *Event) ([]byte, error)
	Decode(b []byte) (*Event, error)
	ContentType() string
}

// JSONCodec：纯 JSON 编解码
type JSONCodec struct{}

func NewJSONCodec() *JSONCodec { return &JSONCodec{} }

func (c *JSONCodec) ContentType() string { return "application/json" }

func (c *JSONCodec) Encode(e *Event) ([]byte, error) {
	if e == nil {
		return nil, errors.New("nil event")
	}
	return json.Marshal(e)
}

func (c *JSONCodec) Decode(b []byte) (*Event, error) {
	if len(b) == 0 {
		return nil, errors.New("empty payload")
	}
	var e Event
	if err := json.Unmarshal(b, &e); err != nil {
		return nil, err
	}
	return &e, nil
}

// GzipCodec：对底层 codec 做 gzip 包装（可选）
// 用于 stream 内容体积优化，CPU 换 IO。
type GzipCodec struct {
	Inner Codec
}

func NewGzipCodec(inner Codec) *GzipCodec {
	if inner == nil {
		inner = NewJSONCodec()
	}
	return &GzipCodec{Inner: inner}
}

func (c *GzipCodec) ContentType() string {
	return c.Inner.ContentType() + "+gzip"
}

func (c *GzipCodec) Encode(e *Event) ([]byte, error) {
	raw, err := c.Inner.Encode(e)
	if err != nil {
		return nil, err
	}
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
}

func (c *GzipCodec) Decode(b []byte) (*Event, error) {
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer zr.Close()

	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	return c.Inner.Decode(raw)
}
