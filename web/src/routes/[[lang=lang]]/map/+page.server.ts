import { api } from '#lib/server/api.ts';
import type { MapPoint } from '#lib/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals }) => {
	const { points } = await api<{ points: MapPoint[] }>('/map', { token: locals.token });
	return { points };
};
