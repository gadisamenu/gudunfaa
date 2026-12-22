<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import ProverbCard from '#lib/ProverbCard.svelte';
	import SearchForm from '#lib/SearchForm.svelte';
	import Seo from '#lib/Seo.svelte';
	import WordCard from '#lib/WordCard.svelte';
	import WorkCard from '#lib/WorkCard.svelte';
	import { itemPath } from '#lib/collections.ts';
	import { href, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const r = $derived(data.result);
	const total = $derived(r ? r.entries.length + r.proverbs.length + r.works.length : 0);
	const q = $derived(encodeURIComponent(data.q));
</script>

<Seo site={t('site_name')} title={data.q ? `${data.q} · ${t('search')}` : t('search_archive')} noindex />

<div class="container container-md page">
	<header class="page-head">
		<h1>{t('search_archive')}</h1>
		<p class="lead">{t('search_archive_lead')}</p>
	</header>
	<SearchForm lang={data.lang} query={data.q} path="/search" placeholder={t('search_everything')} />

	{#if r}
		{#if total === 0}
			<div class="empty section-gap">
				<Icon name="search" />
				<h3>{t('no_results')}</h3>
				<p>{t('no_results_body')}</p>
			</div>
		{/if}
		{#if r.entries.length}
			<section class="section-gap">
				<div class="section-title">
					<h2 class="h-sm"><Icon name="book" /> {t('dictionary')}</h2>
					{#if r.more.entries}<a class="small" href={href(data.lang, `/entries?q=${q}`)}>{t('see_all')} →</a>{/if}
				</div>
				<ul class="word-list">
					{#each r.entries as item (item.id)}<li><WordCard {item} row url={href(data.lang, `/entries/${item.id}`)} /></li>{/each}
				</ul>
			</section>
		{/if}
		{#if r.proverbs.length}
			<section class="section-gap">
				<div class="section-title">
					<h2 class="h-sm"><Icon name="quote" /> {t('proverbs')}</h2>
					{#if r.more.proverbs}<a class="small" href={href(data.lang, `/proverbs?q=${q}`)}>{t('see_all')} →</a>{/if}
				</div>
				<ul class="word-list">
					{#each r.proverbs as item (item.id)}<li><ProverbCard {item} url={href(data.lang, `/proverbs/${item.id}`)} /></li>{/each}
				</ul>
			</section>
		{/if}
		{#if r.works.length}
			<section class="section-gap">
				<div class="section-title">
					<h2 class="h-sm"><Icon name="scroll" /> {t('stories_and_culture')}</h2>
				</div>
				<ul class="word-list">
					{#each r.works as item (item.id)}
						<li><WorkCard {item} lang={data.lang} showCollection url={href(data.lang, itemPath('work', item.id, item.collection))} /></li>
					{/each}
				</ul>
			</section>
		{/if}
	{/if}
</div>
