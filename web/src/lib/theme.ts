export type Theme = 'system' | 'light' | 'dark';

export const THEME_COOKIE = 'theme';
export const themes: Theme[] = ['light', 'dark', 'system'];

export function parseTheme(value: string | null | undefined): Theme {
	return value === 'light' || value === 'dark' ? value : 'system';
}

/** Media query for the dark stylesheet, so the choice works without scripts. */
export function darkMedia(theme: Theme): string {
	return theme === 'dark' ? 'all' : theme === 'light' ? 'not all' : '(prefers-color-scheme: dark)';
}
