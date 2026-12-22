import { api } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import type { Removal, Submission } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

interface Page<T> {
	items: T[];
	next_cursor: string;
}

const tabs = ['pending', 'changes_requested', 'removals'] as const;
export type ReviewTab = (typeof tabs)[number];

export const load: PageServerLoad = async ({ locals, url }) => {
	requireUser(locals, url, 'reviewer');
	const token = locals.token;
	const tab: ReviewTab = tabs.find((x) => x === url.searchParams.get('tab')) ?? 'pending';
	const cursor = url.searchParams.get('cursor') ?? '';
	const [subCounts, remCounts, submissions, removals] = await Promise.all([
		api<{ counts: Record<string, number> }>('/review/submissions/counts', { token }).then((r) => r.counts),
		api<{ counts: Record<string, number> }>('/review/removals/counts', { token }).then((r) => r.counts),
		tab === 'removals'
			? Promise.resolve(null)
			: api<Page<Submission>>(`/review/submissions?${new URLSearchParams({ status: tab, cursor })}`, { token }),
		tab === 'removals' ? api<Page<Removal>>('/review/removals?status=open', { token }) : Promise.resolve(null)
	]);
	return {
		tab,
		counts: { pending: subCounts.pending ?? 0, changes_requested: subCounts.changes_requested ?? 0, removals: (remCounts.open ?? 0) + (remCounts.hidden ?? 0) },
		submissions,
		removals,
		isAdmin: locals.user?.role === 'admin'
	};
};

export const actions: Actions = {
	removal: async ({ request, locals, url }) => {
		requireUser(locals, url, 'reviewer');
		const form = await request.formData();
		const id = String(form.get('id') ?? '');
		try {
			await api(`/review/removals/${encodeURIComponent(id)}/decision`, {
				method: 'POST',
				token: locals.token,
				body: { action: String(form.get('action') ?? ''), note: String(form.get('note') ?? '') }
			});
		} catch (err) {
			return formFailure(err, { id });
		}
	}
};
