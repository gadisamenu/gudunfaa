import { api } from '#lib/server/api.ts';
import { changeSharing, recordings } from '#lib/server/items.ts';
import { loadWork } from '#lib/server/work.ts';
import type { Credits } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, locals, url }) => {
	const { work, spec } = await loadWork(params, locals, url, locals.lang);
	const [credits, audio] = await Promise.all([
		api<Credits>(`/works/${encodeURIComponent(work.id)}/credits`, { token: locals.token }),
		recordings('work', work.id, locals.token)
	]);
	return { work, spec, credits, audio, notice: url.searchParams.get('removal') ?? url.searchParams.get('report') };
};

export const actions: Actions = {
	sharing: (event) => changeSharing(event, 'work', event.params.id)
};
