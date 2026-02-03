package policy

import "context"

// Store：快照读取/写入抽象（Redis/MySQL/对象存储都可实现）
//
// Gateway：启动时 LoadLatest；运行中 watch version -> LoadByVersion -> Store
// Admin：publish 时 WriteSnapshot + PublishVersion
type Store interface {
	LoadLatest(ctx context.Context) (*Snapshot, error)
	LoadByVersion(ctx context.Context, v Version) (*Snapshot, error)

	// 可选：管理面/发布端用（网关一般只读）
	WriteSnapshot(ctx context.Context, s *Snapshot) error
}

// Watcher：版本变更订阅（redis pubsub/stream/kafka 等都可实现）
type Watcher interface {
	Watch(ctx context.Context) (<-chan Version, error)
}
