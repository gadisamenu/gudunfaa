import { api } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import type { Run } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url }) => {
	requireUser(locals, url, 'admin');
	const token = locals.token;
	const [backups, exports] = await Promise.all([
		api<{ items: Run[] }>('/admin/backups', { token }).then((r) => r.items),
		api<{ items: Run[] }>('/admin/exports', { token }).then((r) => r.items)
	]);
	return { backups, exports, started: url.searchParams.get('started') };
};

export const actions: Actions = {
	backup: async ({ locals, url }) => {
		requireUser(locals, url, 'admin');
		try {
			await api('/admin/backups', { method: 'POST', token: locals.token, body: {} });
		} catch (err) {
			return formFailure(err, {});
		}
		return { started: 'backup' };
	},
	export: async ({ request, locals, url }) => {
		requireUser(locals, url, 'admin');
		const scope = String((await request.formData()).get('scope') ?? 'public');
		try {
			await api('/admin/exports', { method: 'POST', token: locals.token, body: { scope } });
		} catch (err) {
			return formFailure(err, {});
		}
		return { started: 'export' };
	}
};
