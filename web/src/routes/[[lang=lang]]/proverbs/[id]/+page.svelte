<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import ItemAside from '#lib/ItemAside.svelte';
	import ProverbView from '#lib/ProverbView.svelte';
	import Recordings from '#lib/Recordings.svelte';
	import Seo from '#lib/Seo.svelte';
	import { href, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const p = $derived(data.proverb);
	const short = $derived(p.text.length > 60 ? p.text.slice(0, 57) + '…' : p.text);
</script>

<Seo site={t('site_name')} title={short} description={`${p.text} · ${p.meaning}`.slice(0, 200)} noindex={p.sharing !== 'public'} />

<div class="container page">
	<nav aria-label="Breadcrumb">
		<ol class="breadcrumb">
			<li><a href={href(data.lang, '/')}>{t('home')}</a></li>
			<li><a href={href(data.lang, '/proverbs')}>{t('proverbs')}</a></li>
			<li aria-current="page" lang="om">{short}</li>
		</ol>
	</nav>

	{#if data.notice === 'sent'}
		<div class="alert alert-success" role="status"><Icon name="check" /><p>{t('notice_sent')}</p></div>
	{/if}

	<div class="with-aside">
		<div>
			<ProverbView proverb={p} lang={data.lang} />
			<Recordings lang={data.lang} items={data.audio} />
		</div>
		<ItemAside lang={data.lang} credits={data.credits} sharing={p.sharing} version={p.version} versions={data.versions} path={`/proverbs/${p.id}`} error={form?.error} />
	</div>
</div>
