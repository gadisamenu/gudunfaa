<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import PathForm from '#lib/PathForm.svelte';
	import Seo from '#lib/Seo.svelte';
	import { href, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
</script>

<Seo site={t('site_name')} title={`${t('admin_learn')} · ${data.p.title}`} noindex />

<nav aria-label="Breadcrumb">
	<ol class="breadcrumb">
		<li><a href={href(data.lang, '/admin/learn')}>{t('admin_learn')}</a></li>
		<li aria-current="page">{data.p.title}</li>
	</ol>
</nav>
{#if data.saved && !form}
	<div class="alert alert-success" role="status"><Icon name="check" /><p>{t('saved')} · <a href={href(data.lang, `/learn/${data.p.slug}`)}>{t('view')}</a></p></div>
{/if}
<PathForm lang={data.lang} values={form && 'values' in form && form.values ? form.values : data.values} error={form?.error} />
<form class="section-gap" method="POST" action="?/delete">
	<button class="btn btn-danger btn-sm"><Icon name="trash" />{t('delete_path')}</button>
</form>
