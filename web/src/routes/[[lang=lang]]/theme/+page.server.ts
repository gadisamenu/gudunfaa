import { redirect } from '@sveltejs/kit';
import { href } from '#lib/i18n.ts';
import { safeNext } from '#lib/server/guard.ts';
import { parseTheme, THEME_COOKIE } from '#lib/theme.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = ({ locals }) => {
	redirect(303, href(locals.lang, '/'));
};

export const actions: Actions = {
	default: async ({ request, cookies, locals, url }) => {
		const form = await request.formData();
		const theme = parseTheme(String(form.get('theme') ?? ''));
		if (theme === 'system') {
			cookies.delete(THEME_COOKIE, { path: '/' });
		} else {
			cookies.set(THEME_COOKIE, theme, {
				path: '/',
				maxAge: 60 * 60 * 24 * 365,
				sameSite: 'lax',
				httpOnly: true,
				secure: url.protocol === 'https:'
			});
		}
		redirect(303, safeNext(String(form.get('next') ?? ''), locals.lang));
	}
};
