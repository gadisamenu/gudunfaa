<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import Recordings from '#lib/Recordings.svelte';
	import { byId } from '#lib/collections.ts';
	import { href, label, regionName, translator, type Lang } from '#lib/i18n.ts';
	import type { Recording, Work } from '#lib/types.ts';

	let { work, lang, recordings = [], heading = 'h1' }: { work: Work; lang: Lang; recordings?: Recording[]; heading?: 'h1' | 'h2' } = $props();
	const t = $derived(translator(lang));
	const sub = $derived(heading === 'h1' ? 'h2' : 'h3');
	const spec = $derived(byId.get(work.collection));
	const paragraphs = (text?: string) => (text ?? '').split(/\n{2,}/).map((p) => p.trim()).filter(Boolean);
	const uniqueLinks = $derived([...new Map(work.links.map((l) => [l.entry_id, l])).values()]);
</script>

<article class="entry">
	<header class="entry-hero">
		<svelte:element this={heading} class={spec?.riddle ? 'proverb-text riddle-text' : 'headword work-headword'} lang="om">{work.title}</svelte:element>
		<div class="cluster cluster-sm">
			{#if work.subtype}<span class="pos">{label(lang, `sub_${work.subtype}`)}</span>{/if}
			{#if work.region}<a class="chip chip-link-plain" href={href(lang, `/regions?region=${work.region.id}`)}><Icon name="map" />{regionName(lang, work.region)}</a>{/if}
			{#if work.sharing === 'community'}
				<span class="badge badge-info">{t('community_only')}</span>
			{:else if work.sharing === 'restricted'}
				<span class="badge badge-warn">{t('restricted')}</span>
			{/if}
		</div>
		{#if work.summary && !spec?.riddle}<p class="lead work-summary">{work.summary}</p>{/if}
	</header>

	{#if spec?.riddle && work.answer}
		<details class="reveal">
			<summary><Icon name="eye" />{t('reveal_answer')}</summary>
			<p class="reveal-body" lang="om"><strong>{t('answer')}:</strong> {work.answer}</p>
		</details>
	{/if}

	<Recordings {lang} items={recordings} heading={sub} />

	{#if work.body}
		<section class="entry-section">
			<svelte:element this={sub}>{spec?.riddle ? t('explanation') : t('text')}</svelte:element>
			<div class="prose work-body" lang={work.body_lang}>
				{#each paragraphs(work.body) as p, i (i)}<p>{p}</p>{/each}
			</div>
		</section>
	{/if}

	{#if work.translation}
		<section class="entry-section">
			<details class="disclosure" open={lang === 'en' && work.body_lang === 'om'}>
				<summary><Icon name="globe" />{t('work_translation')}</summary>
				<div class="disclosure-body prose work-body" lang={work.body_lang === 'om' ? 'en' : 'om'}>
					{#each paragraphs(work.translation) as p, i (i)}<p>{p}</p>{/each}
				</div>
			</details>
		</section>
	{/if}

	{#if work.context}
		<section class="entry-section">
			<svelte:element this={sub}>{t('context')}</svelte:element>
			<p class="prose-sm">{work.context}</p>
		</section>
	{/if}

	{#if work.location}
		<section class="entry-section">
			<svelte:element this={sub}>{t('location')}</svelte:element>
			<p class="meta flush">
				<Icon name="map" />
				{work.location.lat.toFixed(4)}, {work.location.lon.toFixed(4)} ·
				<a href={href(lang, `/map#${work.id}`)}>{t('see_on_map')}</a>
			</p>
		</section>
	{/if}

	{#if uniqueLinks.length || work.words.length}
		<section class="entry-section">
			<svelte:element this={sub}>{t('words_in_work')}</svelte:element>
			<ul class="cluster cluster-sm plain-list">
				{#if uniqueLinks.length}
					{#each uniqueLinks as l (l.entry_id)}
						<li><a class="chip chip-link" href={href(lang, `/entries/${l.entry_id}`)} lang="om"><Icon name="book" />{l.headword}</a></li>
					{/each}
				{:else}
					{#each work.words as w (w)}<li><span class="chip" lang="om">{w}</span></li>{/each}
				{/if}
			</ul>
		</section>
	{/if}
</article>
