import React, { useEffect, useState } from "react";
import DataTable, { Column } from "../components/DataTable";
import type { ApiKey } from "../api/types";
import { createKey, listKeys } from "../api/admin";

export default function Keys() {
    const [rows, setRows] = useState<ApiKey[]>([]);
    const [tenantId, setTenantId] = useState<string>("");
    const [err, setErr] = useState("");

    async function refresh() {
        setErr("");
        try {
            const r = await listKeys();
            setRows(r.data ?? []);
        } catch (e: any) {
            setErr(String(e?.message ?? e));
        }
    }

    async function onCreate() {
        setErr("");
        const tid = Number(tenantId);
        if (!Number.isFinite(tid) || tid <= 0) {
            setErr("tenantId invalid");
            return;
        }
        try {
            await createKey(tid);
            setTenantId("");
            await refresh();
        } catch (e: any) {
            setErr(String(e?.message ?? e));
        }
    }

    useEffect(() => {
        void refresh();
    }, []);

    const cols: Column<ApiKey>[] = [
        { key: "id", title: "ID", render: (r) => r.id },
        { key: "tenantId", title: "TenantID", render: (r) => r.tenantId },
        { key: "key", title: "Key", render: (r) => r.key },
        { key: "enabled", title: "Enabled", render: (r) => String(r.enabled) },
        { key: "qps", title: "QPS", render: (r) => r.qps ?? "-" },
        { key: "burst", title: "Burst", render: (r) => r.burst ?? "-" },
        { key: "daily", title: "DailyQuota", render: (r) => r.dailyQuota ?? "-" }
    ];

    return (
        <div className="card">
            <h2>API Keys</h2>

            <div className="row">
                <input
                    className="input"
                    value={tenantId}
                    onChange={(e) => setTenantId(e.target.value)}
                    placeholder="tenantId"
                />
                <button className="btn" onClick={onCreate}>
                    Create Key
                </button>
                <button className="btn btn-secondary" onClick={refresh}>
                    Refresh
                </button>
            </div>

            {err ? <div className="error">Error: {err}</div> : null}
            <DataTable rows={rows} columns={cols} emptyText="No keys" />
        </div>
    );
}
