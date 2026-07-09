import axios, { AxiosInstance } from 'axios';
import {
    AnalysisRequest,
    AnalysisResultPayload,
    AnalysisResponse,
    AnalysisResults,
    ProgressUpdate,
    ApiError,
} from '../types';

/**
 * API client for Network Mapper backend
 */
class ApiClient {
    private client: AxiosInstance;
    private baseURL: string;

    constructor(baseURL: string = process.env.REACT_APP_API_URL || 'http://127.0.0.1:8080') {
        this.baseURL = baseURL;
        this.client = axios.create({
            baseURL: this.baseURL,
            timeout: 120000,
        });
    }

    /**
     * Check server health
     */
    async health(): Promise<{ status: string; time: string }> {
        try {
            const response = await this.client.get('/health');
            return response.data;
        } catch (error) {
            throw this.handleError(error);
        }
    }

    /**
     * Start a network analysis
     */
    async analyze(url: string): Promise<AnalysisResponse> {
        try {
            const response = await this.client.post<{
                analysis_id: string;
                status: string;
                progress_url: string;
                results_url: string;
            }>('/api/analyze', {
                url,
            } as AnalysisRequest);

            return {
                jobId: response.data.analysis_id,
                status: response.data.status,
                progressUrl: response.data.progress_url,
                resultsUrl: response.data.results_url,
            };
        } catch (error) {
            throw this.handleError(error);
        }
    }

    /**
     * Get analysis results
     */
    async getResults(jobId: string): Promise<AnalysisResults> {
        try {
            const response = await this.client.get<AnalysisResultPayload>(`/api/results/${jobId}`);
            const payload = response.data;
            const normalizedPayload: AnalysisResultPayload = {
                ...payload,
                nodes: Array.isArray(payload.nodes) ? payload.nodes : [],
                edges: Array.isArray(payload.edges) ? payload.edges : [],
                table: Array.isArray(payload.table) ? payload.table : [],
            };

            return {
                jobId,
                status: normalizedPayload.metadata?.error ? 'error' : 'completed',
                url: normalizedPayload.metadata?.target ?? '',
                startTime: normalizedPayload.start_time,
                endTime: normalizedPayload.end_time,
                duration: normalizedPayload.duration_seconds,
                results: normalizedPayload,
                error: normalizedPayload.metadata?.error,
            };
        } catch (error) {
            throw this.handleError(error);
        }
    }

    /**
     * Connect to WebSocket for real-time progress updates
     */
    subscribeToProgress(
        jobId: string,
        onUpdate: (update: ProgressUpdate) => void,
        onError: (error: Error) => void,
        onClose?: () => void
    ): WebSocket {
        const wsURL = this.baseURL
            .replace('http://', 'ws://')
            .replace('https://', 'wss://');

        const ws = new WebSocket(`${wsURL}/ws/progress/${jobId}`);

        ws.onmessage = async (event) => {
            const message = await this.readWebSocketMessage(event.data);
            if (!message) {
                return;
            }

            try {
                const data = JSON.parse(message);
                onUpdate({
                    jobId: data.analysis_id ?? jobId,
                    status: data.status ?? data.stage ?? 'analyzing',
                    elapsed: typeof data.duration === 'number' ? data.duration : 0,
                    timestamp: data.timestamp,
                });
            } catch (error) {
                console.warn('Ignoring non-JSON progress update:', message);
            }
        };

        ws.onerror = () => {
            onError(new Error('WebSocket error'));
        };

        ws.onclose = () => {
            if (onClose) {
                onClose();
            }
        };

        return ws;
    }

    /**
     * Error handling utility
     */
    private handleError(error: any): ApiError {
        if (axios.isAxiosError(error)) {
            return {
                message: this.extractErrorMessage(error.response?.data) || error.message || 'Unknown error',
                code: error.code,
            };
        }
        return {
            message: error instanceof Error ? error.message : 'Unknown error',
        };
    }

    private async readWebSocketMessage(data: unknown): Promise<string | undefined> {
        if (typeof data === 'string') {
            return data;
        }
        if (data instanceof Blob) {
            return data.text();
        }
        if (data instanceof ArrayBuffer) {
            return new TextDecoder().decode(data);
        }
        return undefined;
    }

    private extractErrorMessage(data: unknown): string | undefined {
        if (!data) {
            return undefined;
        }
        if (typeof data === 'string') {
            return data;
        }
        if (typeof data === 'object' && 'message' in data) {
            return String((data as { message?: unknown }).message);
        }
        return undefined;
    }
}

const apiClient = new ApiClient();

export default apiClient;