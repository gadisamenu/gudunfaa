<script lang="ts">
	import EntryForm from '#lib/EntryForm.svelte';
	import Seo from '#lib/Seo.svelte';
	import { href, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
</script>

<Seo site={t('site_name')} title={`${t('suggest_correction')} · ${data.entry.headword}`} noindex />

<div class="container page">
	<nav aria-label="Breadcrumb">
		<ol class="breadcrumb">
			<li><a href={href(data.lang, '/entries')}>{t('dictionary')}</a></li>
			<li><a href={href(data.lang, `/entries/${data.entry.id}`)} lang="om">{data.entry.headword}</a></li>
			<li aria-current="page">{t('suggest_correction')}</li>
		</ol>
	</nav>
	<header class="page-head">
		<h1>{t('suggest_correction')}: <span lang="om">{data.entry.headword}</span></h1>
		<p class="lead">{t('improve_body')}</p>
	</header>
	<EntryForm lang={data.lang} regions={data.regions} values={form?.values ?? data.values} mode="change" error={form?.error} />
</div>
