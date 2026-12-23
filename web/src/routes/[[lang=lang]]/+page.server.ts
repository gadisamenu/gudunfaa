import { api } from '#lib/server/api.ts';
import { recordings } from '#lib/server/items.ts';
import type { Daily, MapPoint, ProverbSummary, Region, Summary, Work, WorkSummary } from '#lib/types.ts';
import type { PageServerLoad } from './$types';

// Everything here is optional: if the API is slow or down, the page still renders.
export const load: PageServerLoad = async ({ locals }) => {
	const token = locals.token;
	const soft = <T,>(p: Promise<T>, fallback: T) => p.catch(() => fallback);
	const first = <T,>(path: string) => soft(api<{ items: T[] }>(path, { token }).then((r) => r.items[0] ?? null), null);
	const [daily, counts, regions, word, proverb, riddle, points] = await Promise.all([
		soft(api<Daily>('/daily'), null),
		soft(api<{ counts: Record<string, number> }>('/stats').then((r) => r.counts), {} as Record<string, number>),
		soft(api<{ regions: Region[] }>('/regions').then((r) => r.regions), [] as Region[]),
		first<Summary>('/entries'),
		first<ProverbSummary>('/proverbs'),
		first<WorkSummary>('/works?collection=riddle'),
		soft(api<{ points: MapPoint[] }>('/map', { token }).then((r) => r.points), [] as MapPoint[])
	]);
	const featured = daily?.entry ?? word;
	const dayRiddle = daily?.riddle ?? riddle;
	const [audio, answer] = await Promise.all([
		featured ? recordings('entry', featured.id, token).then((r) => r.slice(0, 1)) : [],
		dayRiddle ? soft(api<Work>(`/works/${encodeURIComponent(dayRiddle.id)}`, { token }).then((w) => w.answer ?? null), null) : null
	]);
	return { counts, regions, featured, audio, points, proverb: daily?.proverb ?? proverb, riddle: dayRiddle, answer };
};
