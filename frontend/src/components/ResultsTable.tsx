import React, { useMemo } from 'react';
import { AnalysisResults } from '../types';
import './ResultsTable.css';

interface ResultsTableProps {
    results: AnalysisResults;
}

const columns = [
    { key: 'device_type', label: 'Device Type' },
    { key: 'ipv4', label: 'IPv4' },
    { key: 'ipv6', label: 'IPv6' },
    { key: 'port', label: 'Port' },
    { key: 'mac_address', label: 'MAC Address' },
    { key: 'dns_name', label: 'DNS Name' },
    { key: 'vendor', label: 'Vendor' },
    { key: 'vendor_oui', label: 'OUI' },
    { key: 'layers', label: 'Layers' },
    { key: 'redundancy_status', label: 'Status' },
    { key: 'redundancy_mode', label: 'Redundancy' },
    { key: 'failure_point', label: 'Failure Point' },
    { key: 'confidence', label: 'Confidence' },
    { key: 'confidence_interval', label: 'Confidence Interval' },
];

const ResultsTable: React.FC<ResultsTableProps> = ({ results }) => {
    const [sortConfig, setSortConfig] = React.useState<{
        key: string;
        direction: 'asc' | 'desc';
    }>({ key: 'failure_point', direction: 'desc' });

    const sortedRows = useMemo(() => {
        if (!results.results?.table) return [];

        return [...results.results.table].sort((a, b) => {
            const aVal = sortConfig.key === 'confidence_interval' ? a.confidence_min : (a as any)[sortConfig.key];
            const bVal = sortConfig.key === 'confidence_interval' ? b.confidence_min : (b as any)[sortConfig.key];

            if (aVal === bVal) return 0;
            if (aVal === undefined || aVal === null || aVal === '') return 1;
            if (bVal === undefined || bVal === null || bVal === '') return -1;

            const comparison = aVal > bVal ? 1 : -1;
            return sortConfig.direction === 'asc' ? comparison : -comparison;
        });
    }, [results, sortConfig]);

    const handleSort = (key: string) => {
        setSortConfig((prev) => ({
            key,
            direction: prev.key === key && prev.direction === 'asc' ? 'desc' : 'asc',
        }));
    };

    const getConfidenceColor = (confidence: number): string => {
        if (confidence >= 0.9) return '#4caf50';
        if (confidence >= 0.7) return '#8bc34a';
        if (confidence >= 0.5) return '#ff9800';
        if (confidence >= 0.3) return '#ff6f00';
        return '#f44336';
    };

    const exportToCSV = () => {
        if (!results.results?.table) return;

        const headers = columns.map((column) => column.label);
        const rows = results.results.table.map((row) => [
            row.device_type,
            row.ipv4 || '',
            row.ipv6 || '',
            row.port || '',
            row.mac_address || '',
            row.dns_name || '',
            row.vendor || '',
            row.vendor_oui || '',
            row.layers || '',
            row.redundancy_status || '',
            row.redundancy_mode || '',
            row.failure_point ? 'yes' : 'no',
            (row.confidence * 100).toFixed(0) + '%',
            formatConfidenceInterval(row.confidence_min, row.confidence_max),
        ]);

        const csv = [headers, ...rows].map((r) => r.map(csvCell).join(',')).join('\n');
        const blob = new Blob([csv], { type: 'text/csv' });
        const downloadUrl = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = downloadUrl;
        a.download = `network-analysis-${new Date().toISOString()}.csv`;
        a.click();
        window.URL.revokeObjectURL(downloadUrl);
    };

    if (!results.results?.table || sortedRows.length === 0) {
        return <div className="table-error">No table data available</div>;
    }

    const emptyValue = '-';

    return (
        <div className="results-table-container">
            <div className="table-header">
                <h3>Analysis Results</h3>
                <button onClick={exportToCSV} className="export-button">
                    Export CSV
                </button>
            </div>

            <div className="table-wrapper">
                <table className="results-table">
                    <thead>
                        <tr>
                            {columns.map((column) => (
                                <th key={column.key} onClick={() => handleSort(column.key)}>
                                    {column.label} <span className="sort-icon">Sort</span>
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {sortedRows.map((row) => (
                            <tr key={row.id} className={row.failure_point ? 'failure-row' : ''}>
                                <td>
                                    <span className={`device-badge device-${sanitizeClass(row.device_type)}`}>
                                        {formatLabel(row.device_type)}
                                    </span>
                                </td>
                                <td><code>{row.ipv4 || emptyValue}</code></td>
                                <td><code>{row.ipv6 || emptyValue}</code></td>
                                <td>{row.port || emptyValue}</td>
                                <td><code>{row.mac_address || emptyValue}</code></td>
                                <td>{row.dns_name || emptyValue}</td>
                                <td>{row.vendor || 'Unknown'}</td>
                                <td><code>{row.vendor_oui || emptyValue}</code></td>
                                <td><code>{row.layers || emptyValue}</code></td>
                                <td>{row.redundancy_status ? <span className={`status-badge status-${sanitizeClass(row.redundancy_status)}`}>{formatLabel(row.redundancy_status)}</span> : emptyValue}</td>
                                <td>{row.redundancy_mode ? <span className={`redundancy-badge redundancy-${sanitizeClass(row.redundancy_mode)}`}>{formatLabel(row.redundancy_mode)}</span> : emptyValue}</td>
                                <td>{row.failure_point ? <span className="failure-badge">Single point</span> : <span className="ok-badge">Redundant</span>}</td>
                                <td>
                                    <div className="confidence-bar">
                                        <div
                                            className="confidence-fill"
                                            style={{
                                                width: `${row.confidence * 100}%`,
                                                backgroundColor: getConfidenceColor(row.confidence),
                                            }}
                                        />
                                        <span className="confidence-text">
                                            {(row.confidence * 100).toFixed(0)}%
                                        </span>
                                    </div>
                                </td>
                                <td><code>{formatConfidenceInterval(row.confidence_min, row.confidence_max)}</code></td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            <div className="table-footer">
                <p>Total: {sortedRows.length} entries{results.url ? ` | URL: ${results.url}` : ''}</p>
            </div>
        </div>
    );
};

function formatConfidenceInterval(min?: number, max?: number): string {
    if (typeof min !== 'number' || typeof max !== 'number') {
        return '-';
    }
    return `${Math.round(min * 100)}%-${Math.round(max * 100)}%`;
}

function formatLabel(value: string): string {
    return value.replace(/_/g, ' ');
}

function sanitizeClass(value: string): string {
    return value.replace(/[^a-z0-9_-]/gi, '-').toLowerCase();
}

function csvCell(value: string | number): string {
    const text = String(value);
    return /[",\n]/.test(text) ? `"${text.replace(/"/g, '""')}"` : text;
}

export default ResultsTable;