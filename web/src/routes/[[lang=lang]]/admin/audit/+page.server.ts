import { api } from '#lib/server/api.ts';
import { requireUser } from '#lib/server/guard.ts';
import type { AuditEntry } from '#lib/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url }) => {
	requireUser(locals, url, 'admin');
	const action = url.searchParams.get('action') ?? '';
	const cursor = url.searchParams.get('cursor') ?? '';
	const res = await api<{ items: AuditEntry[]; next_cursor: string }>(`/admin/audit?${new URLSearchParams({ action, cursor })}`, {
		token: locals.token
	});
	return { action, ...res };
};
