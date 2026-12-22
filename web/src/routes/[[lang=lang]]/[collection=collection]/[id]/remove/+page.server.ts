import { requireUser } from '#lib/server/guard.ts';
import { requestRemoval } from '#lib/server/items.ts';
import { loadWork } from '#lib/server/work.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url, params }) => {
	requireUser(locals, url);
	return loadWork(params, locals, url, locals.lang);
};

export const actions: Actions = {
	default: (event) => requestRemoval(event, 'work', event.params.id, `/${event.params.collection}/${event.params.id}`)
};
