<script lang="ts">
	import { regionName, translator, type Lang } from '#lib/i18n.ts';
	import type { Region } from '#lib/types.ts';

	let { lang, regions, current, link }: { lang: Lang; regions: Region[]; current: string; link: (id: string) => string } = $props();
	const t = $derived(translator(lang));
</script>

{#if regions.length}
	<nav class="region-chips" aria-label={t('browse_by_region')}>
		<ul class="chip-scroll plain-list">
			<li><a class="region-chip" href={link('')} aria-current={current === '' ? 'true' : undefined}>{t('all_regions')}</a></li>
			{#each regions as r (r.id)}
				<li><a class="region-chip" href={link(r.id)} aria-current={current === r.id ? 'true' : undefined}>{regionName(lang, r)}</a></li>
			{/each}
		</ul>
	</nav>
{/if}
