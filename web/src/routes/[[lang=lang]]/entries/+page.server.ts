import { error } from '@sveltejs/kit';
import { api, ApiError } from '#lib/server/api.ts';
import type { Summary } from '#lib/types.ts';
import type { Region } from '#lib/types.ts';
import type { PageServerLoad } from './$types';

interface SearchResult {
	items: Summary[];
	page: number;
	has_more: boolean;
}

interface BrowseResult {
	items: Summary[];
	next_cursor: string;
}

// One page for both: search when ?q= is given, otherwise browse A–Z
// (optionally starting at ?from=, e.g. a letter).
export const load: PageServerLoad = async ({ url, locals }) => {
	const q = url.searchParams.get('q')?.trim() ?? '';
	const region = url.searchParams.get('region') ?? '';
	const regions = api<{ regions: Region[] }>('/regions').then((r) => r.regions, () => [] as Region[]);
	try {
		if (q) {
			const page = url.searchParams.get('page') ?? '1';
			const params = new URLSearchParams({ q, page });
			const res = await api<SearchResult>(`/entries?${params}`, { token: locals.token });
			return { region, regions: await regions, q, from: '', cursor: '', items: res.items, page: res.page, hasMore: res.has_more, nextCursor: '' };
		}
		const cursor = url.searchParams.get('cursor') ?? '';
		const from = (url.searchParams.get('from') ?? '').slice(0, 10);
		const res = await api<BrowseResult>(`/entries?${new URLSearchParams({ cursor, from, region })}`, { token: locals.token });
		return { region, regions: await regions, q, from, cursor, items: res.items, page: 0, hasMore: !!res.next_cursor, nextCursor: res.next_cursor };
	} catch (err) {
		if (err instanceof ApiError && err.status === 400) error(400, err.message);
		throw err;
	}
};
