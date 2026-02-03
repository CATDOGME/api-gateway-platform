import React from "react";
import { NavLink } from "react-router-dom";

const links = [
    { to: "/", label: "Dashboard" },
    { to: "/tenants", label: "Tenants" },
    { to: "/keys", label: "API Keys" },
    { to: "/routes", label: "Routes" },
    { to: "/policies", label: "Policies" },
    { to: "/audit", label: "Audit" }
];

export default function Sidebar() {
    return (
        <aside className="sidebar">
            <div className="sidebar-title">Gateway Platform</div>
            <nav className="sidebar-nav">
                {links.map((l) => (
                    <NavLink
                        key={l.to}
                        to={l.to}
                        className={({ isActive }) => (isActive ? "nav-link active" : "nav-link")}
                    >
                        {l.label}
                    </NavLink>
                ))}
            </nav>
            <div className="sidebar-footer">
                <div className="muted">v0.1</div>
            </div>
        </aside>
    );
}
