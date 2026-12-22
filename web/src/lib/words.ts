// Mirrors backend Normalize/Tokens (catalog/normalize.go, proverb.go), so the
// page can mark which words of a proverb link to the dictionary.

const APOSTROPHES = /[’‘`ʼ´′ʻ]/g;

export function normalizeWord(s: string): string {
	return s.normalize('NFC').replace(APOSTROPHES, "'").toLowerCase().trim();
}

/** Splits text into words and the separators between them, keeping both. */
export function splitWords(text: string): { text: string; word: boolean }[] {
	const parts: { text: string; word: boolean }[] = [];
	for (const m of text.matchAll(/([\p{L}\p{N}\p{Mn}'’‘`ʼ´′ʻ]+)|([^\p{L}\p{N}\p{Mn}'’‘`ʼ´′ʻ]+)/gu)) {
		parts.push({ text: m[0], word: !!m[1] });
	}
	return parts;
}

/** The lookup key for one word: normalised, without surrounding apostrophes. */
export function wordKey(word: string): string {
	return normalizeWord(word).replace(/^'+|'+$/g, '');
}
