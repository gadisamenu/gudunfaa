<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import type { Summary } from '#lib/types.ts';

	let { item, url, row = false }: { item: Summary; url: string; row?: boolean } = $props();
</script>

<a class={['word-card', row && 'word-row']} href={url}>
	<span class="word-head">
		<span class="word" lang="om">{item.headword}</span>
		{#if item.part_of_speech}<span class="pos">{item.part_of_speech}</span>{/if}
	</span>
	{#if item.summary}<p>{item.summary}</p>{/if}
	{#if row}<span class="arrow"><Icon name="arrow" /></span>{/if}
</a>
