package audit

import (
	"context"
	"errors"
	"time"
)

// Writer：将 Event 落库（MySQL）
// v0：定义稳定接口；repo/mysql 细节后续补齐即可。
type Writer interface {
	WriteBatch(ctx context.Context, events []*Event) error
}

// BatchWriter：简单批写器（带 flush 间隔）
// 上层 worker/supervisor 把消费到的事件 push 进来即可。
type BatchWriter struct {
	w             Writer
	batchSize     int
	flushInterval time.Duration
	in            chan *Event
}

type BatchWriterConfig struct {
	BatchSize     int
	FlushInterval time.Duration
	Buffer        int
}

func NewBatchWriter(w Writer, cfg BatchWriterConfig) *BatchWriter {
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 200
	}
	if cfg.FlushInterval <= 0 {
		cfg.FlushInterval = 2 * time.Second
	}
	if cfg.Buffer <= 0 {
		cfg.Buffer = cfg.BatchSize * 4
	}
	return &BatchWriter{
		w:             w,
		batchSize:     cfg.BatchSize,
		flushInterval: cfg.FlushInterval,
		in:            make(chan *Event, cfg.Buffer),
	}
}

func (bw *BatchWriter) In() chan<- *Event { return bw.in }

// Run：阻塞运行，直到 ctx cancel
func (bw *BatchWriter) Run(ctx context.Context) error {
	if bw == nil || bw.w == nil {
		return errors.New("batch writer not configured")
	}

	tk := time.NewTicker(bw.flushInterval)
	defer tk.Stop()

	buf := make([]*Event, 0, bw.batchSize)

	flush := func() error {
		if len(buf) == 0 {
			return nil
		}
		events := buf
		buf = make([]*Event, 0, bw.batchSize)
		return bw.w.WriteBatch(ctx, events)
	}

	for {
		select {
		case <-ctx.Done():
			_ = flush()
			return ctx.Err()
		case e := <-bw.in:
			if e == nil {
				continue
			}
			buf = append(buf, e)
			if len(buf) >= bw.batchSize {
				if err := flush(); err != nil {
					return err
				}
			}
		case <-tk.C:
			if err := flush(); err != nil {
				return err
			}
		}
	}
}
