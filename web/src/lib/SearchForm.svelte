<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import { href, translator, type Lang } from '#lib/i18n.ts';

	let {
		lang,
		query = '',
		large = false,
		hint = true,
		path = '/entries',
		placeholder,
		hintText
	}: {
		lang: Lang;
		query?: string;
		large?: boolean;
		hint?: boolean;
		/** The list page the search runs on. */
		path?: string;
		placeholder?: string;
		hintText?: string;
	} = $props();
	const t = $derived(translator(lang));
</script>

<form class={['search-box', large && 'search-lg']} method="GET" action={href(lang, path)} role="search">
	<Icon name="search" />
	<input
		type="search"
		name="q"
		value={query}
		placeholder={placeholder ?? t('search_placeholder')}
		aria-label={t('search')}
		autocomplete="off"
		autocapitalize="off"
		spellcheck="false"
		lang="om"
		maxlength="100"
	/>
	<button class={['btn', large && 'btn-lg']}><Icon name="search" /><span>{t('search')}</span></button>
</form>
{#if hint}<p class="search-hint">{hintText ?? t('search_hint')}</p>{/if}
