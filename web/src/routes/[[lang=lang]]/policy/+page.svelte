<script lang="ts">
	import DocPage from '#lib/DocPage.svelte';
	import { docs } from '#lib/content.ts';
	import { translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(translator(data.lang));
</script>

<DocPage doc={docs.policy[data.lang]} site={t('site_name')} eyebrow={t('site_name')} draft={t('draft_policy')} />
