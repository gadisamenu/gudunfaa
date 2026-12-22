<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import { href, regionName, translator, type Lang } from '#lib/i18n.ts';
	import type { Proverb } from '#lib/types.ts';
	import { splitWords, wordKey } from '#lib/words.ts';

	let { proverb, lang, heading = 'h1' }: { proverb: Proverb; lang: Lang; heading?: 'h1' | 'h2' } = $props();
	const t = $derived(translator(lang));
	const sub = $derived(heading === 'h1' ? 'h2' : 'h3');
	// Each word of the text links to its dictionary entry when there is one.
	const byWord = $derived(new Map(proverb.links.map((l) => [l.word, l])));
	const parts = $derived(splitWords(proverb.text));
	const uniqueLinks = $derived([...new Map(proverb.links.map((l) => [l.entry_id, l])).values()]);
</script>

<article class="entry">
	<header class="entry-hero">
		<svelte:element this={heading} class="proverb-text" lang="om">
			{#each parts as part, i (i)}{#if part.word && byWord.has(wordKey(part.text))}<a
						class="word-link"
						href={href(lang, `/entries/${byWord.get(wordKey(part.text))?.entry_id}`)}>{part.text}</a
					>{:else}{part.text}{/if}{/each}
		</svelte:element>
		<div class="cluster cluster-sm">
			{#if proverb.region}<span class="chip"><Icon name="map" />{regionName(lang, proverb.region)}</span>{/if}
			{#if proverb.sharing === 'community'}
				<span class="badge badge-info">{t('community_only')}</span>
			{:else if proverb.sharing === 'restricted'}
				<span class="badge badge-warn">{t('restricted')}</span>
			{/if}
		</div>
	</header>

	<section class="entry-section">
		<svelte:element this={sub}>{t('meaning')}</svelte:element>
		<div class="sense sense-plain">
			<div>
				<p class="sense-def" lang={proverb.meaning_lang}>{proverb.meaning}</p>
				<div class="sense-meta">
					<span class="chip">{proverb.meaning_lang === 'om' ? t('def_in_om') : t('def_in_en')}</span>
				</div>
				{#if proverb.literal}<p class="usage"><strong>{t('literal')}:</strong> {proverb.literal}</p>{/if}
			</div>
		</div>
	</section>

	{#if proverb.usage}
		<section class="entry-section">
			<svelte:element this={sub}>{t('usage')}</svelte:element>
			<p class="prose-sm">{proverb.usage}</p>
		</section>
	{/if}

	<section class="entry-section">
		<svelte:element this={sub}>{t('words_in_proverb')}</svelte:element>
		{#if uniqueLinks.length}
			<ul class="cluster cluster-sm plain-list">
				{#each uniqueLinks as l (l.entry_id)}
					<li><a class="chip chip-link" href={href(lang, `/entries/${l.entry_id}`)} lang="om"><Icon name="book" />{l.headword}</a></li>
				{/each}
			</ul>
		{:else if proverb.words.length}
			<ul class="cluster cluster-sm plain-list">
				{#each proverb.words as w (w)}<li><span class="chip" lang="om">{w}</span></li>{/each}
			</ul>
		{:else}
			<p class="meta">{t('words_in_proverb_none')}</p>
		{/if}
	</section>
</article>
