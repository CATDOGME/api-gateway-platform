# OpenAPI Diff (v0)

- Spec: `api/openapi.yaml`
- Version: `0.1.0`

## Notes

当前仅覆盖 Gateway data-plane 的基础端点：
- `/healthz`
- `/readyz`
- `/metrics`
- `/proxy/{proxyPath}`

后续新增 admin-plane / publish / policy / audit-query 等接口时：
- 只新增 paths / schemas
- 不修改现有字段语义（保证兼容）
