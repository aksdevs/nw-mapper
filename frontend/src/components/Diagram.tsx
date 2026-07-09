import React, { useMemo } from 'react';
import { AnalysisResults, NetworkNode } from '../types';
import './Diagram.css';

interface DiagramProps {
    results: AnalysisResults;
}

const toArray = <T,>(value: T[] | null | undefined): T[] => Array.isArray(value) ? value : [];

interface LayerNode {
    id: string;
    title: string;
    detail: string;
    deviceType: string;
    vendor: string;
    confidence: number;
    confidenceMin?: number;
    confidenceMax?: number;
    redundancyStatus?: string;
    redundancyMode?: string;
    failurePoint?: boolean;
}

interface LayerGroup {
    id: 'L7' | 'L6' | 'L5' | 'L4' | 'L3' | 'L2' | 'L1';
    label: string;
    subtitle: string;
    nodes: LayerNode[];
}

const emptyValue = '-';

const Diagram: React.FC<DiagramProps> = ({ results }) => {
    const payload = results.results;
    const nodes = useMemo(() => toArray(payload?.nodes), [payload?.nodes]);
    const edges = useMemo(() => toArray(payload?.edges), [payload?.edges]);
    const layers = useMemo(() => buildLayerGroups(nodes), [nodes]);

    if (!payload) {
        return <div className="diagram-error">No results available</div>;
    }

    return (
        <div className="diagram-container">
            <div className="diagram-header">
                <h3>Network Topology</h3>
                <div className="diagram-summary">
                    <span>{nodes.length} devices</span>
                    <span>{edges.length} links</span>
                    {results.url && <span>{results.url}</span>}
                </div>
            </div>

            <div className="layer-map" aria-label="Layer 7 to Layer 1 network topology">
                {layers.map((layer, index) => (
                    <section key={layer.id} className={`layer-band layer-${layer.id.toLowerCase()}`}>
                        <div className="layer-label">
                            <strong>{layer.id}</strong>
                            <span>{layer.label}</span>
                            <small>{layer.subtitle}</small>
                        </div>
                        <div className="layer-nodes">
                            {layer.nodes.length > 0 ? (
                                layer.nodes.map((node) => (
                                    <article key={node.id} className={`topology-node node-${sanitizeClass(node.deviceType)} ${node.failurePoint ? 'node-failure' : ''}`}>
                                        <div className="node-title-row">
                                            <span className="node-title">{node.title}</span>
                                            <span className="node-type">{formatDeviceType(node.deviceType)}</span>
                                        </div>
                                        <div className="node-detail">{node.detail || emptyValue}</div>
                                        <div className="node-badges">
                                            {node.redundancyStatus && (
                                                <span className={`node-badge status-${sanitizeClass(node.redundancyStatus)}`}>
                                                    {formatDeviceType(node.redundancyStatus)}
                                                </span>
                                            )}
                                            {node.redundancyMode && (
                                                <span className={`node-badge redundancy-${sanitizeClass(node.redundancyMode)}`}>
                                                    {formatDeviceType(node.redundancyMode)}
                                                </span>
                                            )}
                                            {node.failurePoint && <span className="node-badge failure-point">Single point</span>}
                                        </div>
                                        <div className="node-meta">
                                            <span>{node.vendor || 'Unknown vendor'}</span>
                                            <span>{formatConfidence(node)}</span>
                                        </div>
                                    </article>
                                ))
                            ) : (
                                <div className="layer-empty">No {layer.label.toLowerCase()} data discovered</div>
                            )}
                        </div>
                        {index < layers.length - 1 && <div className="layer-connector" />}
                    </section>
                ))}
            </div>
        </div>
    );
};

function buildLayerGroups(nodes: NetworkNode[]): LayerGroup[] {
    return [
        {
            id: 'L7',
            label: 'Application / DNS',
            subtitle: 'DNS names, application-facing services, CDNs',
            nodes: nodes
                .filter((node) => hasLayer(node, 'L7') || (node.hostnames?.length || 0) > 0)
                .map((node) => makeLayerNode('l7', node, firstValue(node.hostnames) || node.label, [firstIP(node), formatPorts(node.ports)].filter(Boolean).join(' | '))),
        },
        {
            id: 'L6',
            label: 'Presentation / TLS',
            subtitle: 'TLS, certificates, encoding and presentation metadata when collected',
            nodes: nodes
                .filter((node) => hasLayer(node, 'L6'))
                .map((node) => makeLayerNode('l6', node, firstValue(node.hostnames) || firstIP(node), 'Presentation metadata')),
        },
        {
            id: 'L5',
            label: 'Session',
            subtitle: 'Session-level observations when available',
            nodes: nodes
                .filter((node) => hasLayer(node, 'L5'))
                .map((node) => makeLayerNode('l5', node, firstIP(node) || node.label, 'Session metadata')),
        },
        {
            id: 'L4',
            label: 'Transport / Ports',
            subtitle: 'Open TCP services and listening endpoints',
            nodes: nodes
                .filter((node) => (node.ports?.length || 0) > 0 || hasLayer(node, 'L4'))
                .map((node) => makeLayerNode('l4', node, firstIP(node) || node.label, formatPorts(node.ports) || 'No open ports reported', serviceDeviceType(node))),
        },
        {
            id: 'L3',
            label: 'Network / Routing',
            subtitle: 'Routers, edge routers, servers, load balancers',
            nodes: nodes
                .filter((node) => hasLayer(node, 'L3') || ['router', 'edge_router', 'load_balancer', 'server'].includes(node.type))
                .map((node) => makeLayerNode('l3', node, firstIP(node) || node.label, firstValue(node.hostnames) || formatHop(node))),
        },
        {
            id: 'L2',
            label: 'Data Link / Vendor',
            subtitle: 'MAC address, OUI, NIC and vendor identity when available',
            nodes: nodes
                .filter((node) => hasLayer(node, 'L2') || Boolean(node.mac_address || node.vendor_oui || node.vendor))
                .map((node) => makeLayerNode('l2', node, node.mac_address || node.vendor_oui || firstIP(node) || node.label, [node.vendor_oui, firstIP(node)].filter(Boolean).join(' | '), node.mac_address ? 'nic' : node.type)),
        },
        {
            id: 'L1',
            label: 'Physical',
            subtitle: 'Local physical interfaces, media-facing NICs and access links',
            nodes: nodes
                .filter((node) => hasLayer(node, 'L1') || node.metadata?.role === 'local_physical_interface')
                .map((node) => makeLayerNode('l1', node, node.label || node.mac_address || node.id, [node.mac_address, formatMTU(node)].filter(Boolean).join(' | '), 'physical interface')),
        },
    ];
}

function makeLayerNode(prefix: string, node: NetworkNode, title: string, detail: string, deviceType?: string): LayerNode {
    return {
        id: `${prefix}-${node.id}`,
        title: title || node.label,
        detail,
        deviceType: deviceType || node.type,
        vendor: node.vendor || vendorFromMetadata(node),
        confidence: node.confidence,
        confidenceMin: node.confidence_min,
        confidenceMax: node.confidence_max,
        redundancyStatus: node.redundancy_status,
        redundancyMode: node.redundancy_mode,
        failurePoint: node.failure_point,
    };
}

function hasLayer(node: NetworkNode, layer: string): boolean {
    return Boolean(node.layers && node.layers[layer]);
}

function firstIP(node: NetworkNode): string {
    return firstValue(node.ipv4) || firstValue(node.ipv6) || '';
}

function firstValue(values?: string[]): string {
    return values?.find(Boolean) || '';
}

function formatPorts(ports?: number[]): string {
    if (!ports || ports.length === 0) {
        return '';
    }
    return `Ports ${ports.join(', ')}`;
}

function formatHop(node: NetworkNode): string {
    const hop = node.metadata?.hop;
    return hop ? `Hop ${hop}` : emptyValue;
}

function formatMTU(node: NetworkNode): string {
    const mtu = node.metadata?.mtu;
    return typeof mtu === 'number' ? `MTU ${mtu}` : '';
}

function serviceDeviceType(node: NetworkNode): string {
    if (node.type === 'load_balancer') {
        return 'load_balancer';
    }
    return 'server';
}

function vendorFromMetadata(node: NetworkNode): string {
    const organization = node.metadata?.organization;
    return typeof organization === 'string' ? organization : '';
}

function formatDeviceType(type: string): string {
    return type.replace(/_/g, ' ');
}

function formatConfidence(node: LayerNode): string {
    if (typeof node.confidenceMin === 'number' && typeof node.confidenceMax === 'number') {
        return `${Math.round(node.confidence * 100)}% (${Math.round(node.confidenceMin * 100)}-${Math.round(node.confidenceMax * 100)}%)`;
    }
    return `${Math.round(node.confidence * 100)}%`;
}

function sanitizeClass(value: string): string {
    return value.replace(/[^a-z0-9_-]/gi, '-').toLowerCase();
}

export default Diagram;
