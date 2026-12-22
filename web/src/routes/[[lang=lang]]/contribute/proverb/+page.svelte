<script lang="ts">
	import ContributeTabs from '#lib/ContributeTabs.svelte';
	import ProverbForm from '#lib/ProverbForm.svelte';
	import Seo from '#lib/Seo.svelte';
	import { translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
</script>

<Seo site={t('site_name')} title={t('add_proverb')} description={t('contribute_proverb_lead')} />

<div class="container page">
	<header class="page-head">
		<span class="eyebrow">{t('contribute')}</span>
		<h1>{t('contribute_title')}</h1>
		<p class="lead">{t('contribute_lead')}</p>
	</header>
	<ContributeTabs lang={data.lang} current="proverb" />
	<ProverbForm lang={data.lang} regions={data.regions} values={form?.values ?? data.values} mode="new" error={form?.error} />
</div>
