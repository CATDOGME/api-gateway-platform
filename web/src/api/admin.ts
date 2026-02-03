import { requestJSON } from "./http";
import type { ApiKey, AuditEvent, PolicySnapshotMeta, RouteRule, Tenant } from "./types";

// 说明：这些路径是“占位契约”。
// 你后续把 admin 进程的 router/handler 完成后，只需要让后端对齐这些 path 即可。

export async function listTenants(): Promise<{ data: Tenant[] }> {
    return requestJSON("/api/v1/tenants");
}

export async function createTenant(name: string): Promise<{ data: Tenant }> {
    return requestJSON("/api/v1/tenants", { method: "POST", body: { name } });
}

export async function listKeys(): Promise<{ data: ApiKey[] }> {
    return requestJSON("/api/v1/keys");
}

export async function createKey(tenantId: number): Promise<{ data: ApiKey }> {
    return requestJSON("/api/v1/keys", { method: "POST", body: { tenantId } });
}

export async function listRoutes(): Promise<{ data: RouteRule[] }> {
    return requestJSON("/api/v1/routes");
}

export async function upsertRoute(rule: Partial<RouteRule>): Promise<{ data: RouteRule }> {
    return requestJSON("/api/v1/routes", { method: "POST", body: rule });
}

export async function getPolicyMeta(): Promise<{ data: PolicySnapshotMeta }> {
    return requestJSON("/api/v1/policy/meta");
}

export async function publishPolicy(): Promise<{ data: { version: string } }> {
    return requestJSON("/api/v1/policy/publish", { method: "POST", body: {} });
}

export async function queryAudit(limit = 50): Promise<{ data: AuditEvent[] }> {
    return requestJSON(`/api/v1/audit?limit=${encodeURIComponent(String(limit))}`);
}
