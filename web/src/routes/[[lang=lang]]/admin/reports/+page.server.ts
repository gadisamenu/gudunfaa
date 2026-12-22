import { api } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import type { Report } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

const statuses = ['open', 'resolved', 'dismissed'] as const;

export const load: PageServerLoad = async ({ locals, url }) => {
	requireUser(locals, url, 'admin');
	const status = statuses.find((s) => s === url.searchParams.get('status')) ?? 'open';
	const cursor = url.searchParams.get('cursor') ?? '';
	const res = await api<{ items: Report[]; next_cursor: string; open: number }>(
		`/admin/reports?${new URLSearchParams({ status, cursor })}`,
		{ token: locals.token }
	);
	return { status, ...res };
};

export const actions: Actions = {
	decide: async ({ request, locals, url }) => {
		requireUser(locals, url, 'admin');
		const form = await request.formData();
		const id = String(form.get('id') ?? '');
		try {
			await api(`/admin/reports/${encodeURIComponent(id)}/decision`, {
				method: 'POST',
				token: locals.token,
				body: { action: String(form.get('action') ?? ''), note: String(form.get('note') ?? '') }
			});
		} catch (err) {
			return formFailure(err, { id });
		}
	}
};
