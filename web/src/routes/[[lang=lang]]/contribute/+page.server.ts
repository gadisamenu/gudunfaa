import { redirect } from '@sveltejs/kit';
import { blankForm, parseForm, toPayload } from '#lib/entryForm.ts';
import { href } from '#lib/i18n.ts';
import { api } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import type { Region } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url }) => {
	requireUser(locals, url);
	const { regions } = await api<{ regions: Region[] }>('/regions');
	return { regions, values: blankForm() };
};

export const actions: Actions = {
	default: async ({ request, locals, url }) => {
		requireUser(locals, url);
		const values = parseForm(await request.formData());
		try {
			await api('/contributions', {
				method: 'POST',
				token: locals.token,
				body: { kind: 'new_entry', ...toPayload(values) }
			});
		} catch (err) {
			return formFailure(err, { values });
		}
		redirect(303, href(locals.lang, '/me/contributions?submitted=1'));
	}
};
