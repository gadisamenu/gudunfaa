<script lang="ts">
	// Used only when the page layout itself fails, so it carries its own header.
	import '../app.css';
	import { page } from '$app/state';
	import ErrorView from '#lib/ErrorView.svelte';
	import Logo from '#lib/Logo.svelte';
	import { href, splitLang, translator } from '#lib/i18n.ts';

	const lang = $derived(splitLang(page.url.pathname).lang);
	const t = $derived(translator(lang));
</script>

<header class="site-header">
	<div class="container header-inner">
		<a class="brand" href={href(lang, '/')}>
			<Logo />
			<span class="brand-name">{t('site_name')}<small>{t('site_sub')}</small></span>
		</a>
	</div>
</header>
<main id="main"><ErrorView status={page.status} {lang} /></main>
