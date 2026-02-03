export type ApiError = {
    code: number;
    message: string;
    detail?: unknown;
};

export type ErrorEnvelope = {
    error: ApiError;
};

export type Tenant = {
    id: number;
    name: string;
    status?: string;
    createdAt?: string;
    updatedAt?: string;
};

export type ApiKey = {
    id: number;
    tenantId: number;
    key: string;
    enabled: boolean;
    qps?: number;
    burst?: number;
    dailyQuota?: number;
    createdAt?: string;
    updatedAt?: string;
};

export type RouteRule = {
    id: number;
    tenantId: number;
    routeId: string;
    matchType: "prefix" | "regexp" | "exact";
    matchValue: string;
    upstreams: Array<{ id: string; url: string; weight?: number }>;
    createdAt?: string;
    updatedAt?: string;
};

export type PolicySnapshotMeta = {
    version: string;
    generatedAtMs?: number;
};

export type AuditEvent = {
    id?: string;
    tsMs: number;
    requestId?: string;
    tenantId?: string;
    apiKeyId?: string;
    method: string;
    path: string;
    status: number;
    upstream?: string;
    latencyMs?: number;
};
