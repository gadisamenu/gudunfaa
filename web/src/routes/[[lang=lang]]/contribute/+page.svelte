<script lang="ts">
	import ContributeTabs from '#lib/ContributeTabs.svelte';
	import EntryForm from '#lib/EntryForm.svelte';
	import Seo from '#lib/Seo.svelte';
	import { translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
</script>

<Seo site={t('site_name')} title={t('add_word')} description={t('contribute_lead')} />

<div class="container page">
	<header class="page-head">
		<span class="eyebrow">{t('contribute')}</span>
		<h1>{t('contribute_title')}</h1>
		<p class="lead">{t('contribute_lead')}</p>
	</header>
	<ContributeTabs lang={data.lang} current="word" />
	<EntryForm lang={data.lang} regions={data.regions} values={form?.values ?? data.values} mode="new" error={form?.error} />
</div>
