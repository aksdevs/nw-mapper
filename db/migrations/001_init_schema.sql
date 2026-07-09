-- Network Mapper Database Schema
-- Initial setup for network analysis results

-- Create extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "citext";

-- Analysis Sessions table
CREATE TABLE IF NOT EXISTS analysis_sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    target_url CITEXT NOT NULL,
    hostname CITEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending, running, completed, failed
    started_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE,
    duration_seconds NUMERIC(10, 2),
    error_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_analysis_sessions_status ON analysis_sessions(status);
CREATE INDEX idx_analysis_sessions_created_at ON analysis_sessions(created_at DESC);

-- Network Nodes table
CREATE TABLE IF NOT EXISTS network_nodes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    analysis_id UUID NOT NULL REFERENCES analysis_sessions(id) ON DELETE CASCADE,
    node_id VARCHAR(255) NOT NULL,
    label VARCHAR(255),
    type VARCHAR(50) NOT NULL, -- server, router, firewall, etc.
    ipv4 INET[] DEFAULT '{}',
    ipv6 inet[] DEFAULT '{}',
    ports INT[] DEFAULT '{}',
    hostnames TEXT[] DEFAULT '{}',
    vendor VARCHAR(255),
    device_type VARCHAR(100),
    os_info VARCHAR(255),
    confidence NUMERIC(3, 2) NOT NULL DEFAULT 0.0,
    sources TEXT[] DEFAULT '{}',
    metadata JSONB DEFAULT '{}',
    discovered_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(analysis_id, node_id)
);

CREATE INDEX idx_network_nodes_analysis_id ON network_nodes(analysis_id);
CREATE INDEX idx_network_nodes_ipv4 ON network_nodes USING GIN(ipv4);
CREATE INDEX idx_network_nodes_ipv6 ON network_nodes USING GIN(ipv6);
CREATE INDEX idx_network_nodes_vendor ON network_nodes(vendor);

-- Network Edges table (connections between nodes)
CREATE TABLE IF NOT EXISTS network_edges (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    analysis_id UUID NOT NULL REFERENCES analysis_sessions(id) ON DELETE CASCADE,
    source_id VARCHAR(255) NOT NULL,
    target_id VARCHAR(255) NOT NULL,
    edge_type VARCHAR(50) NOT NULL DEFAULT 'routing', -- routing, http, dns, etc.
    latency_ms NUMERIC(10, 2),
    hops INT,
    confidence NUMERIC(3, 2) NOT NULL DEFAULT 0.0,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(analysis_id, source_id, target_id)
);

CREATE INDEX idx_network_edges_analysis_id ON network_edges(analysis_id);
CREATE INDEX idx_network_edges_source ON network_edges(source_id);
CREATE INDEX idx_network_edges_target ON network_edges(target_id);

-- Confidence Information per Layer
CREATE TABLE IF NOT EXISTS confidence_info (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    node_id UUID NOT NULL REFERENCES network_nodes(id) ON DELETE CASCADE,
    layer VARCHAR(10) NOT NULL, -- L1, L2, L3, L4, L5, L6, L7
    score NUMERIC(3, 2) NOT NULL,
    methods TEXT[] DEFAULT '{}',
    freshness NUMERIC(3, 2),
    source_trust NUMERIC(3, 2),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(node_id, layer)
);

CREATE INDEX idx_confidence_info_node_id ON confidence_info(node_id);
CREATE INDEX idx_confidence_info_layer ON confidence_info(layer);

-- IP Geolocation Cache
CREATE TABLE IF NOT EXISTS ip_geolocation_cache (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    ip_address INET NOT NULL UNIQUE,
    country_code VARCHAR(2),
    country VARCHAR(100),
    region VARCHAR(100),
    city VARCHAR(100),
    latitude NUMERIC(8, 5),
    longitude NUMERIC(8, 5),
    asn VARCHAR(20),
    organization VARCHAR(255),
    isp VARCHAR(255),
    threat_level INT DEFAULT 0,
    cached_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW() + INTERVAL '90 days'
);

CREATE INDEX idx_ip_geolocation_cache_ip ON ip_geolocation_cache(ip_address);
CREATE INDEX idx_ip_geolocation_cache_expires_at ON ip_geolocation_cache(expires_at);

-- WHOIS Cache
CREATE TABLE IF NOT EXISTS whois_cache (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    query_string VARCHAR(255) NOT NULL UNIQUE,
    query_type VARCHAR(20) NOT NULL, -- ip, domain, asn
    organization VARCHAR(255),
    asn VARCHAR(20),
    country VARCHAR(100),
    ip_range CIDR,
    raw_data TEXT,
    cached_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW() + INTERVAL '30 days'
);

CREATE INDEX idx_whois_cache_query ON whois_cache(query_string);
CREATE INDEX idx_whois_cache_expires_at ON whois_cache(expires_at);

-- Vendor Database
CREATE TABLE IF NOT EXISTS vendor_signatures (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    vendor_name VARCHAR(255) NOT NULL,
    signature_type VARCHAR(50) NOT NULL, -- mac_oui, tls_cert, http_header, ttl, banner
    signature_value VARCHAR(500) NOT NULL,
    confidence NUMERIC(3, 2) NOT NULL DEFAULT 0.8,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(signature_type, signature_value)
);

CREATE INDEX idx_vendor_signatures_type ON vendor_signatures(signature_type);
CREATE INDEX idx_vendor_signatures_vendor ON vendor_signatures(vendor_name);

-- Analysis Results Summary (denormalized for fast retrieval)
CREATE TABLE IF NOT EXISTS analysis_results (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    analysis_id UUID NOT NULL UNIQUE REFERENCES analysis_sessions(id) ON DELETE CASCADE,
    total_nodes INT DEFAULT 0,
    total_edges INT DEFAULT 0,
    total_ips INT DEFAULT 0,
    unique_vendors INT DEFAULT 0,
    avg_confidence NUMERIC(3, 2),
    dns_results TEXT[] DEFAULT '{}',
    probe_results JSONB DEFAULT '{}',
    result_json JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_analysis_results_analysis_id ON analysis_results(analysis_id);
