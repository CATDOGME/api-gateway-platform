import React, { useEffect, useState } from "react";
import { getPolicyMeta, publishPolicy } from "../api/admin";

export default function Policies() {
    const [meta, setMeta] = useState("(loading)");
    const [err, setErr] = useState("");

    async function refresh() {
        setErr("");
        try {
            const r = await getPolicyMeta();
            setMeta(r.data.version);
        } catch (e: any) {
            setErr(String(e?.message ?? e));
            setMeta("(unavailable)");
        }
    }

    async function onPublish() {
        setErr("");
        try {
            const r = await publishPolicy();
            setMeta(r.data.version);
            alert(`published: ${r.data.version}`);
        } catch (e: any) {
            setErr(String(e?.message ?? e));
        }
    }

    useEffect(() => {
        void refresh();
    }, []);

    return (
        <div className="card">
            <h2>Policies</h2>

            <div className="kv">
                <div className="k">Current version</div>
                <div className="v">{meta}</div>
            </div>

            <div className="row">
                <button className="btn" onClick={onPublish}>
                    Publish
                </button>
                <button className="btn btn-secondary" onClick={refresh}>
                    Refresh
                </button>
            </div>

            {err ? <div className="error">Error: {err}</div> : null}

            <div className="muted">
                后端实现 /api/v1/policy/publish 后，这里就是“策略发布入口”；网关通过 redis pubsub/stream 收到版本后热更新。
            </div>
        </div>
    );
}
