// Server actions and loads shared by every item page (entries, proverbs and
// works): the sharing change (D5), removal requests (D8), reports (F19),
// public version history (F14) and recordings (F3).
import { error, redirect, type RequestEvent } from '@sveltejs/kit';
import { apiItemPath } from '#lib/collections.ts';
import { href } from '#lib/i18n.ts';
import { api, ApiError } from '#lib/server/api.ts';
import { formFailure, requireUser } from '#lib/server/guard.ts';
import type { ItemType, Recording, Removal, Version } from '#lib/types.ts';

export async function changeSharing(event: RequestEvent, itemType: ItemType, id: string) {
	const { request, locals, url } = event;
	requireUser(locals, url);
	const sharing = String((await request.formData()).get('sharing') ?? '');
	try {
		await api(`${apiItemPath(itemType, id)}/sharing`, { method: 'POST', token: locals.token, body: { sharing } });
	} catch (err) {
		return formFailure(err, {});
	}
}

/** pagePath is the item's site path, to return to when it stays visible. */
export async function requestRemoval(event: RequestEvent, itemType: ItemType, id: string, pagePath: string) {
	const { request, locals, url } = event;
	requireUser(locals, url);
	const form = await request.formData();
	const values = {
		relation: String(form.get('relation') ?? ''),
		reason: String(form.get('reason') ?? ''),
		details: String(form.get('details') ?? '')
	};
	let removal: Removal;
	try {
		removal = await api<Removal>(`${apiItemPath(itemType, id)}/removal-requests`, {
			method: 'POST',
			token: locals.token,
			body: values
		});
	} catch (err) {
		return formFailure(err, { values });
	}
	// A hidden item no longer has a page to return to.
	const back = removal.item_hidden ? '/' : pagePath;
	redirect(303, `${href(locals.lang, back)}?removal=${removal.item_hidden ? 'hidden' : 'sent'}`);
}

export async function report(event: RequestEvent, itemType: ItemType, id: string, pagePath: string) {
	const { request, locals, url } = event;
	requireUser(locals, url);
	const form = await request.formData();
	const values = { reason: String(form.get('reason') ?? ''), details: String(form.get('details') ?? '') };
	try {
		await api('/reports', { method: 'POST', token: locals.token, body: { item_type: itemType, item_id: id, ...values } });
	} catch (err) {
		return formFailure(err, { values });
	}
	redirect(303, `${href(locals.lang, pagePath)}?report=sent`);
}

/** Loads an item through fn, turning an API 404 into the site's 404. */
export async function orNotFound<T>(fn: () => Promise<T>): Promise<T> {
	try {
		return await fn();
	} catch (err) {
		if (err instanceof ApiError && err.status === 404) error(404, 'Not found');
		throw err;
	}
}

export function versions(itemType: ItemType, id: string, token: string | null) {
	return api<{ versions: Version[] }>(`${apiItemPath(itemType, id)}/versions`, { token }).then((r) => r.versions);
}

/** Ready recordings of an item. A failure here should not break the page. */
export function recordings(itemType: ItemType, id: string, token: string | null) {
	return api<{ items: Recording[] }>(`${apiItemPath(itemType, id)}/media`, { token }).then(
		(r) => r.items,
		() => [] as Recording[]
	);
}
