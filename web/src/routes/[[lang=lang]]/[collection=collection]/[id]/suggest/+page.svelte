<script lang="ts">
	import Seo from '#lib/Seo.svelte';
	import WorkForm from '#lib/WorkForm.svelte';
	import { href, label, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const path = $derived(`/${data.spec.slug}/${data.work.id}`);
	const short = $derived(data.work.title.length > 60 ? data.work.title.slice(0, 57) + '…' : data.work.title);
</script>

<Seo site={t('site_name')} title={`${t('suggest_correction')} · ${short}`} noindex />

<div class="container page">
	<nav aria-label="Breadcrumb">
		<ol class="breadcrumb">
			<li><a href={href(data.lang, `/${data.spec.slug}`)}>{label(data.lang, `coll_${data.spec.slug}`)}</a></li>
			<li><a href={href(data.lang, path)} lang="om">{short}</a></li>
			<li aria-current="page">{t('suggest_correction')}</li>
		</ol>
	</nav>
	<header class="page-head">
		<h1>{t('suggest_correction')}</h1>
		<p class="lead">{t('suggest_lead')}</p>
	</header>
	<WorkForm lang={data.lang} regions={data.regions} values={form?.values ?? data.values} mode="change" hasAudio={data.hasAudio} error={form?.error} />
</div>
