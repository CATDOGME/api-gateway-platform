import type { ErrorEnvelope } from "./types";

function getBaseURL(): string {
    // 生产建议：由网关或 admin 进程提供静态资源时，用相对路径
    // 例如 VITE_API_BASE_URL="/admin"
    return import.meta.env.VITE_API_BASE_URL ?? "http://127.0.0.1:8081";
}

function getAdminToken(): string | null {
    return localStorage.getItem("ADMIN_TOKEN");
}

export type HttpOptions = {
    method?: string;
    headers?: Record<string, string>;
    body?: any;
    signal?: AbortSignal;
};

export async function requestJSON<T>(path: string, opt: HttpOptions = {}): Promise<T> {
    const url = new URL(path, getBaseURL()).toString();
    const headers: Record<string, string> = {
        "Content-Type": "application/json",
        ...(opt.headers ?? {})
    };

    const tok = getAdminToken();
    if (tok) headers["Authorization"] = `Bearer ${tok}`;

    const res = await fetch(url, {
        method: opt.method ?? "GET",
        headers,
        body: opt.body === undefined ? undefined : JSON.stringify(opt.body),
        signal: opt.signal
    });

    const text = await res.text();
    const ct = res.headers.get("content-type") ?? "";

    if (res.ok) {
        if (ct.includes("application/json")) {
            return JSON.parse(text) as T;
        }
        // 某些接口返回纯文本
        return (text as unknown) as T;
    }

    // 失败时尽可能解析成 ErrorEnvelope
    if (ct.includes("application/json") && text) {
        try {
            const env = JSON.parse(text) as ErrorEnvelope;
            throw new Error(`${env.error.code}: ${env.error.message}`);
        } catch {
            // fallthrough
        }
    }
    throw new Error(`${res.status}: ${text || res.statusText}`);
}
