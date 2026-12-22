import { api } from '#lib/server/api.ts';
import { orNotFound, versions } from '#lib/server/items.ts';
import type { Proverb } from '#lib/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, locals }) => {
	const [item, list] = await orNotFound(() =>
		Promise.all([api<Proverb>(`/proverbs/${encodeURIComponent(params.id)}`, { token: locals.token }), versions('proverb', params.id, locals.token)])
	);
	return { title: item.text, id: item.id, versions: list };
};
