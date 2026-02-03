import React, { useEffect, useState } from "react";
import { getPolicyMeta } from "../api/admin";

export default function Dashboard() {
    const [meta, setMeta] = useState<string>("(loading)");
    const [err, setErr] = useState<string>("");

    useEffect(() => {
        let cancelled = false;
        getPolicyMeta()
            .then((r) => {
                if (cancelled) return;
                setMeta(`${r.data.version}`);
            })
            .catch((e: any) => {
                if (cancelled) return;
                setErr(String(e?.message ?? e));
                setMeta("(unavailable)");
            });
        return () => {
            cancelled = true;
        };
    }, []);

    return (
        <div className="card">
            <h2>Dashboard</h2>
            <div className="kv">
                <div className="k">Policy version</div>
                <div className="v">{meta}</div>
            </div>
            {err ? <div className="error">Error: {err}</div> : null}
            <div className="muted">
                后端 admin 接口未实现时，这里会显示 unavailable；实现后直接对齐 /api/v1/policy/meta。
            </div>
        </div>
    );
}
