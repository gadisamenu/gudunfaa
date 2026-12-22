<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import { byId } from '#lib/collections.ts';
	import { label, regionName, type Lang } from '#lib/i18n.ts';
	import type { WorkSummary } from '#lib/types.ts';

	let { item, url, lang, showCollection = false }: { item: WorkSummary; url: string; lang: Lang; showCollection?: boolean } = $props();
	const spec = $derived(byId.get(item.collection));
</script>

<a class={['word-card', 'work-card', spec?.riddle && 'work-riddle']} href={url}>
	<span class="work-top">
		{#if showCollection && spec}<span class="chip chip-sm"><Icon name={spec.icon} />{label(lang, `coll_${spec.slug}`)}</span>{/if}
		{#if item.subtype}<span class="pos">{label(lang, `sub_${item.subtype}`)}</span>{/if}
		{#if item.region}<span class="chip chip-sm"><Icon name="map" />{regionName(lang, item.region)}</span>{/if}
	</span>
	<span class="work-title" lang="om">{item.title}</span>
	{#if item.summary && !spec?.riddle}<p>{item.summary}</p>{/if}
	<span class="arrow"><Icon name="arrow" /></span>
</a>
