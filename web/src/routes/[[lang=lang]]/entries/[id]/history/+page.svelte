<script lang="ts">
	import HistoryPage from '#lib/HistoryPage.svelte';
	import { translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(translator(data.lang));
</script>

<HistoryPage lang={data.lang} title={data.title} path={`/entries/${data.id}`} section={{ label: t('dictionary'), path: '/entries' }} versions={data.versions} />
