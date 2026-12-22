<script lang="ts">
	// Recordings of an item (F3). Plain <audio controls>: no JavaScript, and
	// preload="none" so nothing downloads until the listener presses play.
	import Icon from '#lib/Icon.svelte';
	import { regionName, translator, type Lang } from '#lib/i18n.ts';
	import type { Recording } from '#lib/types.ts';

	let { lang, items, heading = 'h2' }: { lang: Lang; items: Recording[]; heading?: 'h2' | 'h3' } = $props();
	const t = $derived(translator(lang));
	const duration = (ms?: number) => {
		if (!ms) return '';
		const s = Math.round(ms / 1000);
		return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
	};
</script>

{#if items.length}
	<section class="entry-section recordings" aria-label={t('recordings')}>
		<svelte:element this={heading}>{t('recordings')}</svelte:element>
		<ul class="plain-list stack">
			{#each items as r (r.id)}
				<li class="recording">
					<span class="recording-icon"><Icon name="volume" /></span>
					<div class="recording-body">
						<audio controls preload="none" src={`/media/${r.id}`}>
							<a href={`/media/${r.id}`}>{t('listen')}</a>
						</audio>
						<p class="meta flush">
							{#if r.title}<strong>{r.title}</strong> · {/if}
							{t('spoken_by')} {r.speaker ?? t('anonymous')}{#if r.region}{' '}({regionName(lang, r.region)}){/if}
							{#if r.duration_ms} · {duration(r.duration_ms)}{/if}
						</p>
					</div>
				</li>
			{/each}
		</ul>
	</section>
{/if}
