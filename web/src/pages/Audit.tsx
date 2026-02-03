import React, { useEffect, useState } from "react";
import DataTable, { Column } from "../components/DataTable";
import type { AuditEvent } from "../api/types";
import { queryAudit } from "../api/admin";

export default function Audit() {
    const [rows, setRows] = useState<AuditEvent[]>([]);
    const [err, setErr] = useState("");

    async function refresh() {
        setErr("");
        try {
            const r = await queryAudit(50);
            setRows(r.data ?? []);
        } catch (e: any) {
            setErr(String(e?.message ?? e));
        }
    }

    useEffect(() => {
        void refresh();
    }, []);

    const cols: Column<AuditEvent>[] = [
        { key: "ts", title: "tsMs", render: (r) => r.tsMs },
        { key: "rid", title: "requestId", render: (r) => r.requestId ?? "-" },
        { key: "m", title: "method", render: (r) => r.method },
        { key: "p", title: "path", render: (r) => r.path },
        { key: "s", title: "status", render: (r) => r.status },
        { key: "u", title: "upstream", render: (r) => r.upstream ?? "-" },
        { key: "l", title: "latencyMs", render: (r) => r.latencyMs ?? "-" }
    ];

    return (
        <div className="card">
            <h2>Audit</h2>

            <div className="row">
                <button className="btn btn-secondary" onClick={refresh}>
                    Refresh
                </button>
            </div>

            {err ? <div className="error">Error: {err}</div> : null}
            <DataTable rows={rows} columns={cols} emptyText="No audit events" />
        </div>
    );
}
