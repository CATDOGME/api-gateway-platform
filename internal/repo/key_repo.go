package repo

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"gorm.io/gorm"
)

type APIKeyStatus string

const (
	KeyStatusActive   APIKeyStatus = "active"
	KeyStatusDisabled APIKeyStatus = "disabled"
	KeyStatusRevoked  APIKeyStatus = "revoked"
)

type APIKey struct {
	ID       int64
	TenantID int64
	Name     string
	Note     string
	Status   APIKeyStatus

	KeyHash   string
	KeyPrefix string
	HashAlgo  string

	MetaJSON   json.RawMessage
	ScopesJSON json.RawMessage

	ExpiresAt     *time.Time
	RevokedAt     *time.Time
	RevokedReason string

	LastUsedAt *time.Time
	LastUsedIP net.IP

	RotatedFromKeyID *int64

	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

type KeyCreateReq struct {
	TenantID   int64
	Name       string
	Note       string
	MetaJSON   json.RawMessage
	ScopesJSON json.RawMessage
	ExpiresAt  *time.Time
}

type KeyListQuery struct {
	TenantID int64
	Keyword  string
	Status   *APIKeyStatus
	Limit    int
	Offset   int
}

type KeyRepository interface {
	Create(ctx context.Context, req KeyCreateReq) (id int64, rawKey string, err error)
	Get(ctx context.Context, id int64) (*APIKey, error)
	GetByHash(ctx context.Context, keyHash string) (*APIKey, error)
	List(ctx context.Context, q KeyListQuery) ([]APIKey, int64, error)
	Update(ctx context.Context, id int64, expectedVersion int64, patch KeyPatch) (newVersion int64, err error)
	Revoke(ctx context.Context, id int64, expectedVersion int64, reason string) (newVersion int64, err error)
	Delete(ctx context.Context, id int64, expectedVersion int64) error
	TouchLastUsed(ctx context.Context, id int64, usedAt time.Time, ip net.IP) error
}

type KeyPatch struct {
	Name       *string
	Note       *string
	Status     *APIKeyStatus
	MetaJSON   *json.RawMessage
	ScopesJSON *json.RawMessage
	ExpiresAt  **time.Time
}

type apiKeyModel struct {
	ID int64 `gorm:"column:id;primaryKey;autoIncrement"`

	TenantID int64  `gorm:"column:tenant_id;not null;index:idx_api_keys_tenant,priority:1"`
	Name     string `gorm:"column:name;type:varchar(128);not null;uniqueIndex:uk_api_keys_tenant_name,priority:2"`

	Note *string `gorm:"column:note;type:text"`

	Status string `gorm:"column:status;type:enum('active','disabled','revoked');not null;index:idx_api_keys_tenant_status,priority:2"`

	KeyHash   string `gorm:"column:key_hash;type:char(64);not null;uniqueIndex:uk_api_keys_key_hash"`
	KeyPrefix string `gorm:"column:key_prefix;type:char(12);not null;index:idx_api_keys_prefix,priority:2"`
	HashAlgo  string `gorm:"column:hash_algo;type:varchar(16);not null"`

	MetaJSON   *string `gorm:"column:meta_json;type:json"`
	ScopesJSON *string `gorm:"column:scopes_json;type:json"`

	ExpiresAt     *time.Time `gorm:"column:expires_at"`
	RevokedAt     *time.Time `gorm:"column:revoked_at"`
	RevokedReason *string    `gorm:"column:revoked_reason;type:varchar(256)"`

	LastUsedAt *time.Time `gorm:"column:last_used_at"`
	LastUsedIP []byte     `gorm:"column:last_used_ip;type:varbinary(16)"`

	RotatedFromKeyID *int64 `gorm:"column:rotated_from_key_id;index:idx_api_keys_rotated_from"`

	Version   int64     `gorm:"column:version;not null;default:1"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`
}

func (apiKeyModel) TableName() string { return "api_keys" }

type GormKeyRepo struct{ db *gorm.DB }

func NewKeyRepo(db *gorm.DB) *GormKeyRepo { return &GormKeyRepo{db: db} }

func (r *GormKeyRepo) Create(ctx context.Context, req KeyCreateReq) (int64, string, error) {
	if r == nil || r.db == nil || req.TenantID <= 0 {
		return 0, "", ErrInvalidArgument
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 128 {
		return 0, "", ErrInvalidArgument
	}

	metaStr, err := normalizeJSON(req.MetaJSON)
	if err != nil {
		return 0, "", fmt.Errorf("invalid meta_json: %w", err)
	}
	scopesStr, err := normalizeJSON(req.ScopesJSON)
	if err != nil {
		return 0, "", fmt.Errorf("invalid scopes_json: %w", err)
	}

	now := time.Now().UTC()

	rawKey, keyHash, prefix, algo, err := generateAPIKeyV1(12)
	if err != nil {
		return 0, "", fmt.Errorf("generate api key: %w", err)
	}

	var notePtr *string
	if strings.TrimSpace(req.Note) != "" {
		n := req.Note
		notePtr = &n
	}

	var metaPtr *string
	if metaStr != "" {
		metaPtr = &metaStr
	}
	var scopesPtr *string
	if scopesStr != "" {
		scopesPtr = &scopesStr
	}

	m := apiKeyModel{
		TenantID: req.TenantID,
		Name:     name,
		Note:     notePtr,

		Status:    string(KeyStatusActive),
		KeyHash:   keyHash,
		KeyPrefix: prefix,
		HashAlgo:  algo,

		MetaJSON:   metaPtr,
		ScopesJSON: scopesPtr,

		ExpiresAt: req.ExpiresAt,

		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		if IsDuplicateKeyError(err) {
			return 0, "", ErrConflict
		}
		return 0, "", fmt.Errorf("insert api_key: %w", err)
	}

	return m.ID, rawKey, nil
}

func (r *GormKeyRepo) Get(ctx context.Context, id int64) (*APIKey, error) {
	if r == nil || r.db == nil || id <= 0 {
		return nil, ErrInvalidArgument
	}
	var m apiKeyModel
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get api_key: %w", err)
	}
	return mapAPIKeyModel(&m), nil
}

func (r *GormKeyRepo) GetByHash(ctx context.Context, keyHash string) (*APIKey, error) {
	if r == nil || r.db == nil {
		return nil, ErrInvalidArgument
	}
	keyHash = strings.TrimSpace(keyHash)
	if keyHash == "" || len(keyHash) != 64 {
		return nil, ErrInvalidArgument
	}
	var m apiKeyModel
	err := r.db.WithContext(ctx).
		Where("key_hash = ?", keyHash).
		Limit(1).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get api_key by hash: %w", err)
	}
	return mapAPIKeyModel(&m), nil
}

func (r *GormKeyRepo) List(ctx context.Context, q KeyListQuery) ([]APIKey, int64, error) {
	if r == nil || r.db == nil || q.TenantID <= 0 {
		return nil, 0, ErrInvalidArgument
	}
	if q.Limit <= 0 {
		q.Limit = 20
	}
	if q.Limit > 200 {
		q.Limit = 200
	}
	if q.Offset < 0 {
		q.Offset = 0
	}

	dbq := r.db.WithContext(ctx).Model(&apiKeyModel{}).
		Where("tenant_id = ?", q.TenantID)

	if q.Status != nil {
		dbq = dbq.Where("status = ?", string(*q.Status))
	}
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := "%" + kw + "%"
		dbq = dbq.Where("(name LIKE ? OR note LIKE ?)", like, like)
	}

	var total int64
	if err := dbq.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count api_keys: %w", err)
	}

	var ms []apiKeyModel
	if err := dbq.Order("id DESC").Limit(q.Limit).Offset(q.Offset).Find(&ms).Error; err != nil {
		return nil, 0, fmt.Errorf("list api_keys: %w", err)
	}

	out := make([]APIKey, 0, len(ms))
	for i := range ms {
		out = append(out, *mapAPIKeyModel(&ms[i]))
	}
	return out, total, nil
}

func (r *GormKeyRepo) Update(ctx context.Context, id int64, expectedVersion int64, patch KeyPatch) (int64, error) {
	if r == nil || r.db == nil || id <= 0 || expectedVersion <= 0 {
		return 0, ErrInvalidArgument
	}

	updates := map[string]any{}

	if patch.Name != nil {
		n := strings.TrimSpace(*patch.Name)
		if n == "" || len(n) > 128 {
			return 0, ErrInvalidArgument
		}
		updates["name"] = n
	}
	if patch.Note != nil {
		if strings.TrimSpace(*patch.Note) == "" {
			updates["note"] = nil
		} else {
			updates["note"] = *patch.Note
		}
	}
	if patch.Status != nil {
		s := strings.TrimSpace(string(*patch.Status))
		if s != string(KeyStatusActive) && s != string(KeyStatusDisabled) && s != string(KeyStatusRevoked) {
			return 0, ErrInvalidArgument
		}
		// 不允许通过 Update 直接 revoked（用 Revoke 走带 reason/at 的语义）
		if s == string(KeyStatusRevoked) {
			return 0, ErrInvalidArgument
		}
		updates["status"] = s
	}
	if patch.MetaJSON != nil {
		metaStr, err := normalizeJSON(*patch.MetaJSON)
		if err != nil {
			return 0, fmt.Errorf("invalid meta_json: %w", err)
		}
		if metaStr == "" {
			updates["meta_json"] = nil
		} else {
			updates["meta_json"] = metaStr
		}
	}
	if patch.ScopesJSON != nil {
		scopesStr, err := normalizeJSON(*patch.ScopesJSON)
		if err != nil {
			return 0, fmt.Errorf("invalid scopes_json: %w", err)
		}
		if scopesStr == "" {
			updates["scopes_json"] = nil
		} else {
			updates["scopes_json"] = scopesStr
		}
	}
	if patch.ExpiresAt != nil {
		// 二级指针：&nil 表示置空
		updates["expires_at"] = *patch.ExpiresAt
	}

	if len(updates) == 0 {
		return expectedVersion, nil
	}

	now := time.Now().UTC()
	updates["updated_at"] = now
	updates["version"] = gorm.Expr("version + 1")

	res := r.db.WithContext(ctx).
		Model(&apiKeyModel{}).
		Where("id = ? AND version = ?", id, expectedVersion).
		Updates(updates)

	if res.Error != nil {
		if IsDuplicateKeyError(res.Error) {
			return 0, ErrConflict
		}
		return 0, fmt.Errorf("update api_key: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		// 区分 not found / conflict（生产排障关键）
		exists, err := r.existsByID(ctx, id)
		if err != nil {
			return 0, err
		}
		if !exists {
			return 0, ErrNotFound
		}
		return 0, ErrConflict
	}

	return expectedVersion + 1, nil
}

func (r *GormKeyRepo) Revoke(ctx context.Context, id int64, expectedVersion int64, reason string) (int64, error) {
	if r == nil || r.db == nil || id <= 0 || expectedVersion <= 0 {
		return 0, ErrInvalidArgument
	}
	reason = strings.TrimSpace(reason)
	if len(reason) > 256 {
		return 0, ErrInvalidArgument
	}

	now := time.Now().UTC()
	var reasonPtr *string
	if reason != "" {
		reasonPtr = &reason
	}

	updates := map[string]any{
		"status":         string(KeyStatusRevoked),
		"revoked_at":     now,
		"revoked_reason": reasonPtr,
		"updated_at":     now,
		"version":        gorm.Expr("version + 1"),
	}

	res := r.db.WithContext(ctx).
		Model(&apiKeyModel{}).
		Where("id = ? AND version = ?", id, expectedVersion).
		Updates(updates)

	if res.Error != nil {
		return 0, fmt.Errorf("revoke api_key: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		exists, err := r.existsByID(ctx, id)
		if err != nil {
			return 0, err
		}
		if !exists {
			return 0, ErrNotFound
		}
		return 0, ErrConflict
	}

	return expectedVersion + 1, nil
}

func (r *GormKeyRepo) Delete(ctx context.Context, id int64, expectedVersion int64) error {
	if r == nil || r.db == nil || id <= 0 || expectedVersion <= 0 {
		return ErrInvalidArgument
	}

	res := r.db.WithContext(ctx).
		Where("id = ? AND version = ?", id, expectedVersion).
		Delete(&apiKeyModel{})

	if res.Error != nil {
		return fmt.Errorf("delete api_key: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		exists, err := r.existsByID(ctx, id)
		if err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
		return ErrConflict
	}
	return nil
}

func (r *GormKeyRepo) TouchLastUsed(ctx context.Context, id int64, usedAt time.Time, ip net.IP) error {
	if r == nil || r.db == nil || id <= 0 {
		return ErrInvalidArgument
	}
	usedAt = usedAt.UTC()
	ip16 := ipTo16Bytes(ip)

	updates := map[string]any{
		"last_used_at": usedAt,
		"last_used_ip": ip16,
		"updated_at":   time.Now().UTC(),
	}

	res := r.db.WithContext(ctx).
		Model(&apiKeyModel{}).
		Where("id = ?", id).
		Updates(updates)

	if res.Error != nil {
		return fmt.Errorf("touch last_used: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// existsByID：用于把 RowsAffected==0 拆成 NotFound/Conflict
func (r *GormKeyRepo) existsByID(ctx context.Context, id int64) (bool, error) {
	var x int64
	err := r.db.WithContext(ctx).
		Model(&apiKeyModel{}).
		Select("id").
		Where("id = ?", id).
		Limit(1).
		Scan(&x).Error
	if err != nil {
		return false, fmt.Errorf("check api_key exists: %w", err)
	}
	return x != 0, nil
}

func mapAPIKeyModel(m *apiKeyModel) *APIKey {
	out := &APIKey{
		ID:       m.ID,
		TenantID: m.TenantID,
		Name:     m.Name,
		Status:   APIKeyStatus(m.Status),

		KeyHash:   m.KeyHash,
		KeyPrefix: m.KeyPrefix,
		HashAlgo:  m.HashAlgo,

		ExpiresAt:        m.ExpiresAt,
		RevokedAt:        m.RevokedAt,
		Version:          m.Version,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
		RotatedFromKeyID: m.RotatedFromKeyID,
		LastUsedAt:       m.LastUsedAt,
	}

	if m.Note != nil {
		out.Note = *m.Note
	}
	if m.MetaJSON != nil {
		out.MetaJSON = json.RawMessage(*m.MetaJSON)
	} else {
		out.MetaJSON = nil
	}
	if m.ScopesJSON != nil {
		out.ScopesJSON = json.RawMessage(*m.ScopesJSON)
	} else {
		out.ScopesJSON = nil
	}
	if m.RevokedReason != nil {
		out.RevokedReason = *m.RevokedReason
	}
	if len(m.LastUsedIP) > 0 {
		out.LastUsedIP = net.IP(m.LastUsedIP)
	}
	return out
}

func normalizeJSON(b json.RawMessage) (string, error) {
	if len(b) == 0 {
		return "", nil
	}
	// 允许传入 "{}" / "[]" 等合法 JSON；同时做一次反序列化校验
	var tmp any
	if err := json.Unmarshal(b, &tmp); err != nil {
		return "", err
	}
	// 返回原始字符串（也可以返回标准化 json.Marshal(tmp) 的结果）
	return string(b), nil
}

func ipTo16Bytes(ip net.IP) []byte {
	if ip == nil {
		return nil
	}
	ip16 := ip.To16()
	if ip16 == nil {
		return nil
	}
	b := make([]byte, 16)
	copy(b, ip16)
	return b
}

// generateAPIKeyV1：生成随机 raw key + sha256 hash + prefix。
func generateAPIKeyV1(prefixLen int) (rawKey string, keyHash string, keyPrefix string, algo string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", "", "", err
	}
	raw := "ak_" + hex.EncodeToString(buf) // 明文只返回一次
	sum := sha256.Sum256([]byte(raw))
	hash := hex.EncodeToString(sum[:])

	pfx := raw
	if prefixLen > 0 && len(raw) > prefixLen {
		pfx = raw[:prefixLen]
	}
	return raw, hash, pfx, "SHA256", nil
}

var _ KeyRepository = (*GormKeyRepo)(nil)

// 防止某些构建标签组合导致 errors 未使用
var _ = errors.Is
