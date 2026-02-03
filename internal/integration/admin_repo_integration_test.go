//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"api-gateway-platform/internal/bootstrap"
	"api-gateway-platform/internal/config"
	"api-gateway-platform/internal/repo"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func loadAdminConfig(t *testing.T) *config.AdminConfig {
	//t.Helper()

	// 你可以在跑测试时指定：ADMIN_CONFIG=./configs/admin.yaml
	path := os.Getenv("ADMIN_CONFIG")
	if path == "" {
		path = "/home/luo/GIN/api-gateway-platform/configs/admin.yaml"
	}

	cfg, err := config.LoadAdminFromFile(path)
	if err != nil {
		t.Fatalf("LoadAdminFromFile(%s) failed: %v", path, err)
	}
	fmt.Println("okok")
	return cfg
}

func buildDeps(t *testing.T, cfg *config.AdminConfig) *bootstrap.Deps {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	deps, err := bootstrap.BuildCommonDeps(ctx, cfg.Logging, cfg.MySQL, cfg.Redis, cfg.Observability)
	if err != nil {
		t.Fatalf("BuildCommonDeps failed: %v", err)
	}
	t.Cleanup(func() { _ = deps.Close(context.Background()) })
	return deps
}

func openGormFromDepsDB(t *testing.T, deps *bootstrap.Deps) *gorm.DB {
	t.Helper()

	// 用 bootstrap 创建的 *sql.DB 来构建 gorm（连接池一致）
	gdb, err := gorm.Open(mysql.New(mysql.Config{
		Conn: deps.DB,
		// 避免 gorm 初始化时查询版本导致某些权限/代理环境下失败（可选）
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("gorm.Open failed: %v", err)
	}
	return gdb
}

func uniq(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}

func Test_Admin_Bootstrap_RepoCRUD(t *testing.T) {
	cfg := loadAdminConfig(t)
	deps := buildDeps(t, cfg)
	gdb := openGormFromDepsDB(t, deps)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// --- repos（按你现在的 B1：repo 构造函数接 *gorm.DB）
	tenantRepo := repo.NewTenantRepo(gdb)
	keyRepo := repo.NewKeyRepo(gdb)
	routeRepo := repo.NewRouteRepo(gdb)
	aclRepo := repo.NewACLRepo(gdb)
	ffRepo := repo.NewFeatureFlagRepo(gdb)
	pvRepo := repo.NewPolicyVersionRepo(gdb)
	policyRepo := repo.NewPolicyRepo(gdb)
	auditRepo := repo.NewAuditRepo(gdb)
	adminUserRepo := repo.NewAdminUserRepo(gdb)

	// -------------------------
	// 1) Tenant CRUD
	// -------------------------
	tenantName := uniq("t")
	tid, err := tenantRepo.Create(ctx, &repo.Tenant{
		Name:        tenantName,
		Description: "integration test",
		Enabled:     true,
	})
	if err != nil {
		t.Fatalf("tenantRepo.Create: %v", err)
	}
	t.Cleanup(func() { _ = tenantRepo.Delete(context.Background(), tid) })

	gotTenant, err := tenantRepo.GetByID(ctx, tid)
	if err != nil {
		t.Fatalf("tenantRepo.GetByID: %v", err)
	}
	if gotTenant.Name != tenantName {
		t.Fatalf("tenant name mismatch: %s != %s", gotTenant.Name, tenantName)
	}

	_, err = tenantRepo.GetByName(ctx, tenantName)
	if err != nil {
		t.Fatalf("tenantRepo.GetByName: %v", err)
	}

	_, total, err := tenantRepo.List(ctx, repo.TenantListQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("tenantRepo.List: %v", err)
	}
	if total <= 0 {
		t.Fatalf("tenantRepo.List total should > 0")
	}

	// -------------------------
	// 2) Key CRUD
	// -------------------------
	kid, rawKey, err := keyRepo.Create(ctx, tid, "k1", "note", repo.KeyMeta{})
	if err != nil {
		t.Fatalf("keyRepo.Create: %v", err)
	}
	t.Cleanup(func() { _ = keyRepo.Delete(context.Background(), kid) })
	if !strings.HasPrefix(rawKey, "ak_") {
		t.Fatalf("rawKey format unexpected: %s", rawKey)
	}

	gotKey, err := keyRepo.Get(ctx, kid)
	if err != nil {
		t.Fatalf("keyRepo.Get: %v", err)
	}
	if gotKey.TenantID != tid {
		t.Fatalf("key tenant mismatch")
	}

	_, _, err = keyRepo.List(ctx, repo.KeyListQuery{TenantID: tid, Limit: 10, Offset: 0})
	if err != nil {
		t.Fatalf("keyRepo.List: %v", err)
	}

	newName := "k1-renamed"
	enabled := true
	if err := keyRepo.Update(ctx, kid, &newName, nil, &enabled, nil); err != nil {
		t.Fatalf("keyRepo.Update: %v", err)
	}

	// -------------------------
	// 3) Route CRUD
	// -------------------------
	route := &repo.Route{
		TenantID: tid,
		Method:   "GET",
		Path:     "/hello",
		Upstream: "http://example:8080",
		Enabled:  true,
		MetaJSON: `{"x":1}`,
	}
	rid, err := routeRepo.Create(ctx, route)
	if err != nil {
		t.Fatalf("routeRepo.Create: %v", err)
	}
	t.Cleanup(func() { _ = routeRepo.Delete(context.Background(), rid) })

	_, err = routeRepo.GetByID(ctx, rid)
	if err != nil {
		t.Fatalf("routeRepo.GetByID: %v", err)
	}

	_, err = routeRepo.FindExact(ctx, tid, "GET", "/hello")
	if err != nil {
		t.Fatalf("routeRepo.FindExact: %v", err)
	}

	// 老接口分页
	_, err = routeRepo.ListByTenant(ctx, tid, 10, 0)
	if err != nil {
		t.Fatalf("routeRepo.ListByTenant: %v", err)
	}

	// 新接口：List（如果你 route_repo.go 有这个方法，编译会通过；没有就删掉这段）
	_, _, _ = routeRepo.List(ctx, repo.RouteListQuery{TenantID: tid, Limit: 10, Offset: 0})

	// Patch（如果你 route_repo.go 有 Patch；没有就删掉）
	newUp := "http://example:9090"
	if err := routeRepo.Patch(ctx, rid, repo.RoutePatch{Upstream: &newUp}); err != nil {
		// 若你没实现 Patch，这里会编译不过；直接删除这段即可
		t.Fatalf("routeRepo.Patch: %v", err)
	}

	// -------------------------
	// 4) ACL Upsert + List + Delete
	// -------------------------
	acl := &repo.ACLRule{
		TenantID: tid,
		KeyID:    kid,
		Method:   "GET",
		Path:     "/hello",
		Allow:    true,
	}
	aclID, err := aclRepo.Upsert(ctx, acl)
	if err != nil {
		t.Fatalf("aclRepo.Upsert: %v", err)
	}
	t.Cleanup(func() { _ = aclRepo.Delete(context.Background(), aclID) })

	_, err = aclRepo.ListByKey(ctx, kid, 10, 0)
	if err != nil {
		t.Fatalf("aclRepo.ListByKey: %v", err)
	}

	// -------------------------
	// 5) FeatureFlag Upsert + Get + List + Delete
	// -------------------------
	ff := &repo.FeatureFlag{
		TenantID:  tid,
		Key:       "flag_demo",
		Enabled:   true,
		RulesJSON: `{"pct":100}`,
	}
	ffID, err := ffRepo.Upsert(ctx, ff)
	if err != nil {
		t.Fatalf("ffRepo.Upsert: %v", err)
	}
	t.Cleanup(func() { _ = ffRepo.Delete(context.Background(), ffID) })

	_, err = ffRepo.Get(ctx, tid, "flag_demo")
	if err != nil {
		t.Fatalf("ffRepo.Get: %v", err)
	}

	_, _, err = ffRepo.List(ctx, repo.FeatureFlagListQuery{TenantID: tid, Limit: 10, Offset: 0})
	if err != nil {
		t.Fatalf("ffRepo.List: %v", err)
	}

	// -------------------------
	// 6) PolicyVersion + Snapshot
	// -------------------------
	pv1, err := pvRepo.NextVersion(ctx, tid, "c1", "tester")
	if err != nil {
		t.Fatalf("pvRepo.NextVersion(1): %v", err)
	}
	pv2, err := pvRepo.NextVersion(ctx, tid, "c2", "tester")
	if err != nil {
		t.Fatalf("pvRepo.NextVersion(2): %v", err)
	}
	if pv2.Version != pv1.Version+1 {
		t.Fatalf("version not monotonic: %d -> %d", pv1.Version, pv2.Version)
	}

	sid, err := policyRepo.SaveSnapshot(ctx, tid, pv2.Version, `{"routes":[]}`)
	if err != nil {
		t.Fatalf("policyRepo.SaveSnapshot: %v", err)
	}
	_ = sid

	_, err = policyRepo.GetByVersion(ctx, tid, pv2.Version)
	if err != nil {
		t.Fatalf("policyRepo.GetByVersion: %v", err)
	}

	_, err = policyRepo.GetLatestSnapshot(ctx, tid)
	if err != nil {
		t.Fatalf("policyRepo.GetLatestSnapshot: %v", err)
	}

	// -------------------------
	// 7) Audit insert + query
	// -------------------------
	err = auditRepo.InsertBatch(ctx, []repo.AuditEvent{
		{
			TenantID:  tid,
			KeyID:     kid,
			RouteID:   rid,
			Method:    "GET",
			Path:      "/hello",
			Status:    200,
			LatencyMS: 12,
			RequestID: uniq("req"),
			IP:        "127.0.0.1",
			UserAgent: "integration",
			ExtraJSON: `{"ok":true}`,
		},
	})
	if err != nil {
		t.Fatalf("auditRepo.InsertBatch: %v", err)
	}

	_, _, err = auditRepo.Query(ctx, repo.AuditQuery{
		Limit:  10,
		Offset: 0,
		TenantID: func() *int64 {
			x := tid
			return &x
		}(),
	})
	if err != nil {
		t.Fatalf("auditRepo.Query: %v", err)
	}

	// -------------------------
	// 8) AdminUser CRUD
	// -------------------------
	u := &repo.AdminUser{
		Username:     uniq("admin"),
		PasswordHash: "bcrypt_hash_demo",
		Status:       "active",
		RolesJSON:    `["admin"]`,
	}
	uid, err := adminUserRepo.Create(ctx, u)
	if err != nil {
		t.Fatalf("adminUserRepo.Create: %v", err)
	}
	t.Cleanup(func() { _ = adminUserRepo.Delete(context.Background(), uid) })

	_, err = adminUserRepo.GetByUsername(ctx, u.Username)
	if err != nil {
		t.Fatalf("adminUserRepo.GetByUsername: %v", err)
	}

	_, err = adminUserRepo.List(ctx, 10, 0)
	if err != nil {
		t.Fatalf("adminUserRepo.List: %v", err)
	}

	u.ID = uid
	u.Status = "disabled"
	if err := adminUserRepo.Update(ctx, u); err != nil {
		t.Fatalf("adminUserRepo.Update: %v", err)
	}
}
