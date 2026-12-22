import { bySlug } from '#lib/collections.ts';
import { api } from '#lib/server/api.ts';
import { requireUser } from '#lib/server/guard.ts';
import { submitWork } from '#lib/server/works.ts';
import type { Region } from '#lib/types.ts';
import { blankWorkForm } from '#lib/workForm.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url, params }) => {
	requireUser(locals, url);
	const spec = bySlug.get(params.collection)!;
	const { regions } = await api<{ regions: Region[] }>('/regions');
	return { spec, regions, values: blankWorkForm(spec.id) };
};

export const actions: Actions = {
	default: (event) => submitWork(event, bySlug.get(event.params.collection)!.id, { kind: 'new_work' })
};
