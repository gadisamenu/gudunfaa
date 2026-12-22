import type { Cookies } from '@sveltejs/kit';
import { dev } from '$app/env';

export const SESSION_COOKIE = 'session';

export function setSession(cookies: Cookies, token: string, expiresAt: string) {
	cookies.set(SESSION_COOKIE, token, {
		path: '/',
		httpOnly: true,
		sameSite: 'lax',
		secure: !dev,
		expires: new Date(expiresAt)
	});
}

export function clearSession(cookies: Cookies) {
	cookies.delete(SESSION_COOKIE, { path: '/' });
}
