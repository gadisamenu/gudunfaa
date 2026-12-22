import { error } from '@sveltejs/kit';
import { apiRaw } from '#lib/server/api.ts';
import { requireUser } from '#lib/server/guard.ts';
import type { RequestHandler } from './$types';

// Admin download of a backup or export, streamed through with the session.
export const GET: RequestHandler = async ({ params, locals, url }) => {
	requireUser(locals, url, 'admin');
	if (!/^[0-9a-f-]{36}$/i.test(params.id)) error(404, 'Not found');
	const res = await apiRaw(`/admin/exports/${params.id}/download`, locals.token);
	if (!res.ok) error(res.status === 404 ? 404 : 502, 'Not available');
	const headers = new Headers({ 'cache-control': 'private, no-store' });
	for (const h of ['content-type', 'content-length', 'content-disposition']) {
		const v = res.headers.get(h);
		if (v) headers.set(h, v);
	}
	return new Response(res.body, { headers });
};
