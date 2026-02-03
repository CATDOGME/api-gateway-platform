import React from "react";

export type Column<T> = {
    key: string;
    title: string;
    render: (row: T) => React.ReactNode;
};

export default function DataTable<T>({
                                         rows,
                                         columns,
                                         emptyText
                                     }: {
    rows: T[];
    columns: Column<T>[];
    emptyText?: string;
}) {
    return (
        <div className="table-wrap">
            <table className="table">
                <thead>
                <tr>
                    {columns.map((c) => (
                        <th key={c.key}>{c.title}</th>
                    ))}
                </tr>
                </thead>
                <tbody>
                {rows.length === 0 ? (
                    <tr>
                        <td colSpan={columns.length} className="muted">
                            {emptyText ?? "No data"}
                        </td>
                    </tr>
                ) : (
                    rows.map((r, i) => (
                        <tr key={i}>
                            {columns.map((c) => (
                                <td key={c.key}>{c.render(r)}</td>
                            ))}
                        </tr>
                    ))
                )}
                </tbody>
            </table>
        </div>
    );
}
