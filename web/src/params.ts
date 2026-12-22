import { defineParams } from '@sveltejs/kit/params';
import { bySlug } from '#lib/collections.ts';

export const params = defineParams({
	// The optional language prefix: only /en; Afaan Oromoo has none.
	lang: (param) => (param === 'en' ? param : undefined),
	// A work collection's URL segment, e.g. riddles.
	collection: (param) => (bySlug.has(param) ? param : undefined)
});
