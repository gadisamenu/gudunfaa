import { api } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import { orNotFound } from '#lib/server/items.ts';
import type { LearnPathDetail } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, locals }) => {
	const path = await orNotFound(() => api<LearnPathDetail>(`/learn/paths/${encodeURIComponent(params.slug)}`, { token: locals.token }));
	return { path };
};

export const actions: Actions = {
	progress: async ({ request, locals, url }) => {
		requireUser(locals, url);
		const form = await request.formData();
		const step = String(form.get('step') ?? '');
		try {
			await api(`/learn/steps/${encodeURIComponent(step)}/progress`, {
				method: 'POST',
				token: locals.token,
				body: { done: form.get('done') === 'true' }
			});
		} catch (err) {
			return formFailure(err, {});
		}
	}
};
