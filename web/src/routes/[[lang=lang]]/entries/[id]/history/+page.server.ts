import { api } from '#lib/server/api.ts';
import { orNotFound, versions } from '#lib/server/items.ts';
import type { Entry } from '#lib/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, locals }) => {
	const [item, list] = await orNotFound(() =>
		Promise.all([api<Entry>(`/entries/${encodeURIComponent(params.id)}`, { token: locals.token }), versions('entry', params.id, locals.token)])
	);
	return { title: item.headword, id: item.id, versions: list };
};
