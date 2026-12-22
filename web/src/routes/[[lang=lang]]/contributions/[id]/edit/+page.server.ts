import { error, redirect } from '@sveltejs/kit';
import { fromSubmission, parseForm, toPayload } from '#lib/entryForm.ts';
import { fromProverbSubmission, parseProverbForm, proverbPayload } from '#lib/proverbForm.ts';
import { href } from '#lib/i18n.ts';
import { api, ApiError } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import { submitWork } from '#lib/server/works.ts';
import { fromWorkSubmission } from '#lib/workForm.ts';
import type { Region, Submission } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url, params }) => {
	const user = requireUser(locals, url);
	try {
		const [sub, { regions }] = await Promise.all([
			api<Submission>(`/contributions/${encodeURIComponent(params.id)}`, { token: locals.token }),
			api<{ regions: Region[] }>('/regions')
		]);
		if (sub.submitted_by !== user.id) error(404, 'Not found');
		if (sub.item_type === 'work') {
			return { sub, regions, values: null, proverbValues: null, workValues: fromWorkSubmission(sub, sub.work?.collection ?? 'folktale') };
		}
		return sub.item_type === 'proverb'
			? { sub, regions, values: null, proverbValues: fromProverbSubmission(sub), workValues: null }
			: { sub, regions, values: fromSubmission(sub), proverbValues: null, workValues: null };
	} catch (err) {
		if (err instanceof ApiError && err.status === 404) error(404, 'Not found');
		throw err;
	}
};

export const actions: Actions = {
	default: async (event) => {
		const { request, locals, url, params } = event;
		requireUser(locals, url);
		if ((await request.clone().formData()).has('body_lang')) {
			const sub = await api<Submission>(`/contributions/${encodeURIComponent(params.id)}`, { token: locals.token });
			if (sub.item_type !== 'work' || !sub.work) error(400, 'Not a work');
			return submitWork(event, sub.work.collection, { kind: sub.kind as 'new_work' | 'change_work', targetId: sub.target_id, editId: params.id });
		}
		const form = await request.formData();
		// The form says which kind it is; the API keeps the submission's own kind.
		const isProverb = form.has('text');
		const values = isProverb ? null : parseForm(form);
		const proverbValues = isProverb ? parseProverbForm(form) : null;
		try {
			await api(`/contributions/${encodeURIComponent(params.id)}`, {
				method: 'PUT',
				token: locals.token,
				body: proverbValues ? proverbPayload(proverbValues) : toPayload(values!)
			});
		} catch (err) {
			return formFailure(err, { values, proverbValues });
		}
		redirect(303, href(locals.lang, '/me/contributions?submitted=1'));
	}
};
