<script lang="ts">
	import Icon, { type IconName } from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import { COLLECTIONS } from '#lib/collections.ts';
	import { QUBEE } from '#lib/qubee.ts';
	import { href, label, regionName, translator, type MessageKey } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const k = (s: string) => s as MessageKey;
	const n = (key: string) => (data.counts[key] ?? 0).toLocaleString(data.lang === 'en' ? 'en-GB' : 'om');
	const living = COLLECTIONS.filter((c) => !['riddle', 'folktale'].includes(c.id));
	const steps: { icon: IconName; n: 1 | 2 | 3 }[] = [
		{ icon: 'pen', n: 1 },
		{ icon: 'users', n: 2 },
		{ icon: 'shield', n: 3 }
	];
	const s = $derived(data.samples);
	const rec = $derived(data.audio[0]);
</script>

<Seo site={t('site_name')} description={t('hero_lead')} />

<section class="hero">
	<div class="container hero-grid">
		<div class="hero-inner">
			<span class="eyebrow eyebrow-icon"><Icon name="tree" />{t('hero_eyebrow')}</span>
			<h1>{t('hero_title')}</h1>
			<p class="lead">{t('hero_lead')}</p>
			<form class="search-box search-lg" method="GET" action={href(data.lang, '/search')} role="search">
				<Icon name="search" />
				<input type="search" name="q" placeholder={t('search_everything')} aria-label={t('search')} autocomplete="off" autocapitalize="off" spellcheck="false" lang="om" maxlength="100" />
				<button class="btn btn-lg"><Icon name="search" /><span>{t('search')}</span></button>
			</form>
			<nav class="qubee-row" aria-label={t('alphabet_label')}>
				<span class="meta">{t('browse_by_qubee')}</span>
				<ul class="alphabet alphabet-plain">
					{#each QUBEE as l (l)}<li><a href={href(data.lang, `/entries?from=${l.toLowerCase()}`)}>{l}</a></li>{/each}
				</ul>
			</nav>
		</div>

		<div class="hero-side">
			{#if data.featured}
				<article class="featured">
					<span class="eyebrow">{t('word_of_the_day')}</span>
					<a class="featured-link" href={href(data.lang, `/entries/${data.featured.id}`)}>
						<span class="featured-word" lang="om">{data.featured.headword}</span>
						{#if data.featured.part_of_speech}<span class="pos">{data.featured.part_of_speech}</span>{/if}
					</a>
					<span class="featured-def">{data.featured.summary}</span>
					{#if rec}
						<audio class="featured-audio" controls preload="none" src={`/media/${rec.id}`}></audio>
						<span class="meta">{t('spoken_by')} {rec.speaker ?? t('anonymous')}{#if rec.region} ({regionName(data.lang, rec.region)}){/if}</span>
					{/if}
				</article>
			{:else}
				<article class="featured">
					<span class="eyebrow">{t('word_of_the_day')}</span>
					<span class="featured-def">{t('no_daily')}</span>
					<a class="featured-more" href={href(data.lang, '/contribute')}>{t('add_word')} <Icon name="arrow" /></a>
				</article>
			{/if}
			<div class="mini-cards">
				{#if s.proverb}
					<a class="mini-card" href={href(data.lang, `/proverbs/${s.proverb.id}`)}>
						<span class="eyebrow">{t('proverb_of_the_day')}</span>
						<span class="mini-text" lang="om">{s.proverb.text}</span>
					</a>
				{/if}
				{#if s.riddle}
					<a class="mini-card mini-card-alt" href={href(data.lang, `/riddles/${s.riddle.id}`)}>
						<span class="eyebrow">{t('riddle_of_the_day')}</span>
						<span class="mini-text" lang="om">{s.riddle.title}</span>
					</a>
				{/if}
			</div>
		</div>
	</div>
</section>

{#if data.regions.length}
	<section class="region-band" aria-labelledby="regions-h">
		<div class="container">
			<h2 id="regions-h" class="eyebrow">{t('browse_by_region')}</h2>
			<ul class="chip-scroll plain-list">
				<li><a class="region-chip" href={href(data.lang, '/regions')} aria-current="true">{t('all_regions')}</a></li>
				{#each data.regions as r (r.id)}
					<li><a class="region-chip" href={href(data.lang, `/regions?region=${r.id}`)}>{regionName(data.lang, r)}</a></li>
				{/each}
			</ul>
		</div>
	</section>
{/if}

<section class="section">
	<div class="container">
		<div class="section-head section-head-left">
			<h2>{t('explore_title')}</h2>
			<p>{t('explore_body')}</p>
		</div>
		<div class="pillars">
			<article class="pillar pillar-dict">
				<h3>{t('dictionary')}</h3>
				<form class="search-box search-sm" method="GET" action={href(data.lang, '/entries')} role="search">
					<Icon name="search" />
					<input type="search" name="q" placeholder={t('quick_search')} aria-label={t('search')} lang="om" maxlength="100" />
				</form>
				{#if s.word}
					<a class="pillar-sample" href={href(data.lang, `/entries/${s.word.id}`)}>
						<strong lang="om">{s.word.headword}</strong>{#if s.word.part_of_speech} <span class="pos">{s.word.part_of_speech}</span>{/if}
						<span class="small muted">{s.word.summary}</span>
					</a>
				{/if}
				<a class="pillar-more" href={href(data.lang, '/entries')}>{t('explore_words').replace('{n}', n('entry'))} <Icon name="arrow" /></a>
			</article>

			<article class="pillar pillar-proverb">
				<span class="eyebrow">{t('proverbs_sayings')}</span>
				<h3 lang="om">Mammaaksa</h3>
				{#if s.proverb}
					<a class="pillar-sample pillar-quote" href={href(data.lang, `/proverbs/${s.proverb.id}`)} lang="om">{s.proverb.text}</a>
				{/if}
				<a class="pillar-more" href={href(data.lang, '/proverbs')}>{t('browse_proverbs').replace('{n}', n('proverb'))} <Icon name="arrow" /></a>
			</article>

			<article class="pillar pillar-riddle">
				<span class="eyebrow">{t('coll_riddles')}</span>
				<h3 lang="om">Hiibboo</h3>
				{#if s.riddle}
					<a class="pillar-sample pillar-quote" href={href(data.lang, `/riddles/${s.riddle.id}`)} lang="om">{s.riddle.title}</a>
					<a class="btn btn-sm btn-soft" href={href(data.lang, `/riddles/${s.riddle.id}`)}><Icon name="eye" />{t('reveal_answer')}</a>
				{/if}
				<a class="pillar-more" href={href(data.lang, '/riddles')}>{t('play_solve').replace('{n}', n('riddle'))} <Icon name="arrow" /></a>
			</article>

			<article class="pillar pillar-tale">
				<span class="eyebrow">{t('coll_folktales')}</span>
				<h3 lang="om">Durdurii</h3>
				{#if s.tale}
					<a class="pillar-sample" href={href(data.lang, `/folktales/${s.tale.id}`)}>
						<strong lang="om">{s.tale.title}</strong>
						{#if s.tale.region}<span class="small muted"><Icon name="map" size={12} /> {regionName(data.lang, s.tale.region)}</span>{/if}
					</a>
				{/if}
				<a class="pillar-more" href={href(data.lang, '/folktales')}>{t('listen_read').replace('{n}', n('folktale'))} <Icon name="arrow" /></a>
			</article>
		</div>
	</div>
</section>

<section class="section section-tight">
	<div class="container">
		<div class="section-head section-head-left">
			<h2>{t('living_culture')}</h2>
			<p>{t('living_culture_body')}</p>
		</div>
		<ul class="culture-grid plain-list">
			{#each living as c (c.id)}
				<li>
					<a class="culture-tile" href={href(data.lang, `/${c.slug}`)}>
						<span class="step-icon"><Icon name={c.icon} /></span>
						<span>
							<strong>{label(data.lang, `coll_${c.slug}`)}</strong>
							<small lang="om">{label(data.lang, `coll_${c.slug}_om`)} · {n(c.id)}</small>
						</span>
					</a>
				</li>
			{/each}
		</ul>

		<a class="paths-banner" href={href(data.lang, '/learn')}>
			<span class="step-icon"><Icon name="route" /></span>
			<span>
				<strong>{t('learner_paths_banner')}</strong>
				<small>{t('learner_paths_banner_body')}</small>
			</span>
			<Icon name="arrow" />
		</a>
	</div>
</section>

<section class="section band">
	<div class="container band-grid">
		<div>
			<h2>{t('principles_title')}</h2>
			<p class="band-lead">{t('how_title')}</p>
			<ol class="flow plain-list">
				{#each steps as st (st.n)}
					<li><span class="flow-n">{st.n}</span>{t(k(`step${st.n}_title`))}</li>
				{/each}
			</ol>
			<p class="band-action"><a class="btn btn-light" href={href(data.lang, '/policy')}>{t('policy')} <Icon name="arrow" /></a></p>
		</div>
		<ul class="principles principles-2">
			{#each [1, 2, 3, 4] as i (i)}
				<li>
					<h3>{t(k(`p${i}_title`))}</h3>
					<p>{t(k(`p${i}_body`))}</p>
				</li>
			{/each}
		</ul>
	</div>
</section>
