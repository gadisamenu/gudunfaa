<script lang="ts">
	// Public version history (F14): when each version was made and by whom, as
	// credited. Old text is not shown, since a correction may have taken out
	// something that should not be public.
	import Icon from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import { href, translator, type Lang } from '#lib/i18n.ts';
	import type { Version } from '#lib/types.ts';

	let { lang, title, path, section, versions }: { lang: Lang; title: string; path: string; section: { label: string; path: string }; versions: Version[] } = $props();
	const t = $derived(translator(lang));
	const short = $derived(title.length > 60 ? title.slice(0, 57) + '…' : title);
	const ordered = $derived([...versions].sort((a, b) => b.version - a.version));
	const date = (iso: string) => new Date(iso).toLocaleDateString(lang === 'en' ? 'en-GB' : 'om-ET', { year: 'numeric', month: 'short', day: 'numeric' });
</script>

<Seo site={t('site_name')} title={`${t('version_history')} · ${short}`} noindex />

<div class="container container-narrow page">
	<nav aria-label="Breadcrumb">
		<ol class="breadcrumb">
			<li><a href={href(lang, section.path)}>{section.label}</a></li>
			<li><a href={href(lang, path)} lang="om">{short}</a></li>
			<li aria-current="page">{t('version_history')}</li>
		</ol>
	</nav>
	<header class="page-head">
		<h1>{t('version_history')}</h1>
		<p class="lead">{t('history_lead')}</p>
	</header>

	<ol class="timeline">
		{#each ordered as v, i (v.version)}
			<li class={['timeline-item', i === 0 && 'timeline-current']}>
				<span class="timeline-dot" aria-hidden="true">v{v.version}</span>
				<div>
					<p class="flush"><strong>{i === 0 ? t('version_current') : v.version === 1 ? t('version_first') : t('version_update')}</strong></p>
					<p class="meta flush">{v.by ?? t('anonymous')} · <time datetime={v.created_at}>{date(v.created_at)}</time></p>
				</div>
			</li>
		{/each}
	</ol>

	<p class="section-gap"><a class="btn btn-secondary" href={href(lang, path)}><Icon name="back" />{t('back_to_item')}</a></p>
</div>
