import { api } from '#lib/server/api.ts';
import { changeSharing, orNotFound, recordings, versions } from '#lib/server/items.ts';
import type { Credits, Proverb } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, locals, url }) => {
	const id = encodeURIComponent(params.id);
	const [proverb, credits, audio, history] = await orNotFound(() =>
		Promise.all([
			api<Proverb>(`/proverbs/${id}`, { token: locals.token }),
			api<Credits>(`/proverbs/${id}/credits`, { token: locals.token }),
			recordings('proverb', params.id, locals.token),
			versions('proverb', params.id, locals.token).catch(() => [])
		])
	);
	return { proverb, credits, audio, versions: history, notice: url.searchParams.get('removal') ?? url.searchParams.get('report') };
};

export const actions: Actions = {
	sharing: (event) => changeSharing(event, 'proverb', event.params.id)
};
