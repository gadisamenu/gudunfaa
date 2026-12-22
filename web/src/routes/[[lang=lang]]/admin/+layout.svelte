<script lang="ts">
	import Icon, { type IconName } from '#lib/Icon.svelte';
	import { href, translator, type MessageKey } from '#lib/i18n.ts';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
	const t = $derived(translator(data.lang));
	const tabs: { path: string; key: MessageKey; icon: IconName; admin: boolean }[] = [
		{ path: '/admin/reports', key: 'admin_reports', icon: 'flag', admin: true },
		{ path: '/admin/audit', key: 'admin_audit', icon: 'history', admin: true },
		{ path: '/admin/regions', key: 'admin_regions', icon: 'map', admin: true },
		{ path: '/admin/accounts', key: 'admin_accounts', icon: 'users', admin: true },
		{ path: '/admin/backups', key: 'admin_backups', icon: 'archive', admin: true },
		{ path: '/admin/learn', key: 'admin_learn', icon: 'route', admin: false }
	];
	const shown = $derived(tabs.filter((tab) => data.isAdmin || !tab.admin));
</script>

<div class="container page">
	<header class="page-head">
		<span class="eyebrow">{t('governance')}</span>
		<h1>{t('governance_title')}</h1>
	</header>
	<nav class="underline-tabs" aria-label={t('governance')}>
		{#each shown as tab (tab.path)}
			<a href={href(data.lang, tab.path)} aria-current={data.path.startsWith(tab.path) ? 'page' : undefined}><Icon name={tab.icon} />{t(tab.key)}</a>
		{/each}
	</nav>
	{@render children()}
</div>
