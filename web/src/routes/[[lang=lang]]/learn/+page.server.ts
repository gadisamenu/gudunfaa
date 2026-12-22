import { api } from '#lib/server/api.ts';
import type { Daily, LearnPath, MapPoint } from '#lib/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals }) => {
	const token = locals.token;
	const [paths, daily, points] = await Promise.all([
		api<{ items: LearnPath[] }>('/learn/paths', { token }).then((r) => r.items),
		api<Daily>('/daily').catch(() => null),
		api<{ points: MapPoint[] }>('/map', { token }).then((r) => r.points, () => [] as MapPoint[])
	]);
	return { paths, daily, points };
};
