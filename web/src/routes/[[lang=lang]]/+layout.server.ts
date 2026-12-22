import { error } from '@sveltejs/kit';
import { splitLang } from '#lib/i18n.ts';
import { api } from '#lib/server/api.ts';
import { canReview } from '#lib/server/guard.ts';
import type { Region } from '#lib/types.ts';
import type { LayoutServerLoad } from './$types';

// Pages are plain server-rendered HTML with no client JavaScript, which keeps
// them small on slow connections (N7, S9). Forms work as normal HTML posts.
export const csr = false;

export const load: LayoutServerLoad = async ({ params, locals, url }) => {
	if (params.lang !== undefined && params.lang !== 'en') {
		error(404, 'Not found');
	}
	return {
		lang: locals.lang,
		theme: locals.theme,
		origin: url.origin,
		path: splitLang(url.pathname).path,
		user: locals.user,
		canReview: canReview(locals.user),
		notice: url.searchParams.get('removal'),
		// Regions change rarely and the API caches them; the footer lists the first few.
		footerRegions: await api<{ regions: Region[] }>('/regions').then((r) => r.regions.filter((x) => x.kind === 'region').slice(0, 7), () => [] as Region[])
	};
};
