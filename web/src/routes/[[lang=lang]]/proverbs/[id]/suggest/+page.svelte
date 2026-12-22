<script lang="ts">
	import ProverbForm from '#lib/ProverbForm.svelte';
	import Seo from '#lib/Seo.svelte';
	import { href, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const short = $derived(data.proverb.text.length > 60 ? data.proverb.text.slice(0, 57) + '…' : data.proverb.text);
</script>

<Seo site={t('site_name')} title={`${t('suggest_correction')} · ${short}`} noindex />

<div class="container page">
	<nav aria-label="Breadcrumb">
		<ol class="breadcrumb">
			<li><a href={href(data.lang, '/proverbs')}>{t('proverbs')}</a></li>
			<li><a href={href(data.lang, `/proverbs/${data.proverb.id}`)} lang="om">{short}</a></li>
			<li aria-current="page">{t('suggest_correction')}</li>
		</ol>
	</nav>
	<header class="page-head">
		<h1>{t('suggest_correction')}</h1>
		<p class="lead">{t('improve_body')}</p>
	</header>
	<ProverbForm lang={data.lang} regions={data.regions} values={form?.values ?? data.values} mode="change" error={form?.error} />
</div>
