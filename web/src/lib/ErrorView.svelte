<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import { href, translator, type Lang } from '#lib/i18n.ts';

	let { status, lang }: { status: number; lang: Lang } = $props();
	const t = $derived(translator(lang));
</script>

<svelte:head>
	<title>{status === 404 ? t('error_404_title') : t('error_title')} · {t('site_name')}</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<div class="container error-page">
	<div class="error-code">{status}</div>
	<h1>{status === 404 ? t('error_404_title') : t('error_title')}</h1>
	<p>{status === 404 ? t('error_404_body') : t('err_generic')}</p>
	<div class="form-actions">
		<a class="btn" href={href(lang, '/')}><Icon name="back" />{t('back_home')}</a>
		<a class="btn btn-secondary" href={href(lang, '/entries')}><Icon name="search" />{t('dictionary')}</a>
	</div>
</div>
