import { api } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import type { Submission } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url }) => {
	requireUser(locals, url);
	const { items } = await api<{ items: Submission[] }>('/contributions/mine', { token: locals.token });
	return { items, submitted: url.searchParams.has('submitted') };
};

export const actions: Actions = {
	withdraw: async ({ request, locals, url }) => {
		requireUser(locals, url);
		const id = String((await request.formData()).get('id') ?? '');
		try {
			await api(`/contributions/${encodeURIComponent(id)}/withdraw`, { method: 'POST', token: locals.token });
		} catch (err) {
			return formFailure(err, {});
		}
	}
};
