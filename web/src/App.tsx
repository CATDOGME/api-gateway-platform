import React from "react";
import { Navigate, Route, Routes } from "react-router-dom";
import Layout from "./components/Layout";
import Dashboard from "./pages/Dashboard";
import Tenants from "./pages/Tenants";
import Keys from "./pages/Keys";
import RoutesPage from "./pages/Routes";
import Policies from "./pages/Policies";
import Audit from "./pages/Audit";

export default function App() {
    return (
        <Layout>
            <Routes>
                <Route path="/" element={<Dashboard />} />
                <Route path="/tenants" element={<Tenants />} />
                <Route path="/keys" element={<Keys />} />
                <Route path="/routes" element={<RoutesPage />} />
                <Route path="/policies" element={<Policies />} />
                <Route path="/audit" element={<Audit />} />
                <Route path="*" element={<Navigate to="/" replace />} />
            </Routes>
        </Layout>
    );
}
