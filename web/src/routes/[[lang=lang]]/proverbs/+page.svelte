<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import RegionChips from '#lib/RegionChips.svelte';
	import ProverbCard from '#lib/ProverbCard.svelte';
	import SearchForm from '#lib/SearchForm.svelte';
	import Seo from '#lib/Seo.svelte';
	import { QUBEE } from '#lib/qubee.ts';
	import { href, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const letter = $derived(data.from.toUpperCase());
	const nextHref = $derived(
		data.q
			? href(data.lang, `/proverbs?${new URLSearchParams({ q: data.q, page: String(data.page + 1) })}`)
			: href(data.lang, `/proverbs?${new URLSearchParams({ cursor: data.nextCursor, ...(data.region && { region: data.region }) })}`)
	);
	const prevHref = $derived(
		data.q && data.page > 1 ? href(data.lang, `/proverbs?${new URLSearchParams({ q: data.q, page: String(data.page - 1) })}`) : null
	);
	const heading = $derived(
		data.q ? `${t('results_for')} “${data.q}”` : letter ? `${t('starting_at')} ${letter}` : t('all_proverbs')
	);
</script>

<Seo
	site={t('site_name')}
	title={data.q ? `${data.q} · ${t('proverbs')}` : t('proverbs')}
	description={t('proverbs_lead')}
	noindex={!!(data.q || data.cursor)}
/>

<div class="container container-md page">
	<header class="page-head section-title">
		<div>
			<h1>{t('proverbs')}</h1>
			<p class="lead">{t('proverbs_lead')}</p>
		</div>
		<a class="btn btn-secondary" href={href(data.lang, '/contribute/proverb')}><Icon name="plus" />{t('add_proverb')}</a>
	</header>

	<SearchForm lang={data.lang} query={data.q} path="/proverbs" placeholder={t('search_proverbs')} hintText={t('proverb_search_hint')} />

	{#if !data.q}
		<RegionChips
			lang={data.lang}
			regions={data.regions}
			current={data.region}
			link={(id) => href(data.lang, `/proverbs${id ? `?${new URLSearchParams({ region: id, ...(data.from && { from: data.from }) })}` : ''}`)}
		/>
	{/if}

	<nav aria-label={t('alphabet_label')}>
		<ul class="alphabet">
			{#each QUBEE as l (l)}
				<li>
					<a href={href(data.lang, `/proverbs?${new URLSearchParams({ from: l.toLowerCase(), ...(data.region && { region: data.region }) })}`)} aria-current={!data.q && letter === l ? 'true' : undefined}>{l}</a>
				</li>
			{/each}
		</ul>
	</nav>

	<section class="section-gap" aria-labelledby="results-heading">
		<div class="section-title">
			<h2 id="results-heading" class="h-sm">{heading}</h2>
			{#if data.q || letter || data.region}<a class="small" href={href(data.lang, '/proverbs')}>{t('all_proverbs')}</a>{/if}
		</div>

		{#if data.items.length === 0}
			<div class="empty">
				<Icon name="quote" />
				<h3>{data.q ? t('no_results') : t('no_proverbs')}</h3>
				<p>{data.q ? t('no_results_body') : t('no_proverbs_body')}</p>
				<a class="btn" href={href(data.lang, '/contribute/proverb')}><Icon name="plus" />{t('add_proverb')}</a>
			</div>
		{:else}
			<ul class="word-list">
				{#each data.items as item (item.id)}
					<li><ProverbCard {item} url={href(data.lang, `/proverbs/${item.id}`)} /></li>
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
