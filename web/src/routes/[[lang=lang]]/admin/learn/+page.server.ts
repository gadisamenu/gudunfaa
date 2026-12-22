import { api } from '#lib/server/api.ts';
import { requireUser } from '#lib/server/guard.ts';
import { savePath } from '#lib/server/learn.ts';
import type { LearnPath } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url }) => {
	requireUser(locals, url, 'reviewer');
	const { items } = await api<{ items: LearnPath[] }>('/learn/paths', { token: locals.token });
	return { paths: items, values: { slug: '', title: '', summary: '', level: 'beginner', status: 'draft', position: String((items.length + 1) * 10), steps: '' } };
};

export const actions: Actions = {
	save: (event) => savePath(event)
};
