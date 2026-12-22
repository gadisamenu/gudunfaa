<script lang="ts">
	import EntryForm from '#lib/EntryForm.svelte';
	import ProverbForm from '#lib/ProverbForm.svelte';
	import WorkForm from '#lib/WorkForm.svelte';
	import Icon from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import { href, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
</script>

<Seo site={t('site_name')} title={t('edit_resubmit')} noindex />

<div class="container page">
	<nav aria-label="Breadcrumb">
		<ol class="breadcrumb">
			<li><a href={href(data.lang, '/me/contributions')}>{t('my_contributions')}</a></li>
			<li aria-current="page">{t('edit_resubmit')}</li>
		</ol>
	</nav>
	<header class="page-head">
		<h1>{t('edit_resubmit')}</h1>
	</header>
	{#if data.sub.review_note}
		<div class="alert alert-warn"><Icon name="info" /><p><strong>{t('reviewer_note')}:</strong> {data.sub.review_note}</p></div>
	{/if}
	{#if data.workValues}
		<WorkForm
			lang={data.lang}
			regions={data.regions}
			values={form?.values && 'collection' in form.values ? form.values : data.workValues}
			mode={data.sub.kind === 'change_work' ? 'change' : 'new'}
			error={form?.error}
		/>
	{:else if data.proverbValues}
		<ProverbForm
			lang={data.lang}
			regions={data.regions}
			values={form?.proverbValues ?? data.proverbValues}
			mode={data.sub.kind === 'change_proverb' ? 'change' : 'new'}
			error={form?.error}
		/>
	{:else if data.values}
		<EntryForm
			lang={data.lang}
			regions={data.regions}
			values={form?.values && !('collection' in form.values) ? form.values : data.values}
			mode={data.sub.kind === 'change_entry' ? 'change' : 'new'}
			error={form?.error}
		/>
	{/if}
</div>
