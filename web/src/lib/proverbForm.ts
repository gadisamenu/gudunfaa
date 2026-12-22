// Proverb contribution form (F4) <-> API payload. Linked dictionary words are
// one comma-separated field so the form needs no JavaScript.

import { blankConsent, consentFromSubmission, consentPayload, parseConsent, type ConsentValues } from './consentForm.ts';
import type { Proverb, ProverbInput, Region, Submission } from './types.ts';

export interface ProverbFormValues extends ConsentValues {
	text: string;
	meaning: string;
	meaning_lang: 'om' | 'en';
	literal: string;
	usage: string;
	region_id: string;
	words: string;
}

export function blankProverbForm(): ProverbFormValues {
	return { text: '', meaning: '', meaning_lang: 'om', literal: '', usage: '', region_id: '', words: '', ...blankConsent() };
}

const str = (v: string | null | undefined) => v ?? '';

function fromInput(p: ProverbInput): ProverbFormValues {
	return {
		...blankProverbForm(),
		text: p.text,
		meaning: p.meaning,
		meaning_lang: p.meaning_lang,
		literal: str(p.literal),
		usage: str(p.usage),
		region_id: str(p.region_id),
		words: (p.words ?? []).join(', '),
		sharing: p.sharing
	};
}

/** Prefills a correction from the published proverb. */
export function fromProverb(p: Proverb): ProverbFormValues {
	return fromInput({
		text: p.text,
		meaning: p.meaning,
		meaning_lang: p.meaning_lang,
		literal: p.literal,
		usage: p.usage,
		region_id: p.region?.id,
		words: p.words,
		sharing: p.sharing
	});
}

export function fromProverbSubmission(sub: Submission): ProverbFormValues {
	const values = fromInput(sub.proverb ?? { text: '', meaning: '', meaning_lang: 'om', words: [], sharing: 'public' });
	return { ...values, ...consentFromSubmission(sub, values.sharing) };
}

export function parseProverbForm(form: FormData): ProverbFormValues {
	const get = (key: string) => String(form.get(key) ?? '').trim();
	return {
		text: get('text'),
		meaning: get('meaning'),
		meaning_lang: get('meaning_lang') === 'en' ? 'en' : 'om',
		literal: get('literal'),
		usage: get('usage'),
		region_id: get('region_id'),
		words: get('words'),
		...parseConsent(form)
	};
}

const orNull = (v: string) => (v === '' ? null : v);

export function proverbPayload(values: ProverbFormValues) {
	const proverb: ProverbInput = {
		text: values.text,
		meaning: values.meaning,
		meaning_lang: values.meaning_lang,
		literal: orNull(values.literal),
		usage: orNull(values.usage),
		region_id: orNull(values.region_id),
		words: values.words.split(/[,;\n]/).map((w) => w.trim()).filter(Boolean),
		sharing: values.sharing
	};
	return { proverb, ...consentPayload(values) };
}

/** Turns proposed input into the shape ProverbView renders (no links yet). */
export function inputToProverb(input: ProverbInput, regions: Region[]): Proverb {
	return {
		id: '',
		text: input.text,
		meaning: input.meaning,
		meaning_lang: input.meaning_lang,
		literal: input.literal ?? undefined,
		usage: input.usage ?? undefined,
		region: regions.find((r) => r.id === input.region_id),
		words: input.words ?? [],
		links: [],
		sharing: input.sharing
	};
}
