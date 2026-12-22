<script lang="ts">
	import { page } from '$app/state';
	import ErrorView from '#lib/ErrorView.svelte';
	import { splitLang } from '#lib/i18n.ts';
</script>

<ErrorView status={page.status} lang={splitLang(page.url.pathname).lang} />
