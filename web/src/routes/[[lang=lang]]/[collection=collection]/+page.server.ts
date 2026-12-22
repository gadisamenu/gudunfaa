import { error } from '@sveltejs/kit';
import { bySlug } from '#lib/collections.ts';
import { api, ApiError } from '#lib/server/api.ts';
import type { Region, WorkSummary } from '#lib/types.ts';
import type { PageServerLoad } from './$types';

// One collection: search with ?q=, otherwise A–Z from ?from=, optionally in one ?region=.
export const load: PageServerLoad = async ({ url, locals, params }) => {
	const spec = bySlug.get(params.collection)!;
	const q = url.searchParams.get('q')?.trim() ?? '';
	const region = url.searchParams.get('region') ?? '';
	const regions = api<{ regions: Region[] }>('/regions').then((r) => r.regions, () => [] as Region[]);
	try {
		if (q) {
			const page = url.searchParams.get('page') ?? '1';
			const res = await api<{ items: WorkSummary[]; page: number; has_more: boolean }>(
				`/works?${new URLSearchParams({ collection: spec.id, q, page })}`,
				{ token: locals.token }
			);
			return { spec, q, from: '', region, cursor: '', items: res.items, page: res.page, hasMore: res.has_more, nextCursor: '', regions: await regions };
		}
		const cursor = url.searchParams.get('cursor') ?? '';
		const from = (url.searchParams.get('from') ?? '').slice(0, 10);
		const res = await api<{ items: WorkSummary[]; next_cursor: string }>(
			`/works?${new URLSearchParams({ collection: spec.id, cursor, from, region })}`,
			{ token: locals.token }
		);
		return { spec, q, from, region, cursor, items: res.items, page: 0, hasMore: !!res.next_cursor, nextCursor: res.next_cursor, regions: await regions };
	} catch (err) {
		if (err instanceof ApiError && err.status === 400) error(400, err.message);
		throw err;
	}
};
