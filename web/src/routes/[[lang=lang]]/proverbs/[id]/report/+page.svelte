<script lang="ts">
	import ReportForm from '#lib/ReportForm.svelte';
	import { translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
</script>

<ReportForm lang={data.lang} title={data.title} path={`/proverbs/${data.id}`} section={{ label: t('proverbs'), path: '/proverbs' }} {form} />
