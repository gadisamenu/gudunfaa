import { API_URL } from '$app/env/private';

export class ApiError extends Error {
	constructor(
		public status: number,
		public code: string,
		message: string,
		public details?: Record<string, unknown>
	) {
		super(message);
	}
}

interface CallOptions {
	method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
	body?: unknown;
	token?: string | null;
	clientAddress?: string;
}

/** Calls the Go API from the web server. Throws ApiError on non-2xx responses. */
export async function api<T>(path: string, opts: CallOptions = {}): Promise<T> {
	const headers: Record<string, string> = { Accept: 'application/json' };
	if (opts.body !== undefined) headers['Content-Type'] = 'application/json';
	if (opts.token) headers['Authorization'] = `Bearer ${opts.token}`;
	// Lets the API rate-limit per visitor rather than per web server.
	if (opts.clientAddress) headers['X-Forwarded-For'] = opts.clientAddress;

	const res = await fetch(`${API_URL}/api/v1${path}`, {
		method: opts.method ?? 'GET',
		headers,
		body: opts.body === undefined ? undefined : JSON.stringify(opts.body),
		signal: AbortSignal.timeout(10_000)
	});

	if (res.status === 204) return undefined as T;
	const data = await res.json().catch(() => ({}));
	if (!res.ok) {
		const err = data?.error ?? {};
		throw new ApiError(res.status, err.code ?? 'internal', err.message ?? res.statusText, err.details);
	}
	return data as T;
}

/** Sends a file to the API as multipart form data (F3 recordings). */
export async function apiUpload<T>(path: string, form: FormData, token: string | null, clientAddress?: string): Promise<T> {
	const headers: Record<string, string> = { Accept: 'application/json' };
	if (token) headers['Authorization'] = `Bearer ${token}`;
	if (clientAddress) headers['X-Forwarded-For'] = clientAddress;
	const res = await fetch(`${API_URL}/api/v1${path}`, {
		method: 'POST',
		headers,
		body: form,
		signal: AbortSignal.timeout(15 * 60_000)
	});
	const data = await res.json().catch(() => ({}));
	if (!res.ok) {
		const err = data?.error ?? {};
		throw new ApiError(res.status, err.code ?? 'internal', err.message ?? res.statusText, err.details);
	}
	return data as T;
}

/** Fetches a raw API response (files, audio) for streaming to the browser. */
export function apiRaw(path: string, token: string | null, headers: Record<string, string> = {}): Promise<Response> {
	if (token) headers['Authorization'] = `Bearer ${token}`;
	return fetch(`${API_URL}/api/v1${path}`, { headers, signal: AbortSignal.timeout(30 * 60_000) });
}
