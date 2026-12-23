import { api } from '#lib/server/api.ts';
import { changeSharing, orNotFound, recordings, versions } from '#lib/server/items.ts';
import type { Credits, Entry, UsedIn } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, locals, setHeaders, url }) => {
	const id = encodeURIComponent(params.id);
	const token = locals.token;
	const [entry, credits, usedIn, audio, history] = await orNotFound(() =>
		Promise.all([
			api<Entry>(`/entries/${id}`, { token }),
			api<Credits>(`/entries/${id}/credits`, { token }),
			api<UsedIn>(`/entries/${id}/used-in`, { token }),
			recordings('entry', params.id, token),
			versions('entry', params.id, token).catch(() => [])
		])
	);
	// Entry pages are purged from the CDN on every change; the shorter edge
	// lifetime lets newly published proverbs and works appear under "used in" soon.
	if (!locals.user && !url.search) {
		setHeaders({ 'cache-control': 'public, max-age=60, s-maxage=600, stale-while-revalidate=60' });
	}
	return { entry, credits, usedIn, audio, versions: history, notice: url.searchParams.get('removal') ?? url.searchParams.get('report') };
};

export const actions: Actions = {
	sharing: (event) => changeSharing(event, 'entry', event.params.id)
};
