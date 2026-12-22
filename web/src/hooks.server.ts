import type { Handle } from '@sveltejs/kit/hooks';
import { splitLang } from '#lib/i18n.ts';
import { api, ApiError } from '#lib/server/api.ts';
import { clearSession, SESSION_COOKIE } from '#lib/server/session.ts';
import { parseTheme, THEME_COOKIE } from '#lib/theme.ts';
import type { User } from '#lib/types.ts';

// Pages ship no JavaScript (csr = false), so scripts are locked down entirely.
// Inline styles stay allowed for Svelte's style attributes.
const CSP = [
	"default-src 'self'",
	"script-src 'none'",
	"style-src 'self' 'unsafe-inline'",
	"img-src 'self' data:",
	"font-src 'self'",
	"media-src 'self'",
	"connect-src 'self'",
	"form-action 'self'",
	"frame-ancestors 'none'",
	"base-uri 'self'",
	"object-src 'none'"
].join('; ');

export const handle: Handle = async ({ event, resolve }) => {
	event.locals.lang = splitLang(event.url.pathname).lang;
	event.locals.theme = parseTheme(event.cookies.get(THEME_COOKIE));
	event.locals.user = null;
	event.locals.token = event.cookies.get(SESSION_COOKIE) ?? null;

	if (event.locals.token) {
		try {
			event.locals.user = await api<User>('/me', { token: event.locals.token });
		} catch (err) {
			if (!(err instanceof ApiError) || err.status !== 401) throw err;
			clearSession(event.cookies);
			event.locals.token = null;
		}
	}

	const response = await resolve(event, {
		transformPageChunk: ({ html }) => html.replace('%lang%', event.locals.lang)
	});

	// Default caching (S1): anonymous pages may sit on the CDN; anything for a
	// signed-in visitor stays private. Routes can override with setHeaders.
	if (!response.headers.has('cache-control')) {
		const readOnly = event.request.method === 'GET' || event.request.method === 'HEAD';
		const cacheable = readOnly && response.status === 200 && !event.locals.user;
		response.headers.set(
			'cache-control',
			cacheable ? 'public, max-age=60, s-maxage=300, stale-while-revalidate=60' : 'private, no-store'
		);
	}
	// The theme is rendered into the HTML, so a page for someone who picked one
	// must not be shared from the CDN with visitors who did not.
	const cc = response.headers.get('cache-control') ?? '';
	if (event.locals.theme !== 'system' && cc.startsWith('public')) {
		response.headers.set('cache-control', 'private, max-age=60');
	}
	const h = response.headers;
	h.set('content-security-policy', CSP);
	h.set('x-content-type-options', 'nosniff');
	h.set('referrer-policy', 'strict-origin-when-cross-origin');
	h.set('x-frame-options', 'DENY');
	h.set('permissions-policy', 'camera=(), microphone=(), geolocation=(), interest-cohort=()');
	h.set('cross-origin-opener-policy', 'same-origin');
	if (event.url.protocol === 'https:') {
		h.set('strict-transport-security', 'max-age=63072000; includeSubDomains');
	}
	return response;
};
