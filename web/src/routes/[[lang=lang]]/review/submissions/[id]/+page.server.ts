import { error, redirect } from '@sveltejs/kit';
import { href } from '#lib/i18n.ts';
import { api, ApiError } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import type { Recording, Region, Submission } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url, params }) => {
	requireUser(locals, url, 'reviewer');
	try {
		const [sub, { regions }] = await Promise.all([
			api<Submission>(`/contributions/${encodeURIComponent(params.id)}`, { token: locals.token }),
			api<{ regions: Region[] }>('/regions')
		]);
		const audio = await Promise.all(
			(sub.media ?? []).map((id) => api<Recording>(`/media/${encodeURIComponent(id)}`, { token: locals.token }).catch(() => null))
		);
		return { sub, regions, audio: audio.filter((r): r is Recording => r !== null) };
	} catch (err) {
		if (err instanceof ApiError && err.status === 404) error(404, 'Not found');
		throw err;
	}
};

export const actions: Actions = {
	default: async ({ request, locals, url, params }) => {
		requireUser(locals, url, 'reviewer');
		const form = await request.formData();
		const sharing = String(form.get('sharing') ?? '');
		const note = String(form.get('note') ?? '');
		try {
			await api(`/review/submissions/${encodeURIComponent(params.id)}/decision`, {
				method: 'POST',
				token: locals.token,
				body: { action: String(form.get('action') ?? ''), note, sharing: sharing || null }
			});
		} catch (err) {
			return formFailure(err, { note });
		}
		redirect(303, href(locals.lang, '/review'));
	}
};
