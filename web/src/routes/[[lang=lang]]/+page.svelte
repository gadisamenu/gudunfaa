<script lang="ts">
	import Icon, { type IconName } from '#lib/Icon.svelte';
	import PlacesMap from '#lib/PlacesMap.svelte';
	import Seo from '#lib/Seo.svelte';
	import { COLLECTIONS } from '#lib/collections.ts';
	import { QUBEE } from '#lib/qubee.ts';
	import { href, label, regionName, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const n = (key: string) => (data.counts[key] ?? 0).toLocaleString(data.lang === 'en' ? 'en-GB' : 'om');
	const rec = $derived(data.audio[0]);
	const core = ['riddle', 'folktale', 'song'];
	const cards: { path: string; name: string; body: string; icon: IconName; count?: string; alt?: boolean }[] = $derived([
		{ path: '/entries', name: t('dictionary'), body: t('coll_dictionary_body'), icon: 'book', count: n('entry') },
		{ path: '/proverbs', name: t('proverbs'), body: t('coll_proverbs_body'), icon: 'quote', count: n('proverb') },
		...COLLECTIONS.map((c) => ({
			path: `/${c.slug}`,
			name: label(data.lang, `coll_${c.slug}`),
			body: label(data.lang, `coll_${c.slug}_body`),
			icon: c.icon,
			count: n(c.id),
			alt: !core.includes(c.id)
		})),
		{ path: '/learn', name: t('learn'), body: t('learner_paths_banner_body'), icon: 'route', alt: true },
		{ path: '/open-data', name: t('open_data_title'), body: t('open_data_body'), icon: 'download', alt: true }
	]);
</script>

<Seo site={t('site_name')} description={t('hero_lead')} />

<section class="home-hero">
	<div class="container">
		<div class="hero-layout">
			<div class="hero-copy">
				<span class="badge badge-ok badge-plain">{t('governed_badge')}</span>
				<h1>{t('hero_title')}</h1>
				<p class="lead">{t('hero_lead')}</p>
				<form method="GET" action={href(data.lang, '/search')} role="search">
					<div class="search-box search-lg">
						<Icon name="search" />
						<input type="search" name="q" placeholder={t('search_everything')} aria-label={t('search')} autocomplete="off" autocapitalize="off" spellcheck="false" lang="om" maxlength="100" />
						<button class="btn"><Icon name="search" /><span>{t('search')}</span></button>
					</div>
					<p class="search-hint">{t('search_hint')}</p>
				</form>
			</div>

			<article class="card promise">
				<h2>{t('promise_title')}</h2>
				<ul>
					<li><Icon name="shield" /><span><strong>{t('p2_title')}:</strong> {t('p2_body')}</span></li>
					<li><Icon name="trash" /><span><strong>{t('promise_removable')}:</strong> {t('promise_removable_body')}</span></li>
					<li><Icon name="users" /><span><strong>{t('p1_title')}:</strong> {t('p1_body')}</span></li>
				</ul>
				<a class="btn btn-block" href={href(data.lang, '/contribute')}>{t('contribute')}</a>
			</article>
		</div>

		<nav aria-label={t('alphabet_label')}>
			<ul class="qubee-strip">
				<li class="meta">{t('browse_by_qubee')}</li>
				{#each QUBEE as l (l)}<li><a href={href(data.lang, `/entries?from=${l.toLowerCase()}`)}>{l}</a></li>{/each}
			</ul>
		</nav>
	</div>
</section>

<section class="home-section" aria-labelledby="daily-h">
	<div class="container">
		<div class="home-head">
			<div>
				<h2 id="daily-h">{t('daily_title')}</h2>
				<p>{t('daily_body')}</p>
			</div>
			<a href={href(data.lang, '/learn')}>{t('all_paths')} →</a>
		</div>

		<div class="day-grid">
			<article class="card day-card">
				<div>
					<p class="day-label">{t('word_of_the_day')}</p>
					{#if data.featured}
						<a class="day-title" href={href(data.lang, `/entries/${data.featured.id}`)} lang="om">{data.featured.headword}</a>
						{#if data.featured.part_of_speech}<span class="pos">{data.featured.part_of_speech}</span>{/if}
						<p class="day-text">{data.featured.summary}</p>
						{#if rec}
							<audio controls preload="none" src={`/media/${rec.id}`}></audio>
							<span class="meta">{t('spoken_by')} {rec.speaker ?? t('anonymous')}{#if rec.region}{' '}({regionName(data.lang, rec.region)}){/if}</span>
						{/if}
					{:else}
						<p class="day-text">{t('no_daily')}</p>
					{/if}
				</div>
				{#if data.featured}
					<a class="day-more" href={href(data.lang, `/entries/${data.featured.id}`)}>{t('see_meaning')} →</a>
				{:else}
					<a class="day-more" href={href(data.lang, '/contribute')}>{t('add_word')} →</a>
				{/if}
			</article>

			{#if data.proverb}
				<article class="card day-card">
					<div>
						<p class="day-label">{t('proverb_of_the_day')}</p>
						<a class="day-title" href={href(data.lang, `/proverbs/${data.proverb.id}`)} lang="om">“{data.proverb.text}”</a>
						<p class="day-text">{data.proverb.meaning}</p>
					</div>
					<a class="day-more" href={href(data.lang, '/proverbs')}>{t('all_proverbs')} →</a>
				</article>
			{/if}

			{#if data.riddle}
				<article class="card day-card">
					<div>
						<div class="day-top">
							<p class="day-label">{t('riddle_of_the_day')}</p>
							{#if data.riddle.region}<span class="meta">{regionName(data.lang, data.riddle.region)}</span>{/if}
						</div>
						<a class="day-title" href={href(data.lang, `/riddles/${data.riddle.id}`)} lang="om">“{data.riddle.title}”</a>
					</div>
					{#if data.answer}
						<details class="day-reveal">
							<summary>{t('reveal_answer')}</summary>
							<p lang="om">{data.answer}</p>
						</details>
					{:else}
						<a class="day-more" href={href(data.lang, `/riddles/${data.riddle.id}`)}>{t('reveal_answer')} →</a>
					{/if}
				</article>
			{/if}
		</div>
	</div>
</section>

<section class="home-section home-section-alt" aria-labelledby="coll-h">
	<div class="container">
		<div class="home-head">
			<div>
				<h2 id="coll-h">{t('collections')}</h2>
				<p>{t('collections_body')}</p>
			</div>
		</div>
		<ul class="coll-grid">
			{#each cards as c (c.path)}
				<li>
					<a class={['coll-card', c.alt && 'coll-alt']} href={href(data.lang, c.path)}>
						<span class="coll-top">
							<span class="coll-name"><Icon name={c.icon} />{c.name}</span>
							{#if c.count}<span class="coll-count">{c.count}</span>{/if}
						</span>
						<p>{c.body}</p>
					</a>
				</li>
			{/each}
		</ul>
	</div>
</section>

<section class="home-section" aria-labelledby="regions-h">
	<div class="container regions-layout">
		<div>
			<h2 id="regions-h">{t('browse_by_region')}</h2>
			<p>{t('regions_body')}</p>
			<ul class="region-pills">
				{#each data.regions as r (r.id)}
					<li><a class={{ 'is-diaspora': r.kind === 'diaspora' }} href={href(data.lang, `/regions?region=${r.id}`)}>{regionName(data.lang, r)}</a></li>
				{/each}
				<li><a href={href(data.lang, '/regions')}>{t('all_regions')}</a></li>
			</ul>
		</div>

		<article class="card map-card">
			<header>
				<h3>{t('map_title')}</h3>
				<a class="small" href={href(data.lang, '/map')}>{t('see_map')} →</a>
			</header>
			<PlacesMap lang={data.lang} points={data.points} compact />
			<p class="meta flush">{data.points.length ? t('map_note') : t('no_places_body')}</p>
		</article>
	</div>
</section>
