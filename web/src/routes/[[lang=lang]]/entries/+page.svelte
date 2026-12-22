<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import RegionChips from '#lib/RegionChips.svelte';
	import SearchForm from '#lib/SearchForm.svelte';
	import Seo from '#lib/Seo.svelte';
	import WordCard from '#lib/WordCard.svelte';
	import { QUBEE } from '#lib/qubee.ts';
	import { href, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const letter = $derived(data.from.toUpperCase());

	const nextHref = $derived(
		data.q
			? href(data.lang, `/entries?${new URLSearchParams({ q: data.q, page: String(data.page + 1) })}`)
			: href(data.lang, `/entries?${new URLSearchParams({ cursor: data.nextCursor, ...(data.region && { region: data.region }) })}`)
	);
	const prevHref = $derived(
		data.q && data.page > 1
			? href(data.lang, `/entries?${new URLSearchParams({ q: data.q, page: String(data.page - 1) })}`)
			: null
	);
	const heading = $derived(
		data.q ? `${t('results_for')} “${data.q}”` : letter ? `${t('starting_at')} ${letter}` : t('all_words')
	);
</script>

<Seo
	site={t('site_name')}
	title={data.q ? `${data.q} · ${t('dictionary')}` : t('dictionary')}
	description={t('dictionary_lead')}
	noindex={!!(data.q || data.cursor)}
/>

<div class="container container-md page">
	<header class="page-head">
		<h1>{t('dictionary')}</h1>
		<p class="lead">{t('dictionary_lead')}</p>
	</header>

	<SearchForm lang={data.lang} query={data.q} />

	{#if !data.q}
		<RegionChips
			lang={data.lang}
			regions={data.regions}
			current={data.region}
			link={(id) => href(data.lang, `/entries${id ? `?${new URLSearchParams({ region: id, ...(data.from && { from: data.from }) })}` : ''}`)}
		/>
	{/if}

	<nav aria-label={t('alphabet_label')}>
		<ul class="alphabet">
			{#each QUBEE as l (l)}
				<li>
					<a href={href(data.lang, `/entries?${new URLSearchParams({ from: l.toLowerCase(), ...(data.region && { region: data.region }) })}`)} aria-current={!data.q && letter === l ? 'true' : undefined}>{l}</a>
				</li>
			{/each}
		</ul>
	</nav>

	<section class="section-gap" aria-labelledby="results-heading">
		<div class="section-title">
			<h2 id="results-heading" class="h-sm">{heading}</h2>
			{#if data.q || letter || data.region}<a class="small" href={href(data.lang, '/entries')}>{t('browse_all')}</a>{/if}
		</div>

		{#if data.items.length === 0}
			<div class="empty">
				<Icon name="book" />
				<h3>{t('no_results')}</h3>
				<p>{t('no_results_body')}</p>
				<a class="btn" href={href(data.lang, '/contribute')}><Icon name="plus" />{t('add_this_word')}</a>
			</div>
		{:else}
			<ul class="word-list">
				{#each data.items as item (item.id)}
					<li><WordCard {item} url={href(data.lang, `/entries/${item.id}`)} row /></li>
				{/each}
			</ul>
		{/if}

		{#if data.hasMore || prevHref}
			<nav class="pagination" aria-label="Pagination">
				{#if prevHref}<a class="btn btn-secondary" href={prevHref} rel="prev"><Icon name="back" />{t('prev')}</a>{:else}<span></span>{/if}
				{#if data.hasMore}<a class="btn btn-secondary" href={nextHref} rel="next">{t('next')}<Icon name="arrow" /></a>{/if}
			</nav>
		{/if}
	</section>
</div>
