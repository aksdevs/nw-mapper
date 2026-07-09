import React, { useState } from 'react';
import { FaCode, FaProjectDiagram, FaSearch, FaTable } from 'react-icons/fa';
import Diagram from '../components/Diagram';
import ResultsTable from '../components/ResultsTable';
import apiClient from '../services/api';
import { AnalysisResults, ApiError, ProgressUpdate } from '../types';
import './Analyzer.css';

const getErrorMessage = (err: unknown, fallback: string): string => {
    if (err instanceof Error) {
        return err.message;
    }
    if (err && typeof err === 'object' && 'message' in err) {
        return String((err as ApiError).message);
    }
    return fallback;
};

const Analyzer: React.FC = () => {
    const [url, setUrl] = useState('github.com');
    const [jobId, setJobId] = useState<string | null>(null);
    const [loading, setLoading] = useState(false);
    const [results, setResults] = useState<AnalysisResults | null>(null);
    const [progress, setProgress] = useState<ProgressUpdate | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [activeTab, setActiveTab] = useState<'diagram' | 'table' | 'raw'>('diagram');

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        setError(null);
        setLoading(true);
        setJobId(null);
        setResults(null);
        setProgress(null);

        try {
            const response = await apiClient.analyze(url);
            setJobId(response.jobId);

            let ws: WebSocket | null = null;
            ws = apiClient.subscribeToProgress(
                response.jobId,
                (update: ProgressUpdate) => {
                    setProgress(update);
                    if (update.status === 'complete' || update.status === 'completed' || update.status === 'error') {
                        ws?.close();
                        fetchResults(response.jobId);
                    }
                },
                (err: Error) => {
                    setError(`Progress error: ${err.message}`);
                    setLoading(false);
                }
            );
        } catch (err) {
            setError(getErrorMessage(err, 'Unknown error'));
            setLoading(false);
        }
    };

    const fetchResults = async (id: string) => {
        try {
            const res = await apiClient.getResults(id);
            setResults(res);
            setLoading(false);
        } catch (err) {
            setError(getErrorMessage(err, 'Failed to fetch results'));
            setLoading(false);
        }
    };

    return (
        <div className="analyzer-container">
            <div className="analyzer-input-section">
                <form onSubmit={handleSubmit} className="analyzer-form">
                    <div className="form-group">
                        <label htmlFor="url-input">Target URL or IP Address</label>
                        <input
                            id="url-input"
                            type="text"
                            value={url}
                            onChange={(e) => setUrl(e.target.value)}
                            placeholder="e.g., github.com, google.com, 1.1.1.1"
                            disabled={loading}
                            className="url-input"
                        />
                    </div>
                    <button
                        type="submit"
                        disabled={loading || !url}
                        className="submit-button"
                    >
                        <><FaSearch aria-hidden="true" />{loading ? 'Analyzing...' : 'Analyze'}</>
                    </button>
                </form>

                {jobId && (
                    <div className="progress-info">
                        <p>Job: <strong>{jobId}</strong></p>
                    </div>
                )}

                {progress && (
                    <div className="progress-info">
                        <p>Status: <strong>{progress.status}</strong></p>
                        {progress.elapsed > 0 && (
                            <p>Elapsed: <strong>{progress.elapsed.toFixed(2)}</strong>s</p>
                        )}
                    </div>
                )}

                {error && (
                    <div className="error-message">
                        <strong>Error:</strong> {error}
                    </div>
                )}
            </div>

            {results && (
                <div className="results-section">
                    <div className="tabs">
                        <button
                            className={`tab ${activeTab === 'diagram' ? 'active' : ''}`}
                            onClick={() => setActiveTab('diagram')}
                        >
                            <FaProjectDiagram aria-hidden="true" />
                            Diagram
                        </button>
                        <button
                            className={`tab ${activeTab === 'table' ? 'active' : ''}`}
                            onClick={() => setActiveTab('table')}
                        >
                            <FaTable aria-hidden="true" />
                            Table
                        </button>
                        <button
                            className={`tab ${activeTab === 'raw' ? 'active' : ''}`}
                            onClick={() => setActiveTab('raw')}
                        >
                            <FaCode aria-hidden="true" />
                            Raw JSON
                        </button>
                    </div>

                    <div className="tab-content">
                        {activeTab === 'diagram' && <Diagram results={results} />}
                        {activeTab === 'table' && <ResultsTable results={results} />}
                        {activeTab === 'raw' && (
                            <pre className="raw-json">
                                {JSON.stringify(results, null, 2)}
                            </pre>
                        )}
                    </div>
                </div>
            )}

            {!loading && !results && (
                <div className="placeholder">
                    <p>Enter a target and run an analysis</p>
                    <p className="examples">
                        Examples: <code>github.com</code> <code>cloudflare.com</code> <code>1.1.1.1</code>
                    </p>
                </div>
            )}
        </div>
    );
};

export default Analyzer;