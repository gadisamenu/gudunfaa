import { api } from '#lib/server/api.ts';
import { requireUser } from '#lib/server/guard.ts';
import { orNotFound, report } from '#lib/server/items.ts';
import type { Entry } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, locals, url }) => {
	requireUser(locals, url);
	const item = await orNotFound(() => api<Entry>(`/entries/${encodeURIComponent(params.id)}`, { token: locals.token }));
	return { title: item.headword, id: item.id };
};

export const actions: Actions = {
	default: (event) => report(event, 'entry', event.params.id, `/entries/${event.params.id}`)
};
