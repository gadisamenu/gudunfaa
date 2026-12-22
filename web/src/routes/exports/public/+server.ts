import { error } from '@sveltejs/kit';
import { apiRaw } from '#lib/server/api.ts';
import type { RequestHandler } from './$types';

// The latest open (public) export, F25.
export const GET: RequestHandler = async () => {
	const res = await apiRaw('/exports/public', null);
	if (res.status === 404) error(404, 'No open export yet');
	if (!res.ok) error(502, 'Export unavailable');
	const headers = new Headers();
	for (const h of ['content-type', 'content-length', 'content-disposition', 'cache-control', 'last-modified', 'etag']) {
		const v = res.headers.get(h);
		if (v) headers.set(h, v);
	}
	return new Response(res.body, { status: 200, headers });
};
