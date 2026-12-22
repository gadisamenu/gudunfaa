import { requireUser } from '#lib/server/guard.ts';
import type { LayoutServerLoad } from './$types';

// Stewardship and governance (F19, F8, F24, F25, F32). Reviewers manage
// learner paths; everything else here is for admins.
export const load: LayoutServerLoad = ({ locals, url }) => {
	const user = requireUser(locals, url, 'reviewer');
	return { isAdmin: user.role === 'admin' };
};
