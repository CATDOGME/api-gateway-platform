import React, { useMemo, useState } from "react";

export default function Topbar() {
    const [tok, setTok] = useState<string>(() => localStorage.getItem("ADMIN_TOKEN") ?? "");
    const masked = useMemo(() => {
        if (!tok) return "";
        if (tok.length <= 8) return tok;
        return `${tok.slice(0, 4)}…${tok.slice(-4)}`;
    }, [tok]);

    function save() {
        if (tok) localStorage.setItem("ADMIN_TOKEN", tok);
        else localStorage.removeItem("ADMIN_TOKEN");
        alert("Saved.");
    }

    return (
        <header className="topbar">
            <div className="topbar-left">
                <div className="badge">Admin Console</div>
            </div>

            <div className="topbar-right">
                <input
                    className="input"
                    placeholder="ADMIN_TOKEN (Bearer)"
                    value={tok}
                    onChange={(e) => setTok(e.target.value)}
                />
                <button className="btn" onClick={save}>
                    Save
                </button>
                <div className="muted">{masked ? `Token: ${masked}` : "Token: (empty)"}</div>
            </div>
        </header>
    );
}
