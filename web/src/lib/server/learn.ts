import { fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { href } from '#lib/i18n.ts';
import { api } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import type { LearnPath, LearnStep } from '#lib/types.ts';

export interface PathFormValues {
	slug: string;
	title: string;
	summary: string;
	level: string;
	status: string;
	position: string;
	steps: string;
}

const uuid = /[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/i;

/** One step per line: an item's page address (or path), then optionally "|" and a note. */
export function stepLines(steps: LearnStep[], itemPath: (s: LearnStep) => string): string {
	return steps.map((s) => (s.note ? `${itemPath(s)} | ${s.note}` : itemPath(s))).join('\n');
}

function parseSteps(text: string) {
	const out: { item_type: string; item_id: string; note: string }[] = [];
	for (const raw of text.split('\n')) {
		const line = raw.trim();
		if (!line) continue;
		const [ref, ...rest] = line.split('|');
		const id = ref.match(uuid)?.[0];
		if (!id) throw new Error(line);
		const type = /\/entries\//.test(ref) ? 'entry' : /\/proverbs\//.test(ref) ? 'proverb' : 'work';
		out.push({ item_type: type, item_id: id.toLowerCase(), note: rest.join('|').trim() });
	}
	return out;
}

export async function savePath(event: RequestEvent, id?: string) {
	const { request, locals, url } = event;
	requireUser(locals, url, 'reviewer');
	const form = await request.formData();
	const get = (k: string) => String(form.get(k) ?? '').trim();
	const values: PathFormValues = {
		slug: get('slug'),
		title: get('title'),
		summary: get('summary'),
		level: get('level'),
		status: get('status'),
		position: get('position'),
		steps: String(form.get('steps') ?? '')
	};
	let steps;
	try {
		steps = parseSteps(values.steps);
	} catch (err) {
		return fail(400, { values, error: { code: 'invalid_step_line', message: `Not an archive item: ${(err as Error).message}`, status: 400 } });
	}
	const body = { ...values, position: Number(values.position) || 0, steps };
	let saved: LearnPath;
	try {
		saved = await api<LearnPath>(id ? `/admin/learn/paths/${encodeURIComponent(id)}` : '/admin/learn/paths', {
			method: id ? 'PUT' : 'POST',
			token: locals.token,
			body
		});
	} catch (err) {
		return formFailure(err, { values });
	}
	redirect(303, href(locals.lang, `/admin/learn/${saved.slug}?saved=1`));
}
