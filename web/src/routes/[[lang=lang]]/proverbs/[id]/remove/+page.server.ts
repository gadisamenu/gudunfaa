import { error } from '@sveltejs/kit';
import { api, ApiError } from '#lib/server/api.ts';
import { requireUser } from '#lib/server/guard.ts';
import { requestRemoval } from '#lib/server/items.ts';
import type { Proverb } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url, params }) => {
	requireUser(locals, url);
	try {
		const proverb = await api<Proverb>(`/proverbs/${encodeURIComponent(params.id)}`, { token: locals.token });
		return { proverb };
	} catch (err) {
		if (err instanceof ApiError && err.status === 404) error(404, 'Not found');
		throw err;
	}
};

export const actions: Actions = {
	default: (event) => requestRemoval(event, 'proverb', event.params.id, `/proverbs/${event.params.id}`)
};
