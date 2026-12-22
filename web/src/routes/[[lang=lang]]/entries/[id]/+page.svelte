<script lang="ts">
	import EntryView from '#lib/EntryView.svelte';
	import Icon from '#lib/Icon.svelte';
	import ItemAside from '#lib/ItemAside.svelte';
	import ProverbCard from '#lib/ProverbCard.svelte';
	import Recordings from '#lib/Recordings.svelte';
	import Seo from '#lib/Seo.svelte';
	import WorkCard from '#lib/WorkCard.svelte';
	import { itemPath } from '#lib/collections.ts';
	import { href, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const entry = $derived(data.entry);
	const description = $derived(
		[entry.headword, entry.part_of_speech, entry.senses[0]?.definition].filter(Boolean).join(' · ').slice(0, 200)
	);
	const used = $derived(data.usedIn.proverbs.length + data.usedIn.works.length);
</script>

<Seo site={t('site_name')} title={entry.headword} {description} noindex={entry.sharing !== 'public'} />

<div class="container page">
	<nav aria-label="Breadcrumb">
		<ol class="breadcrumb">
			<li><a href={href(data.lang, '/')}>{t('home')}</a></li>
			<li><a href={href(data.lang, '/entries')}>{t('dictionary')}</a></li>
			<li aria-current="page" lang="om">{entry.headword}</li>
		</ol>
	</nav>

	{#if data.notice === 'sent'}
		<div class="alert alert-success" role="status"><Icon name="check" /><p>{t('notice_sent')}</p></div>
	{/if}

	<div class="with-aside">
		<div>
			<EntryView {entry} lang={data.lang} />
			<Recordings lang={data.lang} items={data.audio} />
			{#if used}
				<section class="entry-section used-in">
					<h2>{t('used_in_archive')}</h2>
					<ul class="word-list">
						{#each data.usedIn.proverbs as p (p.id)}
							<li><ProverbCard item={p} url={href(data.lang, `/proverbs/${p.id}`)} /></li>
						{/each}
						{#each data.usedIn.works as w (w.id)}
							<li><WorkCard item={w} lang={data.lang} showCollection url={href(data.lang, itemPath('work', w.id, w.collection))} /></li>
						{/each}
					</ul>
				</section>
			{/if}
		</div>
		<ItemAside lang={data.lang} credits={data.credits} sharing={entry.sharing} version={entry.version} path={`/entries/${entry.id}`} error={form?.error} />
	</div>
</div>
