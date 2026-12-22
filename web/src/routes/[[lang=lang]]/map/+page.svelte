<script lang="ts">
	import PlacesMap from '#lib/PlacesMap.svelte';
	import Seo from '#lib/Seo.svelte';
	import { translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(translator(data.lang));
</script>

<Seo site={t('site_name')} title={t('map_title')} description={t('map_lead')} />

<div class="container page">
	<header class="page-head">
		<h1>{t('map_title')}</h1>
		<p class="lead">{t('map_lead')}</p>
	</header>
	<PlacesMap lang={data.lang} points={data.points} />
</div>
