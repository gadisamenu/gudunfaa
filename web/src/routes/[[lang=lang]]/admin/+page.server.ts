import { redirect } from '@sveltejs/kit';
import { href } from '#lib/i18n.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, parent }) => {
	const { isAdmin } = await parent();
	redirect(303, href(locals.lang, isAdmin ? '/admin/reports' : '/admin/learn'));
};
