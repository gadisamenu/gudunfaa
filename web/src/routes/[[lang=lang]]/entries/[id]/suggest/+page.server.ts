import { error, redirect } from '@sveltejs/kit';
import { fromEntry, parseForm, toPayload } from '#lib/entryForm.ts';
import { href } from '#lib/i18n.ts';
import { api, ApiError } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import type { Entry, Region } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url, params }) => {
	requireUser(locals, url);
	try {
		const [entry, { regions }] = await Promise.all([
			api<Entry>(`/entries/${encodeURIComponent(params.id)}`, { token: locals.token }),
			api<{ regions: Region[] }>('/regions')
		]);
		return { entry, regions, values: fromEntry(entry) };
	} catch (err) {
		if (err instanceof ApiError && err.status === 404) error(404, 'Not found');
		throw err;
	}
};

export const actions: Actions = {
	default: async ({ request, locals, url, params }) => {
		requireUser(locals, url);
		const values = parseForm(await request.formData());
		try {
			await api('/contributions', {
				method: 'POST',
				token: locals.token,
				body: { kind: 'change_entry', target_id: params.id, ...toPayload(values) }
			});
		} catch (err) {
			return formFailure(err, { values });
		}
		redirect(303, href(locals.lang, '/me/contributions?submitted=1'));
	}
};
