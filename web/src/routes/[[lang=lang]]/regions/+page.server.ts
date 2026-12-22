import { COLLECTIONS } from '#lib/collections.ts';
import { api } from '#lib/server/api.ts';
import type { ProverbSummary, Region, Summary, WorkSummary } from '#lib/types.ts';
import type { PageServerLoad } from './$types';

// Browse by region (F8): the first few items of every collection from one
// region, or from all. Each section links to the full, filtered list.
const per = 6;

export const load: PageServerLoad = async ({ url, locals }) => {
	const region = url.searchParams.get('region') ?? '';
	const token = locals.token;
	const qs = (extra: Record<string, string> = {}) => new URLSearchParams({ ...(region && { region }), ...extra });
	const soft = <T,>(p: Promise<{ items: T[] }>) => p.then((r) => r.items.slice(0, per), () => [] as T[]);
	const [{ regions }, entries, proverbs, ...works] = await Promise.all([
		api<{ regions: Region[] }>('/regions'),
		soft(api<{ items: Summary[] }>(`/entries?${qs()}`, { token })),
		soft(api<{ items: ProverbSummary[] }>(`/proverbs?${qs()}`, { token })),
		...COLLECTIONS.map((c) => soft(api<{ items: WorkSummary[] }>(`/works?${qs({ collection: c.id })}`, { token })))
	]);
	return {
		region,
		regions,
		entries,
		proverbs,
		works: COLLECTIONS.map((c, i) => ({ spec: c, items: works[i] as WorkSummary[] }))
	};
};
