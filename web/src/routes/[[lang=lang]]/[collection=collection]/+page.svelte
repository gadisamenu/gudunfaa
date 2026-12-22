<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import RegionChips from '#lib/RegionChips.svelte';
	import SearchForm from '#lib/SearchForm.svelte';
	import Seo from '#lib/Seo.svelte';
	import WorkCard from '#lib/WorkCard.svelte';
	import { QUBEE } from '#lib/qubee.ts';
	import { href, label, regionName, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const spec = $derived(data.spec);
	const base = $derived(`/${spec.slug}`);
	const name = $derived(label(data.lang, `coll_${spec.slug}`));
	const letter = $derived(data.from.toUpperCase());
	const regionObj = $derived(data.regions.find((r) => r.id === data.region));
	const qs = (o: Record<string, string>) => {
		const p = new URLSearchParams(Object.entries(o).filter(([, v]) => v));
		return p.size ? `?${p}` : '';
	};
	const nextHref = $derived(
		data.q
			? href(data.lang, `${base}${qs({ q: data.q, page: String(data.page + 1) })}`)
			: href(data.lang, `${base}${qs({ cursor: data.nextCursor, region: data.region })}`)
	);
	const prevHref = $derived(data.q && data.page > 1 ? href(data.lang, `${base}${qs({ q: data.q, page: String(data.page - 1) })}`) : null);
	const heading = $derived(
		data.q
			? `${t('results_for')} “${data.q}”`
			: [letter && `${t('starting_at')} ${letter}`, regionObj && regionName(data.lang, regionObj)].filter(Boolean).join(' · ') || t('all_items')
	);
</script>

<Seo site={t('site_name')} title={data.q ? `${data.q} · ${name}` : name} description={label(data.lang, `coll_${spec.slug}_body`)} noindex={!!(data.q || data.cursor)} />

<div class="container container-md page">
	<nav aria-label="Breadcrumb">
		<ol class="breadcrumb">
			<li><a href={href(data.lang, '/')}>{t('home')}</a></li>
			<li><a href={href(data.lang, '/regions')}>{t('collections')}</a></li>
			<li aria-current="page">{name}</li>
		</ol>
	</nav>
	<header class="page-head section-title">
		<div>
			<h1><span class="title-icon"><Icon name={spec.icon} /></span>{name}</h1>
			<p class="lead">{label(data.lang, `coll_${spec.slug}_body`)}</p>
		</div>
		<a class="btn btn-secondary" href={href(data.lang, `/contribute/${spec.slug}`)}><Icon name="plus" />{t('add_item')}</a>
	</header>

	<SearchForm lang={data.lang} query={data.q} path={base} placeholder={t('search_collection')} hint={false} />

	{#if !data.q}
		<RegionChips lang={data.lang} regions={data.regions} current={data.region} link={(id) => href(data.lang, `${base}${qs({ region: id, from: data.from })}`)} />
	{/if}

	<nav aria-label={t('alphabet_label')}>
		<ul class="alphabet">
			{#each QUBEE as l (l)}
				<li>
					<a href={href(data.lang, `${base}${qs({ from: l.toLowerCase(), region: data.region })}`)} aria-current={!data.q && letter === l ? 'true' : undefined}>{l}</a>
				</li>
			{/each}
		</ul>
	</nav>

	{#if spec.mapped}
		<p class="small"><a href={href(data.lang, '/map')}><Icon name="map" /> {t('see_map')} →</a></p>
	{/if}

	<section class="section-gap" aria-labelledby="results-heading">
		<div class="section-title">
			<h2 id="results-heading" class="h-sm">{heading}</h2>
			{#if data.q || letter || data.region}<a class="small" href={href(data.lang, base)}>{t('all_items')}</a>{/if}
		</div>

		{#if data.items.length === 0}
			<div class="empty">
				<Icon name={spec.icon} />
				<h3>{data.q ? t('no_results') : t('no_items')}</h3>
				<p>{data.q ? t('no_results_body') : t('no_items_body')}</p>
				<a class="btn" href={href(data.lang, `/contribute/${spec.slug}`)}><Icon name="plus" />{t('add_item')}</a>
			</div>
		{:else}
			<ul class={spec.riddle ? 'proverb-grid' : 'word-list'}>
				{#each data.items as item (item.id)}
					<li><WorkCard {item} lang={data.lang} url={href(data.lang, `${base}/${item.id}`)} /></li>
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
