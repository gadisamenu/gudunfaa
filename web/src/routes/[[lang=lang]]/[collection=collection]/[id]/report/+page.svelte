<script lang="ts">
	import ReportForm from '#lib/ReportForm.svelte';
	import { label } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
</script>

<ReportForm
	lang={data.lang}
	title={data.work.title}
	path={`/${data.spec.slug}/${data.work.id}`}
	section={{ label: label(data.lang, `coll_${data.spec.slug}`), path: `/${data.spec.slug}` }}
	{form}
/>
