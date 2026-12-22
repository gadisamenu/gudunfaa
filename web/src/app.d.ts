import type { Lang } from '#lib/i18n.ts';
import type { Theme } from '#lib/theme.ts';
import type { User } from '#lib/types.ts';

declare global {
	namespace App {
		interface Locals {
			user: User | null;
			token: string | null;
			lang: Lang;
			theme: Theme;
		}
	}
}

export {};
