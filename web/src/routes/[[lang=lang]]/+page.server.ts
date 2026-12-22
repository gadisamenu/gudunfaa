import { api } from '#lib/server/api.ts';
import { recordings } from '#lib/server/items.ts';
import type { Daily, ProverbSummary, Region, Summary, WorkSummary } from '#lib/types.ts';
import type { PageServerLoad } from './$types';

// Everything here is optional: if the API is slow or down, the page still renders.
export const load: PageServerLoad = async ({ locals }) => {
	const token = locals.token;
	const soft = <T,>(p: Promise<T>, fallback: T) => p.catch(() => fallback);
	const first = <T,>(path: string) => soft(api<{ items: T[] }>(path, { token }).then((r) => r.items[0] ?? null), null);
	const [daily, counts, regions, word, proverb, riddle, tale] = await Promise.all([
		soft(api<Daily>('/daily'), null),
		soft(api<{ counts: Record<string, number> }>('/stats').then((r) => r.counts), {} as Record<string, number>),
		soft(api<{ regions: Region[] }>('/regions').then((r) => r.regions), [] as Region[]),
		first<Summary>('/entries'),
		first<ProverbSummary>('/proverbs'),
		first<WorkSummary>('/works?collection=riddle'),
		first<WorkSummary>('/works?collection=folktale')
	]);
	const featured = daily?.entry ?? word;
	const audio = featured ? (await recordings('entry', featured.id, token)).slice(0, 1) : [];
	return { daily, counts, regions, featured, audio, samples: { word, proverb: daily?.proverb ?? proverb, riddle: daily?.riddle ?? riddle, tale } };
};
