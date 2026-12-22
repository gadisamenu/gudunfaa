import { error } from '@sveltejs/kit';
import { apiRaw } from '#lib/server/api.ts';
import type { RequestHandler } from './$types';

// Streams a recording from the API so <audio> stays same-origin (CSP
// media-src 'self'). Range requests pass through, so players can seek.
const passHeaders = ['content-type', 'content-length', 'content-range', 'accept-ranges', 'cache-control', 'etag', 'last-modified'];

export const GET: RequestHandler = async ({ params, request, locals }) => {
	if (!/^[0-9a-f-]{36}$/i.test(params.id)) error(404, 'Not found');
	const fwd: Record<string, string> = {};
	for (const h of ['range', 'if-none-match', 'if-modified-since', 'if-range']) {
		const v = request.headers.get(h);
		if (v) fwd[h] = v;
	}
	const res = await apiRaw(`/media/${params.id}/audio`, locals.token, fwd);
	if (res.status === 404 || res.status === 403) error(404, 'Not found');
	if (!res.ok && res.status !== 304 && res.status !== 416) error(502, 'Recording unavailable');
	const headers = new Headers();
	for (const h of passHeaders) {
		const v = res.headers.get(h);
		if (v) headers.set(h, v);
	}
	if (!headers.has('cache-control')) headers.set('cache-control', 'private, no-store');
	return new Response(res.body, { status: res.status, headers });
};
