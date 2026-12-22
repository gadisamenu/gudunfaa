import { redirect } from '@sveltejs/kit';
import { bySlug, byId } from '#lib/collections.ts';
import { href, type Lang } from '#lib/i18n.ts';
import { api } from '#lib/server/api.ts';
import { orNotFound } from '#lib/server/items.ts';
import type { Work } from '#lib/types.ts';

/** Loads a work for a /<collection>/<id> page; a work shown under the wrong collection moves to its own. */
export async function loadWork(params: { collection: string; id: string }, locals: App.Locals, url: URL, lang: Lang) {
	const work = await orNotFound(() => api<Work>(`/works/${encodeURIComponent(params.id)}`, { token: locals.token }));
	const spec = bySlug.get(params.collection)!;
	if (work.collection !== spec.id) {
		const own = byId.get(work.collection)!;
		const rest = url.pathname.split(`/${params.id}`)[1] ?? '';
		redirect(301, href(lang, `/${own.slug}/${work.id}${rest}`) + url.search);
	}
	return { work, spec };
}
