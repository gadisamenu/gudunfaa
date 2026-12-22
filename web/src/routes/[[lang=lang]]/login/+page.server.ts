import { fail, redirect } from '@sveltejs/kit';
import { api, ApiError } from '#lib/server/api.ts';
import { safeNext } from '#lib/server/guard.ts';
import { setSession } from '#lib/server/session.ts';
import type { Actions, PageServerLoad } from './$types';

interface Session {
	token: string;
	expires_at: string;
}

export const load: PageServerLoad = ({ locals, url }) => {
	const next = url.searchParams.get('next');
	if (locals.user) redirect(303, safeNext(next, locals.lang));
	return { next };
};

export const actions: Actions = {
	default: async ({ request, cookies, locals, getClientAddress }) => {
		const form = await request.formData();
		const email = String(form.get('email') ?? '');
		const password = String(form.get('password') ?? '');
		const next = String(form.get('next') ?? '') || null;
		try {
			const session = await api<Session>('/auth/login', {
				method: 'POST',
				body: { email, password },
				clientAddress: getClientAddress()
			});
			setSession(cookies, session.token, session.expires_at);
		} catch (err) {
			if (err instanceof ApiError && err.status < 500) return fail(err.status, { email, code: err.code });
			throw err;
		}
		redirect(303, safeNext(next, locals.lang));
	}
};
