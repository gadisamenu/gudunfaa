<script lang="ts">
	import HistoryPage from '#lib/HistoryPage.svelte';
	import { label } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<HistoryPage
	lang={data.lang}
	title={data.work.title}
	path={`/${data.spec.slug}/${data.work.id}`}
	section={{ label: label(data.lang, `coll_${data.spec.slug}`), path: `/${data.spec.slug}` }}
	versions={data.versions}
/>
