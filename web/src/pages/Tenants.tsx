import React, { useEffect, useState } from "react";
import DataTable, { Column } from "../components/DataTable";
import type { Tenant } from "../api/types";
import { createTenant, listTenants } from "../api/admin";

export default function Tenants() {
    const [rows, setRows] = useState<Tenant[]>([]);
    const [name, setName] = useState("");
    const [err, setErr] = useState("");

    async function refresh() {
        setErr("");
        try {
            const r = await listTenants();
            setRows(r.data ?? []);
        } catch (e: any) {
            setErr(String(e?.message ?? e));
        }
    }

    async function onCreate() {
        setErr("");
        try {
            if (!name.trim()) {
                setErr("name is empty");
                return;
            }
            await createTenant(name.trim());
            setName("");
            await refresh();
        } catch (e: any) {
            setErr(String(e?.message ?? e));
        }
    }

    useEffect(() => {
        void refresh();
    }, []);

    const cols: Column<Tenant>[] = [
        { key: "id", title: "ID", render: (r) => r.id },
        { key: "name", title: "Name", render: (r) => r.name },
        { key: "status", title: "Status", render: (r) => r.status ?? "-" }
    ];

    return (
        <div className="card">
            <h2>Tenants</h2>

            <div className="row">
                <input className="input" value={name} onChange={(e) => setName(e.target.value)} placeholder="tenant name" />
                <button className="btn" onClick={onCreate}>
                    Create
                </button>
                <button className="btn btn-secondary" onClick={refresh}>
                    Refresh
                </button>
            </div>

            {err ? <div className="error">Error: {err}</div> : null}

            <DataTable rows={rows} columns={cols} emptyText="No tenants" />
        </div>
    );
}
