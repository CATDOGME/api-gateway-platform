package supervisor

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"api-gateway-platform/internal/config"
	"api-gateway-platform/internal/worker/consumer"
	"api-gateway-platform/internal/worker/writer"

	// 依赖后续由你项目的 internal/audit 补齐
	"api-gateway-platform/internal/audit"
)

// Supervisor：worker 主循环与并发控制。
// 职责：
// - 确保 consumer group
// - 读取新消息 / Claim pending
// - 解码 -> batch -> 写 MySQL -> ACK
type Supervisor struct {
	lg *zap.Logger

	db *sql.DB
	r  *redis.Client

	cfg config.WorkerConfig

	consumer *consumer.StreamConsumer
	writer   *writer.MySQLBatchWriter
}

func NewSupervisor(lg *zap.Logger, db *sql.DB, r *redis.Client, cfg config.WorkerConfig) (*Supervisor, error) {
	if lg == nil {
		lg = zap.NewNop()
	}
	if db == nil {
		return nil, errors.New("worker supervisor: db nil")
	}
	if r == nil {
		return nil, errors.New("worker supervisor: redis nil")
	}

	// stream cfg
	sc := consumer.StreamConsumerConfig{
		StreamKey: cfg.AuditWorker.Stream.StreamKey,
		Group:     cfg.AuditWorker.Stream.Group,
		Consumer:  cfg.AuditWorker.Stream.Consumer,
		Block:     cfg.AuditWorker.Stream.Block(),
		Count:     cfg.AuditWorker.Stream.Count,
	}
	c := consumer.NewStreamConsumer(lg, r, sc)

	// table strategy
	var tr writer.TableRouter
	switch cfg.AuditWorker.Writer.TableStrategy {
	case "daily":
		tr = writer.NewDailyTableRouter("audit_events_", time.Local)
	default:
		tr = writer.NewSingleTableRouter("audit_events")
	}
	w := writer.NewMySQLBatchWriter(lg, db, tr, writer.MySQLBatchWriterConfig{
		BatchSize:     cfg.AuditWorker.Writer.BatchSize,
		FlushInterval: cfg.AuditWorker.Writer.FlushInterval(),
		Backoff:       cfg.AuditWorker.Writer.Backoff(),
		TableStrategy: cfg.AuditWorker.Writer.TableStrategy,
	})

	return &Supervisor{
		lg:       lg,
		db:       db,
		r:        r,
		cfg:      cfg,
		consumer: c,
		writer:   w,
	}, nil
}

// Run：阻塞运行，直到 ctx cancel 或发生不可恢复错误。
func (s *Supervisor) Run(ctx context.Context) error {
	if s == nil {
		return errors.New("worker supervisor nil")
	}
	if err := s.consumer.EnsureGroup(ctx); err != nil {
		return err
	}

	s.lg.Info("audit worker started",
		zap.String("stream", s.consumer.StreamKey()),
		zap.String("group", s.consumer.Group()),
		zap.String("consumer", s.consumer.Consumer()),
	)

	flushEvery := s.writer.FlushInterval()
	if flushEvery <= 0 {
		flushEvery = 500 * time.Millisecond
	}
	ticker := time.NewTicker(flushEvery)
	defer ticker.Stop()

	// pending claim ticker（可配置）
	claimEvery := 5 * time.Second
	if s.cfg.AuditWorker.Stream.ClaimIdleMS > 0 {
		claimEvery = 5 * time.Second
	}
	claimTicker := time.NewTicker(claimEvery)
	defer claimTicker.Stop()

	var (
		buf    = make([]audit.Event, 0, s.writer.BatchSize())
		bufIDs = make([]string, 0, s.writer.BatchSize())
	)

	flush := func() error {
		if len(buf) == 0 {
			return nil
		}
		// 写 MySQL
		if err := s.writer.WriteBatch(ctx, buf); err != nil {
			s.lg.Error("write batch failed", zap.Error(err))
			// 退避，避免 busy loop
			select {
			case <-time.After(s.writer.Backoff()):
			case <-ctx.Done():
				return ctx.Err()
			}
			// 写失败不 ACK，等下次重试（pending 中会再次被 claim）
			return err
		}

		// ACK
		if err := s.consumer.Ack(ctx, bufIDs...); err != nil {
			s.lg.Error("ack failed", zap.Error(err))
			// ACK 失败会导致重复消费（至少一次语义），上层需幂等或用 event_id 去重
			return err
		}

		buf = buf[:0]
		bufIDs = bufIDs[:0]
		return nil
	}

	for {
		select {
		case <-ctx.Done():
			_ = flush()
			return ctx.Err()

		case <-ticker.C:
			_ = flush()

		case <-claimTicker.C:
			// 抢占 pending（消费者异常退出导致）
			minIdle := s.cfg.AuditWorker.Stream.ClaimIdle()
			msgs, err := consumer.ClaimPending(
				ctx,
				s.r,
				s.consumer.StreamKey(),
				s.consumer.Group(),
				s.consumer.Consumer(),
				minIdle,
				s.cfg.AuditWorker.Stream.ClaimBatch,
			)
			if err != nil {
				s.lg.Warn("claim pending failed", zap.Error(err))
				continue
			}
			if len(msgs) == 0 {
				continue
			}
			events, ids := decodeMessages(msgs)
			buf = append(buf, events...)
			bufIDs = append(bufIDs, ids...)
			if len(buf) >= s.writer.BatchSize() {
				_ = flush()
			}

		default:
			// 读新消息
			msgs, err := s.consumer.ReadNew(ctx)
			if err != nil {
				// redis 临时错误：退避
				s.lg.Warn("read stream failed", zap.Error(err))
				select {
				case <-time.After(s.writer.Backoff()):
				case <-ctx.Done():
					_ = flush()
					return ctx.Err()
				}
				continue
			}
			if len(msgs) == 0 {
				// 无消息时避免空转（BLOCK=0 时）
				time.Sleep(10 * time.Millisecond)
				continue
			}

			events, ids := decodeMessages(msgs)
			buf = append(buf, events...)
			bufIDs = append(bufIDs, ids...)
			if len(buf) >= s.writer.BatchSize() {
				_ = flush()
			}
		}
	}
}

// decodeMessages：将 Redis stream message 转为 audit.Event。
// v0：稳定接口；解码细节由 internal/audit 逐步完善。
// 约定：message.Values 至少包含 "payload"（JSON）或直接是字段 map。
func decodeMessages(msgs []redis.XMessage) ([]audit.Event, []string) {
	events := make([]audit.Event, 0, len(msgs))
	ids := make([]string, 0, len(msgs))

	for _, m := range msgs {
		ids = append(ids, m.ID)

		// v0：先走 audit.DecodeFromStreamValues（后续你补 internal/audit）
		// 若该函数暂时不存在，可先把下面调用替换为 audit.Event{...} 占位
		ev, err := audit.DecodeFromStreamValues(m.Values)
		if err != nil {
			// 解码失败：仍返回一个最小事件，避免阻塞；后续可写入 DLQ
			ev = audit.Event{
				TS:        time.Now(),
				Method:    "UNKNOWN",
				Path:      "UNKNOWN",
				Status:    0,
				ExtraJSON: fmt.Sprintf(`{"decode_error":%q}`, err.Error()),
			}
		}
		events = append(events, ev)
	}
	return events, ids
}
