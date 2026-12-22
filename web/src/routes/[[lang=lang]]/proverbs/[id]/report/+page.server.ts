import { api } from '#lib/server/api.ts';
import { requireUser } from '#lib/server/guard.ts';
import { orNotFound, report } from '#lib/server/items.ts';
import type { Proverb } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, locals, url }) => {
	requireUser(locals, url);
	const item = await orNotFound(() => api<Proverb>(`/proverbs/${encodeURIComponent(params.id)}`, { token: locals.token }));
	return { title: item.text, id: item.id };
};

export const actions: Actions = {
	default: (event) => report(event, 'proverb', event.params.id, `/proverbs/${event.params.id}`)
};
