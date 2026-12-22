import { redirect } from '@sveltejs/kit';
import { href } from '#lib/i18n.ts';
import { api } from '#lib/server/api.ts';
import { clearSession } from '#lib/server/session.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = ({ locals }) => {
	redirect(303, href(locals.lang, '/'));
};

export const actions: Actions = {
	default: async ({ cookies, locals }) => {
		if (locals.token) {
			await api('/auth/logout', { method: 'POST', token: locals.token }).catch(() => undefined);
		}
		clearSession(cookies);
		redirect(303, href(locals.lang, '/'));
	}
};
