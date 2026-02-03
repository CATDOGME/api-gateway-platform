import React, { useEffect, useState } from "react";
import DataTable, { Column } from "../components/DataTable";
import type { RouteRule } from "../api/types";
import { listRoutes, upsertRoute } from "../api/admin";

export default function RoutesPage() {
    const [rows, setRows] = useState<RouteRule[]>([]);
    const [err, setErr] = useState("");

    const [tenantId, setTenantId] = useState("1");
    const [routeId, setRouteId] = useState("r-demo");
    const [matchType, setMatchType] = useState<RouteRule["matchType"]>("prefix");
    const [matchValue, setMatchValue] = useState("/");
    const [upstreamUrl, setUpstreamUrl] = useState("http://127.0.0.1:18080");

    async function refresh() {
        setErr("");
        try {
            const r = await listRoutes();
            setRows(r.data ?? []);
        } catch (e: any) {
            setErr(String(e?.message ?? e));
        }
    }

    async function onUpsert() {
        setErr("");
        try {
            await upsertRoute({
                tenantId: Number(tenantId),
                routeId,
                matchType,
                matchValue,
                upstreams: [{ id: "u-1", url: upstreamUrl }]
            });
            await refresh();
        } catch (e: any) {
            setErr(String(e?.message ?? e));
        }
    }

    useEffect(() => {
        void refresh();
    }, []);

    const cols: Column<RouteRule>[] = [
        { key: "id", title: "ID", render: (r) => r.id },
        { key: "tenantId", title: "TenantID", render: (r) => r.tenantId },
        { key: "routeId", title: "RouteID", render: (r) => r.routeId },
        { key: "match", title: "Match", render: (r) => `${r.matchType}:${r.matchValue}` },
        { key: "upstreams", title: "Upstreams", render: (r) => r.upstreams?.map((u) => u.url).join(", ") ?? "-" }
    ];

    return (
        <div className="card">
            <h2>Routes</h2>

            <div className="grid">
                <label className="field">
                    <span className="muted">tenantId</span>
                    <input className="input" value={tenantId} onChange={(e) => setTenantId(e.target.value)} />
                </label>

                <label className="field">
                    <span className="muted">routeId</span>
                    <input className="input" value={routeId} onChange={(e) => setRouteId(e.target.value)} />
                </label>

                <label className="field">
                    <span className="muted">matchType</span>
                    <select className="input" value={matchType} onChange={(e) => setMatchType(e.target.value as any)}>
                        <option value="prefix">prefix</option>
                        <option value="exact">exact</option>
                        <option value="regexp">regexp</option>
                    </select>
                </label>

                <label className="field">
                    <span className="muted">matchValue</span>
                    <input className="input" value={matchValue} onChange={(e) => setMatchValue(e.target.value)} />
                </label>

                <label className="field">
                    <span className="muted">upstreamUrl</span>
                    <input className="input" value={upstreamUrl} onChange={(e) => setUpstreamUrl(e.target.value)} />
                </label>

                <div className="row">
                    <button className="btn" onClick={onUpsert}>
                        Upsert
                    </button>
                    <button className="btn btn-secondary" onClick={refresh}>
                        Refresh
                    </button>
                </div>
            </div>

            {err ? <div className="error">Error: {err}</div> : null}
            <DataTable rows={rows} columns={cols} emptyText="No routes" />
        </div>
    );
}
