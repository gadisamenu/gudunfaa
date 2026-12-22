<script lang="ts">
	let { title, description, site, noindex = false }: { title?: string; description?: string; site: string; noindex?: boolean } = $props();
	const full = $derived(title ? `${title} · ${site}` : site);
</script>

<svelte:head>
	<title>{full}</title>
	<meta property="og:title" content={title ?? site} />
	{#if noindex}<meta name="robots" content="noindex, follow" />{/if}
	{#if description}
		<meta name="description" content={description} />
		<meta property="og:description" content={description} />
	{/if}
</svelte:head>
