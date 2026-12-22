import { api } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import type { Region } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url }) => {
	requireUser(locals, url, 'admin');
	const { regions } = await api<{ regions: Region[] }>('/regions', { token: locals.token });
	return { regions };
};

function values(form: FormData) {
	const get = (k: string) => String(form.get(k) ?? '').trim();
	return { id: get('id'), name_om: get('name_om'), name_en: get('name_en'), kind: get('kind') || 'region', sort: Number(get('sort')) || 0 };
}

export const actions: Actions = {
	create: async ({ request, locals, url }) => {
		requireUser(locals, url, 'admin');
		const v = values(await request.formData());
		try {
			await api('/admin/regions', { method: 'POST', token: locals.token, body: v });
		} catch (err) {
			return formFailure(err, { create: v });
		}
		return { saved: v.id };
	},
	update: async ({ request, locals, url }) => {
		requireUser(locals, url, 'admin');
		const v = values(await request.formData());
		try {
			await api(`/admin/regions/${encodeURIComponent(v.id)}`, { method: 'PUT', token: locals.token, body: v });
		} catch (err) {
			return formFailure(err, { id: v.id });
		}
		return { saved: v.id };
	}
};
