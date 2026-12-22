import { redirect } from '@sveltejs/kit';
import { itemPath } from '#lib/collections.ts';
import { href } from '#lib/i18n.ts';
import { api } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import { orNotFound } from '#lib/server/items.ts';
import { savePath, stepLines } from '#lib/server/learn.ts';
import type { LearnPathDetail } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

async function get(slug: string, token: string | null) {
	return orNotFound(() => api<LearnPathDetail>(`/learn/paths/${encodeURIComponent(slug)}`, { token }));
}

export const load: PageServerLoad = async ({ locals, url, params }) => {
	requireUser(locals, url, 'reviewer');
	const p = await get(params.slug, locals.token);
	return {
		p,
		saved: url.searchParams.has('saved'),
		values: {
			slug: p.slug,
			title: p.title,
			summary: p.summary,
			level: p.level,
			status: p.status,
			position: String(p.position),
			steps: stepLines(p.items, (s) => itemPath(s.item_type, s.item_id, s.collection))
		}
	};
};

export const actions: Actions = {
	save: async (event) => {
		const p = await get(event.params.slug, event.locals.token);
		return savePath(event, p.id);
	},
	delete: async ({ locals, url, params }) => {
		requireUser(locals, url, 'reviewer');
		const p = await get(params.slug, locals.token);
		try {
			await api(`/admin/learn/paths/${encodeURIComponent(p.id)}`, { method: 'DELETE', token: locals.token });
		} catch (err) {
			return formFailure(err, {});
		}
		redirect(303, href(locals.lang, '/admin/learn'));
	}
};
