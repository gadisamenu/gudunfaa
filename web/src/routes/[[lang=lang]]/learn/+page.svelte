<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import PlacesMap from '#lib/PlacesMap.svelte';
	import Seo from '#lib/Seo.svelte';
	import { href, label, translator, type MessageKey } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const pct = (done: number, steps: number) => (steps ? Math.round((done / steps) * 100) : 0);
</script>

<Seo site={t('site_name')} title={t('learn_title')} description={t('learn_lead')} />

<div class="container page">
	<header class="page-head">
		<span class="eyebrow">{t('learn')}</span>
		<h1>{t('learn_title')}</h1>
		<p class="lead">{t('learn_lead')}</p>
	</header>

	<section>
		<h2 class="h-sm">{t('learner_paths')}</h2>
		{#if data.paths.length}
			<ul class="path-grid plain-list">
				{#each data.paths as p (p.id)}
					<li>
						<a class="card path-card" href={href(data.lang, `/learn/${p.slug}`)}>
							<span class="cluster cluster-sm">
								<span class="badge badge-plain">{t(`level_${p.level}` as MessageKey)}</span>
								{#if p.status === 'draft'}<span class="badge badge-warn">{t('draft')}</span>{/if}
							</span>
							<span class="path-title">{p.title}</span>
							{#if p.summary}<span class="small muted">{p.summary}</span>{/if}
							<span class="meta">{p.steps} {t('steps')}</span>
							{#if data.user}
								<span class="progress" role="img" aria-label={`${pct(p.done, p.steps)}%`}><span style={`width:${pct(p.done, p.steps)}%`}></span></span>
								<span class="meta">{pct(p.done, p.steps)}% {t('done')}</span>
							{/if}
						</a>
					</li>
				{/each}
			</ul>
		{:else}
			<div class="empty">
				<Icon name="route" />
				<h3>{t('no_paths')}</h3>
				<p>{t('no_paths_body')}</p>
			</div>
		{/if}
		{#if data.canReview}
			<p class="section-gap"><a class="btn btn-secondary" href={href(data.lang, '/admin/learn')}><Icon name="settings" />{t('manage_paths')}</a></p>
		{/if}
	</section>

	{#if data.daily && (data.daily.entry || data.daily.proverb || data.daily.riddle)}
		<section class="section-gap">
			<h2 class="h-sm">{t('today')}</h2>
			<ul class="daily-grid plain-list">
				{#if data.daily.entry}
					<li><a class="card daily-card" href={href(data.lang, `/entries/${data.daily.entry.id}`)}><span class="eyebrow">{t('word_of_the_day')}</span><span class="daily-main" lang="om">{data.daily.entry.headword}</span><span class="small muted">{data.daily.entry.summary}</span></a></li>
				{/if}
				{#if data.daily.proverb}
					<li><a class="card daily-card" href={href(data.lang, `/proverbs/${data.daily.proverb.id}`)}><span class="eyebrow">{t('proverb_of_the_day')}</span><span class="daily-main daily-quote" lang="om">{data.daily.proverb.text}</span></a></li>
				{/if}
				{#if data.daily.riddle}
					<li><a class="card daily-card" href={href(data.lang, `/riddles/${data.daily.riddle.id}`)}><span class="eyebrow">{t('riddle_of_the_day')}</span><span class="daily-main daily-quote" lang="om">{data.daily.riddle.title}</span></a></li>
				{/if}
			</ul>
		</section>
	{/if}

	<section class="section-gap">
		<div class="section-title">
			<h2 class="h-sm">{label(data.lang, 'coll_places')}</h2>
			<a class="small" href={href(data.lang, '/map')}>{t('see_map')} →</a>
		</div>
		<PlacesMap lang={data.lang} points={data.points} compact />
	</section>
</div>
