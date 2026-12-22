<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import type { ProverbSummary } from '#lib/types.ts';

	let { item, url }: { item: ProverbSummary; url: string } = $props();
</script>

<a class="word-card proverb-card" href={url}>
	<span class="proverb-quote" lang="om">{item.text}</span>
	<p>{item.meaning}</p>
	<span class="arrow"><Icon name="arrow" /></span>
</a>
