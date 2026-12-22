// The sharing, credit, licence and knowledge-holder fields every contribution
// form shares (D5, D7, F16), and their conversion to the API payload.

import type { Attribution, Holder, Sharing, Submission } from './types.ts';

export interface ConsentValues {
	sharing: Sharing;
	attribution_mode: Attribution['mode'];
	attribution_name: string;
	licence: string;
	on_behalf: boolean;
	holder: {
		name: string;
		attribution: Holder['attribution'];
		relationship: string;
		consent_method: Holder['consent_method'];
		consent_date: string;
	};
	note: string;
}

export function blankConsent(): ConsentValues {
	return {
		sharing: 'public',
		attribution_mode: 'named',
		attribution_name: '',
		licence: 'cc-by-nc-sa-4.0',
		on_behalf: false,
		holder: { name: '', attribution: 'named', relationship: '', consent_method: 'spoken', consent_date: '' },
		note: ''
	};
}

const str = (v: string | null | undefined) => v ?? '';

export function consentFromSubmission(sub: Submission, sharing: Sharing): ConsentValues {
	const values = blankConsent();
	values.sharing = sharing;
	values.attribution_mode = sub.attribution.mode;
	values.attribution_name = sub.attribution.mode === 'chosen_name' ? str(sub.attribution.name) : '';
	values.licence = sub.licence;
	values.note = str(sub.note);
	if (sub.holder) {
		values.on_behalf = true;
		values.holder = {
			name: str(sub.holder.name),
			attribution: sub.holder.attribution,
			relationship: sub.holder.relationship,
			consent_method: sub.holder.consent_method,
			consent_date: sub.holder.consent_date
		};
	}
	return values;
}

export function parseConsent(form: FormData): ConsentValues {
	const get = (key: string) => String(form.get(key) ?? '').trim();
	return {
		sharing: (get('sharing') || 'public') as Sharing,
		attribution_mode: (get('attribution_mode') || 'named') as Attribution['mode'],
		attribution_name: get('attribution_name'),
		licence: get('licence') || 'cc-by-nc-sa-4.0',
		on_behalf: form.get('on_behalf') === 'on',
		holder: {
			name: get('holder_name'),
			attribution: get('holder_attribution') === 'anonymous' ? 'anonymous' : 'named',
			relationship: get('holder_relationship'),
			consent_method: (get('holder_consent_method') || 'spoken') as Holder['consent_method'],
			consent_date: get('holder_consent_date')
		},
		note: get('note')
	};
}

export function consentPayload(values: ConsentValues) {
	const attribution: Attribution = { mode: values.attribution_mode };
	if (values.attribution_mode === 'chosen_name') attribution.name = values.attribution_name;
	const holder: Holder | null = values.on_behalf
		? {
				name: values.holder.name || undefined,
				attribution: values.holder.attribution,
				relationship: values.holder.relationship,
				consent_method: values.holder.consent_method,
				consent_date: values.holder.consent_date
			}
		: null;
	return { attribution, licence: values.licence, holder, note: values.note };
}
