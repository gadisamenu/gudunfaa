<script lang="ts">
	import RemovalForm from '#lib/RemovalForm.svelte';
	import { translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
</script>

<RemovalForm
	lang={data.lang}
	title={data.proverb.text}
	path={`/proverbs/${data.proverb.id}`}
	section={{ label: t('proverbs'), path: '/proverbs' }}
	{form}
/>
