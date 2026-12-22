// Work collections (F5, F6, F26–F31), as the API defines them. Each has a
// URL slug, an icon and the subtypes a contributor can pick.
import type { IconName } from './Icon.svelte';
import type { CollectionId, ItemType } from './types.ts';

export interface CollectionSpec {
	id: CollectionId;
	slug: string;
	icon: IconName;
	subtypes: string[];
	/** Riddles: the title is the riddle itself and the answer is hidden until asked. */
	riddle?: boolean;
	/** Places can carry map coordinates. */
	mapped?: boolean;
}

export const COLLECTIONS: CollectionSpec[] = [
	{ id: 'riddle', slug: 'riddles', icon: 'riddle', subtypes: [], riddle: true },
	{ id: 'folktale', slug: 'folktales', icon: 'scroll', subtypes: ['tale', 'fable', 'legend', 'myth'] },
	{ id: 'song', slug: 'songs', icon: 'music', subtypes: ['song', 'poem', 'speech', 'blessing'] },
	{ id: 'history', slug: 'history', icon: 'clock', subtypes: ['event', 'memory', 'biography', 'genealogy'] },
	{ id: 'custom', slug: 'customs', icon: 'calendar', subtypes: ['celebration', 'ceremony', 'ritual', 'custom'] },
	{ id: 'art', slug: 'arts', icon: 'craft', subtypes: ['music', 'dance', 'clothing', 'craft', 'visual_art'] },
	{ id: 'food', slug: 'food', icon: 'food', subtypes: ['food', 'farming', 'herding', 'practical'] },
	{ id: 'place', slug: 'places', icon: 'map', subtypes: ['town', 'landmark', 'sacred_site', 'gathering_place'], mapped: true }
];

export const bySlug = new Map(COLLECTIONS.map((c) => [c.slug, c]));
export const byId = new Map(COLLECTIONS.map((c) => [c.id, c]));

/** The site path of an item page. */
export function itemPath(itemType: ItemType | string, id: string, collection?: string): string {
	if (itemType === 'entry') return `/entries/${id}`;
	if (itemType === 'proverb') return `/proverbs/${id}`;
	return `/${byId.get(collection as CollectionId)?.slug ?? 'works'}/${id}`;
}

/** The API path of an item, e.g. /works/<id>. */
export function apiItemPath(itemType: ItemType, id: string): string {
	const base = itemType === 'entry' ? 'entries' : itemType === 'proverb' ? 'proverbs' : 'works';
	return `/${base}/${encodeURIComponent(id)}`;
}
