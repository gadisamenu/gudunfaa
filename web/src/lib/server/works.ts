// Submitting a work, with an optional recording uploaded first (F3, F5, F6).
import { redirect, type RequestEvent } from '@sveltejs/kit';
import { href } from '#lib/i18n.ts';
import { api, apiUpload } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import type { CollectionId, Recording } from '#lib/types.ts';
import { parseWorkForm, workPayload, type WorkFormValues } from '#lib/workForm.ts';

async function uploadAudio(event: RequestEvent, form: FormData, values: WorkFormValues) {
	const file = form.get('audio');
	if (!(file instanceof File) || file.size === 0) return;
	const fd = new FormData();
	fd.set('file', file, file.name);
	fd.set('title', values.audio_title);
	fd.set('speaker_mode', values.speaker_mode);
	fd.set('speaker_name', values.speaker_name);
	fd.set('region_id', values.region_id);
	fd.set('consent_method', values.audio_consent_method);
	fd.set('consent_date', values.audio_consent_date);
	const rec = await apiUpload<Recording>('/media', fd, event.locals.token, event.getClientAddress());
	values.media = [...values.media, rec.id];
}

/** Handles the work form for new works and corrections, and for editing a returned submission (editId). */
export async function submitWork(
	event: RequestEvent,
	collection: CollectionId,
	opts: { kind: 'new_work' | 'change_work'; targetId?: string; editId?: string }
) {
	const { request, locals, url } = event;
	requireUser(locals, url);
	const form = await request.formData();
	const values = parseWorkForm(form, collection);
	try {
		await uploadAudio(event, form, values);
		const body = { kind: opts.kind, target_id: opts.targetId, ...workPayload(values) };
		if (opts.editId) {
			await api(`/contributions/${encodeURIComponent(opts.editId)}`, { method: 'PUT', token: locals.token, body });
		} else {
			await api('/contributions', { method: 'POST', token: locals.token, body });
		}
	} catch (err) {
		return formFailure(err, { values });
	}
	redirect(303, href(locals.lang, '/me/contributions?submitted=1'));
}
