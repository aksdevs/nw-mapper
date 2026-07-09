/**
 * Type definitions for Network Mapper
 */

export interface AnalysisRequest {
    url: string;
}

export interface AnalysisResponse {
    jobId: string;
    status: string;
    progressUrl: string;
    resultsUrl: string;
}

export interface AnalysisResults {
    jobId: string;
    status: 'pending' | 'analyzing' | 'completed' | 'error';
    url: string;
    startTime: string;
    endTime?: string;
    duration?: number;
    results?: AnalysisResultPayload;
    error?: string;
}

export interface AnalysisResultPayload {
    nodes: NetworkNode[];
    edges: NetworkEdge[];
    table: TableRow[];
    metadata?: Record<string, any>;
    start_time: string;
    end_time: string;
    duration_seconds: number;
}

export interface NetworkNode {
    id: string;
    label: string;
    type: 'domain' | 'server' | 'load_balancer' | 'router' | 'edge_router' | 'switch' | 'cdn' | 'hop' | 'isp' | 'nic' | 'physical_interface' | 'unknown';
    ipv4?: string[];
    ipv6?: string[];
    ports?: number[];
    hostnames?: string[];
    vendor?: string;
    vendor_oui?: string;
    mac_address?: string;
    layers: {
        [key: string]: ConfidenceInfo;
    };
    confidence: number;
    confidence_min: number;
    confidence_max: number;
    redundancy_status?: string;
    redundancy_mode?: string;
    redundancy_group?: string;
    failure_point?: boolean;
    sources: string[];
    metadata?: Record<string, any>;
}

export interface NetworkEdge {
    source: string;
    target: string;
    type: string;
    latency_ms?: number;
    hops?: number;
    confidence: number;
}

export interface TableRow {
    id: string;
    ipv4?: string;
    ipv6?: string;
    port?: number;
    dns_name?: string;
    device_type: string;
    vendor: string;
    mac_address?: string;
    vendor_oui?: string;
    layers: string;
    confidence: number;
    confidence_min: number;
    confidence_max: number;
    redundancy_status?: string;
    redundancy_mode?: string;
    redundancy_group?: string;
    failure_point?: boolean;
    sources: string[];
}

export interface ConfidenceInfo {
    score: number;
    methods: string[];
    freshness: number;
    source_trust: number;
}

export interface ProgressUpdate {
    jobId: string;
    status: string;
    elapsed: number;
    timestamp?: number;
}

export interface ApiError {
    message: string;
    code?: string;
}