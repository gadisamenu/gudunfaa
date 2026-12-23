import { error } from '@sveltejs/kit';
import { splitLang } from '#lib/i18n.ts';
import { canReview } from '#lib/server/guard.ts';
import type { LayoutServerLoad } from './$types';

// Pages are plain server-rendered HTML with no client JavaScript, which keeps
// them small on slow connections (N7, S9). Forms work as normal HTML posts.
export const csr = false;

export const load: LayoutServerLoad = ({ params, locals, url }) => {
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
		notice: url.searchParams.get('removal')
	};
};
