import { api } from '#lib/server/api.ts';
import { requireUser } from '#lib/server/guard.ts';
import { recordings } from '#lib/server/items.ts';
import { loadWork } from '#lib/server/work.ts';
import { submitWork } from '#lib/server/works.ts';
import { bySlug } from '#lib/collections.ts';
import type { Region } from '#lib/types.ts';
import { fromWork } from '#lib/workForm.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url, params }) => {
	requireUser(locals, url);
	const { work, spec } = await loadWork(params, locals, url, locals.lang);
	const [{ regions }, audio] = await Promise.all([api<{ regions: Region[] }>('/regions'), recordings('work', work.id, locals.token)]);
	return { work, spec, regions, values: fromWork(work), hasAudio: audio.length > 0 };
};

export const actions: Actions = {
	default: (event) => submitWork(event, bySlug.get(event.params.collection)!.id, { kind: 'change_work', targetId: event.params.id })
};
