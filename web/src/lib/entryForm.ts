// Converts between the contribution form (plain HTML fields, no client JS)
// and the API's submission payload. Rows are numbered: s0_def, s0_x0_text,
// v0_form… The form always renders one empty extra row so people can add more
// without JavaScript; empty rows are dropped when parsing.

import { blankConsent, consentFromSubmission, consentPayload, parseConsent, type ConsentValues } from './consentForm.ts';
import type { Entry, EntryInput, Region, Submission } from './types.ts';

export interface ExampleValues {
	text: string;
	translation: string;
	region_id: string;
}

export interface SenseValues {
	definition: string;
	definition_lang: 'om' | 'en';
	region_id: string;
	usage_note: string;
	examples: ExampleValues[];
}

export interface VariantValues {
	form: string;
	kind: 'regional' | 'dialect' | 'spelling' | 'script';
	region_id: string;
	note: string;
}

export interface EntryFormValues extends ConsentValues {
	headword: string;
	part_of_speech: string;
	senses: SenseValues[];
	variants: VariantValues[];
}

export const blankExample = (): ExampleValues => ({ text: '', translation: '', region_id: '' });

export const blankSense = (): SenseValues => ({
	definition: '',
	definition_lang: 'om',
	region_id: '',
	usage_note: '',
	examples: []
});

export const blankVariant = (): VariantValues => ({ form: '', kind: 'regional', region_id: '', note: '' });

export function blankForm(): EntryFormValues {
	return { headword: '', part_of_speech: '', senses: [], variants: [], ...blankConsent() };
}

const str = (v: string | null | undefined) => v ?? '';

function fromInput(input: EntryInput, base = blankForm()): EntryFormValues {
	return {
		...base,
		headword: input.headword,
		part_of_speech: str(input.part_of_speech),
		sharing: input.sharing,
		senses: input.senses.map((s) => ({
			definition: s.definition,
			definition_lang: s.definition_lang,
			region_id: str(s.region_id),
			usage_note: str(s.usage_note),
			examples: s.examples.map((x) => ({ text: x.text, translation: str(x.translation), region_id: str(x.region_id) }))
		})),
		variants: input.variants.map((v) => ({ form: v.form, kind: v.kind, region_id: str(v.region_id), note: str(v.note) }))
	};
}

/** Prefills a correction from the published entry. */
export function fromEntry(entry: Entry): EntryFormValues {
	return fromInput({
		headword: entry.headword,
		part_of_speech: entry.part_of_speech,
		sharing: entry.sharing,
		senses: entry.senses.map((s) => ({
			definition: s.definition,
			definition_lang: s.definition_lang,
			region_id: s.region?.id,
			usage_note: s.usage_note,
			examples: s.examples.map((x) => ({ text: x.text, translation: x.translation, region_id: x.region?.id }))
		})),
		variants: entry.variants.map((v) => ({ form: v.form, kind: v.kind, region_id: v.region?.id, note: v.note }))
	});
}

/** Prefills a resubmission from the contributor's earlier submission. */
export function fromSubmission(sub: Submission): EntryFormValues {
	const values = fromInput(sub.entry ?? { headword: '', sharing: 'public', senses: [], variants: [] });
	return { ...values, ...consentFromSubmission(sub, values.sharing) };
}

export function parseForm(form: FormData): EntryFormValues {
	const get = (key: string) => String(form.get(key) ?? '').trim();
	const values = blankForm();
	values.headword = get('headword');
	values.part_of_speech = get('part_of_speech');

	for (let i = 0; form.has(`s${i}_def`); i++) {
		const sense: SenseValues = {
			definition: get(`s${i}_def`),
			definition_lang: get(`s${i}_lang`) === 'en' ? 'en' : 'om',
			region_id: get(`s${i}_region`),
			usage_note: get(`s${i}_note`),
			examples: []
		};
		for (let j = 0; form.has(`s${i}_x${j}_text`); j++) {
			const text = get(`s${i}_x${j}_text`);
			if (text) {
				sense.examples.push({ text, translation: get(`s${i}_x${j}_tr`), region_id: get(`s${i}_x${j}_region`) });
			}
		}
		if (sense.definition) values.senses.push(sense);
	}
	for (let i = 0; form.has(`v${i}_form`); i++) {
		const formValue = get(`v${i}_form`);
		if (!formValue) continue;
		values.variants.push({
			form: formValue,
			kind: (get(`v${i}_kind`) || 'regional') as VariantValues['kind'],
			region_id: get(`v${i}_region`),
			note: get(`v${i}_note`)
		});
	}

	Object.assign(values, parseConsent(form));
	return values;
}

const orNull = (v: string) => (v === '' ? null : v);

export function toPayload(values: EntryFormValues) {
	const entry: EntryInput = {
		headword: values.headword,
		part_of_speech: orNull(values.part_of_speech),
		sharing: values.sharing,
		senses: values.senses.map((s) => ({
			definition: s.definition,
			definition_lang: s.definition_lang,
			region_id: orNull(s.region_id),
			usage_note: orNull(s.usage_note),
			examples: s.examples.map((x) => ({ text: x.text, translation: orNull(x.translation), region_id: orNull(x.region_id) }))
		})),
		variants: values.variants.map((v) => ({ form: v.form, kind: v.kind, region_id: orNull(v.region_id), note: orNull(v.note) }))
	};
	return { entry, ...consentPayload(values) };
}

/** Turns proposed input into the shape EntryView renders. */
export function inputToEntry(input: EntryInput, regions: Region[], id = ''): Entry {
	const byId = new Map(regions.map((r) => [r.id, r]));
	const region = (rid?: string | null) => (rid ? byId.get(rid) : undefined);
	return {
		id,
		headword: input.headword,
		part_of_speech: input.part_of_speech ?? undefined,
		sharing: input.sharing,
		senses: input.senses.map((s) => ({
			definition: s.definition,
			definition_lang: s.definition_lang,
			region: region(s.region_id),
			usage_note: s.usage_note ?? undefined,
			examples: s.examples.map((x) => ({ text: x.text, translation: x.translation ?? undefined, region: region(x.region_id) }))
		})),
		variants: input.variants.map((v) => ({ form: v.form, kind: v.kind, region: region(v.region_id), note: v.note ?? undefined }))
	};
}
