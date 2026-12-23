<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import ItemAside from '#lib/ItemAside.svelte';
	import Seo from '#lib/Seo.svelte';
	import WorkView from '#lib/WorkView.svelte';
	import { href, label, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const w = $derived(data.work);
	const name = $derived(label(data.lang, `coll_${data.spec.slug}`));
	const short = $derived(w.title.length > 60 ? w.title.slice(0, 57) + '…' : w.title);
	const description = $derived([w.title, w.summary].filter(Boolean).join(' · ').slice(0, 200));
</script>

<Seo site={t('site_name')} title={short} {description} noindex={w.sharing !== 'public'} />

<div class="container page">
	<nav aria-label="Breadcrumb">
		<ol class="breadcrumb">
			<li><a href={href(data.lang, '/')}>{t('home')}</a></li>
			<li><a href={href(data.lang, `/${data.spec.slug}`)}>{name}</a></li>
			<li aria-current="page" lang="om">{short}</li>
		</ol>
	</nav>

	{#if data.notice === 'sent'}
		<div class="alert alert-success" role="status"><Icon name="check" /><p>{t('notice_sent')}</p></div>
	{/if}

	<div class="with-aside">
		<WorkView work={w} lang={data.lang} recordings={data.audio} />
		<ItemAside lang={data.lang} credits={data.credits} sharing={w.sharing} version={w.version} versions={data.versions} path={`/${data.spec.slug}/${w.id}`} error={form?.error} />
	</div>
</div>
