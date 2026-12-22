import { versions } from '#lib/server/items.ts';
import { loadWork } from '#lib/server/work.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, locals, url }) => {
	const { work, spec } = await loadWork(params, locals, url, locals.lang);
	return { work, spec, versions: await versions('work', work.id, locals.token) };
};
