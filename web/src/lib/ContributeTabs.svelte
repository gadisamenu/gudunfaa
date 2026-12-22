<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import { COLLECTIONS } from '#lib/collections.ts';
	import { href, label, translator, type Lang } from '#lib/i18n.ts';

	/** current is 'word', 'proverb' or a collection slug. */
	let { lang, current }: { lang: Lang; current: string } = $props();
	const t = $derived(translator(lang));
	const tabs = $derived([
		{ id: 'word', path: '/contribute', icon: 'book' as const, text: t('tab_word') },
		{ id: 'proverb', path: '/contribute/proverb', icon: 'quote' as const, text: t('tab_proverb') },
		...COLLECTIONS.map((c) => ({ id: c.slug, path: `/contribute/${c.slug}`, icon: c.icon, text: label(lang, `tab_${c.slug}`) }))
	]);
</script>

<nav class="tabs tabs-scroll" aria-label={t('contribute_choose')}>
	{#each tabs as tab (tab.id)}
		<a class="tab" href={href(lang, tab.path)} aria-current={current === tab.id ? 'page' : undefined}><Icon name={tab.icon} />{tab.text}</a>
	{/each}
</nav>
