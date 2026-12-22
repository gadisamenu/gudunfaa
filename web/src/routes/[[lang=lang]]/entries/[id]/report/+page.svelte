<script lang="ts">
	import ReportForm from '#lib/ReportForm.svelte';
	import { translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
</script>

<ReportForm lang={data.lang} title={data.title} path={`/entries/${data.id}`} section={{ label: t('dictionary'), path: '/entries' }} {form} />
