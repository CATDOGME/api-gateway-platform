import React from "react";
import Sidebar from "./Sidebar";
import Topbar from "./Topbar";

export default function Layout({ children }: { children: React.ReactNode }) {
    return (
        <div className="app-shell">
            <Sidebar />
            <div className="app-main">
                <Topbar />
                <div className="app-content">{children}</div>
            </div>
        </div>
    );
}
