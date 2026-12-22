import { api } from '#lib/server/api.ts';
import type { ProverbSummary, Summary, WorkSummary } from '#lib/types.ts';
import type { PageServerLoad } from './$types';

interface All {
	entries: Summary[];
	proverbs: ProverbSummary[];
	works: WorkSummary[];
	more: { entries: boolean; proverbs: boolean; works: boolean };
}

// One search across the whole archive (F20).
export const load: PageServerLoad = async ({ url, locals }) => {
	const q = url.searchParams.get('q')?.trim() ?? '';
	if (!q) return { q, result: null };
	const result = await api<All>(`/search?${new URLSearchParams({ q })}`, { token: locals.token });
	return { q, result };
};
