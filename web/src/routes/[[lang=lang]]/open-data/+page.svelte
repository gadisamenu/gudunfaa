<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import { href, translator, type MessageKey } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const k = (s: string) => s as MessageKey;
</script>

<Seo site={t('site_name')} title={t('open_data')} description={t('open_data_lead')} />

<div class="container container-narrow page">
	<header class="page-head">
		<span class="eyebrow">{t('open_export')}</span>
		<h1>{t('open_data')}</h1>
		<p class="lead">{t('open_data_lead')}</p>
	</header>
	<div class="card stack">
		<ul class="tips">
			{#each [1, 2, 3, 4] as n (n)}
				<li class="licence"><Icon name="check" /><span>{t(k(`open_data_${n}`))}</span></li>
			{/each}
		</ul>
		<p><a class="btn btn-accent" href="/exports/public"><Icon name="download" />{t('download_open_export')}</a></p>
		<p class="meta">{t('open_data_licence')} <a href={href(data.lang, '/policy')}>{t('policy')}</a></p>
	</div>
</div>
