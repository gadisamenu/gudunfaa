import { error, fail, redirect } from '@sveltejs/kit';
import { href, type Lang } from '#lib/i18n.ts';
import type { Role, User } from '#lib/types.ts';
import { ApiError } from './api.ts';

const rank: Record<Role, number> = { contributor: 1, reviewer: 2, admin: 3 };

/** Sends visitors to sign in and come back; returns the signed-in user. */
export function requireUser(locals: App.Locals, url: URL, min: Role = 'contributor'): User {
	if (!locals.user) {
		const next = url.pathname + url.search;
		redirect(303, `${href(locals.lang, '/login')}?${new URLSearchParams({ next })}`);
	}
	if (rank[locals.user.role] < rank[min]) error(403, 'Forbidden');
	return locals.user;
}

export function canReview(user: User | null): boolean {
	return !!user && rank[user.role] >= rank.reviewer;
}

/** Only same-site paths, so a crafted link cannot redirect elsewhere after sign-in. Browsers read "/\host" like "//host". */
export function safeNext(next: string | null, lang: Lang): string {
	return next && /^\/(?![\/\\])/.test(next) && !/[\r\n\t]/.test(next) ? next : href(lang, '/');
}

/** Turns an API client error into a form failure the page can show. */
export function formFailure<T extends Record<string, unknown>>(err: unknown, extra: T) {
	if (err instanceof ApiError && err.status < 500) {
		return fail(err.status, { ...extra, error: { code: err.code, message: err.message, status: err.status } });
	}
	throw err;
}
