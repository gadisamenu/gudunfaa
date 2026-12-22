// Work contribution form (riddles, folktales and the other collections) <->
// API payload. Recordings are uploaded first; their ids ride along in a
// hidden field so a form that fails validation does not need a new upload.

import { blankConsent, consentFromSubmission, consentPayload, parseConsent, type ConsentValues } from './consentForm.ts';
import type { CollectionId, Region, Submission, Work, WorkInput } from './types.ts';

export interface AudioValues {
	audio_title: string;
	speaker_mode: 'named' | 'anonymous';
	speaker_name: string;
	audio_consent_method: 'self' | 'spoken' | 'written' | 'recorded';
	audio_consent_date: string;
}

export interface WorkFormValues extends ConsentValues, AudioValues {
	collection: CollectionId;
	subtype: string;
	title: string;
	summary: string;
	body: string;
	body_lang: 'om' | 'en';
	translation: string;
	answer: string;
	context: string;
	region_id: string;
	lat: string;
	lon: string;
	words: string;
	/** Recordings already uploaded with this form. */
	media: string[];
}

export function blankWorkForm(collection: CollectionId): WorkFormValues {
	return {
		collection,
		subtype: '',
		title: '',
		summary: '',
		body: '',
		body_lang: 'om',
		translation: '',
		answer: '',
		context: '',
		region_id: '',
		lat: '',
		lon: '',
		words: '',
		media: [],
		audio_title: '',
		speaker_mode: 'named',
		speaker_name: '',
		audio_consent_method: 'self',
		audio_consent_date: '',
		...blankConsent()
	};
}

const str = (v: string | null | undefined) => v ?? '';

function fromInput(w: WorkInput): WorkFormValues {
	return {
		...blankWorkForm(w.collection),
		subtype: str(w.subtype),
		title: w.title,
		summary: str(w.summary),
		body: str(w.body),
		body_lang: w.body_lang,
		translation: str(w.translation),
		answer: str(w.answer),
		context: str(w.context),
		region_id: str(w.region_id),
		lat: w.location ? String(w.location.lat) : '',
		lon: w.location ? String(w.location.lon) : '',
		words: (w.words ?? []).join(', '),
		sharing: w.sharing
	};
}

export function workToInput(w: Work): WorkInput {
	return {
		collection: w.collection,
		subtype: w.subtype,
		title: w.title,
		summary: w.summary,
		body: w.body,
		body_lang: w.body_lang,
		translation: w.translation,
		answer: w.answer,
		context: w.context,
		region_id: w.region?.id,
		location: w.location,
		words: w.words,
		sharing: w.sharing
	};
}

/** Prefills a correction from the published work. */
export function fromWork(w: Work): WorkFormValues {
	return fromInput(workToInput(w));
}

export function fromWorkSubmission(sub: Submission, fallback: CollectionId): WorkFormValues {
	const values = fromInput(sub.work ?? { collection: fallback, title: '', body_lang: 'om', words: [], sharing: 'public' });
	return { ...values, media: sub.media ?? [], ...consentFromSubmission(sub, values.sharing) };
}

export function parseWorkForm(form: FormData, collection: CollectionId): WorkFormValues {
	const get = (key: string) => String(form.get(key) ?? '').trim();
	const method = get('audio_consent_method');
	return {
		collection,
		subtype: get('subtype'),
		title: get('title'),
		summary: get('summary'),
		body: String(form.get('body') ?? '').replace(/\r\n/g, '\n').trim(),
		body_lang: get('body_lang') === 'en' ? 'en' : 'om',
		translation: String(form.get('translation') ?? '').replace(/\r\n/g, '\n').trim(),
		answer: get('answer'),
		context: get('context'),
		region_id: get('region_id'),
		lat: get('lat'),
		lon: get('lon'),
		words: get('words'),
		media: get('media').split(',').filter((id) => /^[0-9a-f-]{36}$/i.test(id)),
		audio_title: get('audio_title'),
		speaker_mode: get('speaker_mode') === 'anonymous' ? 'anonymous' : 'named',
		speaker_name: get('speaker_name'),
		audio_consent_method: (['self', 'spoken', 'written', 'recorded'].includes(method) ? method : 'self') as AudioValues['audio_consent_method'],
		audio_consent_date: get('audio_consent_date'),
		...parseConsent(form)
	};
}

const orNull = (v: string) => (v === '' ? null : v);

export function workPayload(values: WorkFormValues) {
	const lat = parseFloat(values.lat);
	const lon = parseFloat(values.lon);
	const work: WorkInput = {
		collection: values.collection,
		subtype: orNull(values.subtype),
		title: values.title,
		summary: orNull(values.summary),
		body: orNull(values.body),
		body_lang: values.body_lang,
		translation: orNull(values.translation),
		answer: orNull(values.answer),
		context: orNull(values.context),
		region_id: orNull(values.region_id),
		location: values.lat !== '' && values.lon !== '' && Number.isFinite(lat) && Number.isFinite(lon) ? { lat, lon } : null,
		words: values.words.split(/[,;\n]/).map((w) => w.trim()).filter(Boolean),
		sharing: values.sharing
	};
	return { work, media: values.media, ...consentPayload(values) };
}

/** Turns proposed input into the shape WorkView renders (no links yet). */
export function inputToWork(input: WorkInput, regions: Region[]): Work {
	return {
		id: '',
		collection: input.collection,
		subtype: input.subtype ?? undefined,
		title: input.title,
		summary: input.summary ?? undefined,
		body: input.body ?? undefined,
		body_lang: input.body_lang,
		translation: input.translation ?? undefined,
		answer: input.answer ?? undefined,
		context: input.context ?? undefined,
		region: regions.find((r) => r.id === input.region_id),
		location: input.location ?? undefined,
		words: input.words ?? [],
		links: [],
		sharing: input.sharing,
		status: 'pending',
		version: 0,
		updated_at: ''
	};
}
