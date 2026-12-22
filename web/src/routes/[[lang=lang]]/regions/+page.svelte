<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import ProverbCard from '#lib/ProverbCard.svelte';
	import RegionChips from '#lib/RegionChips.svelte';
	import Seo from '#lib/Seo.svelte';
	import WordCard from '#lib/WordCard.svelte';
	import WorkCard from '#lib/WorkCard.svelte';
	import { COLLECTIONS } from '#lib/collections.ts';
	import { QUBEE } from '#lib/qubee.ts';
	import { href, label, regionName, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const current = $derived(data.regions.find((r) => r.id === data.region));
	const withRegion = (path: string, extra: Record<string, string> = {}) => {
		const p = new URLSearchParams({ ...(data.region && { region: data.region }), ...extra });
		return href(data.lang, p.size ? `${path}?${p}` : path);
	};
	const tabs = $derived([
		{ path: '/entries', text: t('dictionary') },
		{ path: '/proverbs', text: t('proverbs') },
		...COLLECTIONS.map((c) => ({ path: `/${c.slug}`, text: label(data.lang, `coll_${c.slug}`) }))
	]);
	const empty = $derived(!data.entries.length && !data.proverbs.length && data.works.every((w) => !w.items.length));
</script>

<Seo site={t('site_name')} title={current ? regionName(data.lang, current) : t('regions_title')} description={t('regions_lead')} />

<div class="container page">
	<header class="page-head">
		<h1>{t('regions_title')}</h1>
		<p class="lead">{t('regions_lead')}</p>
	</header>

	<nav class="underline-tabs" aria-label={t('collections')}>
		<a href={withRegion('/regions')} aria-current="page">{t('all')}</a>
		{#each tabs as tab (tab.path)}<a href={withRegion(tab.path)}>{tab.text}</a>{/each}
	</nav>

	<RegionChips lang={data.lang} regions={data.regions} current={data.region} link={(id) => href(data.lang, id ? `/regions?region=${id}` : '/regions')} />

	<nav aria-label={t('alphabet_label')}>
		<ul class="alphabet">
			{#each QUBEE as l (l)}
				<li><a href={withRegion('/entries', { from: l.toLowerCase() })}>{l}</a></li>
			{/each}
		</ul>
	</nav>

	{#if empty}
		<div class="empty section-gap">
			<Icon name="map" />
			<h3>{t('region_empty')}</h3>
			<p>{t('region_empty_body')}</p>
			<a class="btn" href={href(data.lang, '/contribute')}><Icon name="plus" />{t('start_contributing')}</a>
		</div>
	{/if}

	{#if data.entries.length}
		<section class="section-gap">
			<div class="section-title">
				<h2 class="h-sm"><Icon name="book" /> {t('dictionary')}</h2>
				<a class="small" href={withRegion('/entries')}>{t('see_all')} →</a>
			</div>
			<ul class="word-grid">
				{#each data.entries as item (item.id)}<li><WordCard {item} url={href(data.lang, `/entries/${item.id}`)} /></li>{/each}
			</ul>
		</section>
	{/if}

	{#if data.proverbs.length}
		<section class="section-gap">
			<div class="section-title">
				<h2 class="h-sm"><Icon name="quote" /> {t('proverbs')}</h2>
				<a class="small" href={withRegion('/proverbs')}>{t('see_all')} →</a>
			</div>
			<ul class="proverb-grid">
				{#each data.proverbs as item (item.id)}<li><ProverbCard {item} url={href(data.lang, `/proverbs/${item.id}`)} /></li>{/each}
			</ul>
		</section>
	{/if}

	{#each data.works as group (group.spec.id)}
		{#if group.items.length}
			<section class="section-gap">
				<div class="section-title">
					<h2 class="h-sm"><Icon name={group.spec.icon} /> {label(data.lang, `coll_${group.spec.slug}`)}</h2>
					<a class="small" href={withRegion(`/${group.spec.slug}`)}>{t('see_all')} →</a>
				</div>
				<ul class="proverb-grid">
					{#each group.items as item (item.id)}
						<li><WorkCard {item} lang={data.lang} url={href(data.lang, `/${group.spec.slug}/${item.id}`)} /></li>
					{/each}
				</ul>
			</section>
		{/if}
	{/each}
</div>
