import { api } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import type { Account } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url }) => {
	const me = requireUser(locals, url, 'admin');
	const q = url.searchParams.get('q')?.trim() ?? '';
	const cursor = url.searchParams.get('cursor') ?? '';
	const res = await api<{ items: Account[]; next_cursor: string }>(`/admin/users?${new URLSearchParams({ q, cursor })}`, {
		token: locals.token
	});
	return { q, me: me.id, ...res };
};

export const actions: Actions = {
	status: async ({ request, locals, url }) => {
		requireUser(locals, url, 'admin');
		const form = await request.formData();
		const id = String(form.get('id') ?? '');
		try {
			await api(`/admin/users/${encodeURIComponent(id)}/status`, {
				method: 'POST',
				token: locals.token,
				body: { status: String(form.get('status') ?? ''), reason: String(form.get('reason') ?? '') }
			});
		} catch (err) {
			return formFailure(err, { id });
		}
	},
	role: async ({ request, locals, url }) => {
		requireUser(locals, url, 'admin');
		const form = await request.formData();
		const id = String(form.get('id') ?? '');
		try {
			await api(`/admin/users/${encodeURIComponent(id)}/role`, { method: 'POST', token: locals.token, body: { role: String(form.get('role') ?? '') } });
		} catch (err) {
			return formFailure(err, { id });
		}
	}
};
