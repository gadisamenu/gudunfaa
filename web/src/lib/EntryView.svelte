<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import { regionName, translator, type Lang, type MessageKey } from '#lib/i18n.ts';
	import type { Entry } from '#lib/types.ts';
	import type { Snippet } from 'svelte';

	let {
		entry,
		lang,
		heading = 'h1',
		actions,
		media
	}: { entry: Entry; lang: Lang; heading?: 'h1' | 'h2'; actions?: Snippet; media?: Snippet } = $props();
	const t = $derived(translator(lang));
	const sub = $derived(heading === 'h1' ? 'h2' : 'h3');
</script>

<article class="entry">
	<header class="entry-hero">
		<div>
		<svelte:element this={heading} class="headword" lang="om">{entry.headword}</svelte:element>
		<div class="cluster cluster-sm">
			{#if entry.part_of_speech}<span class="pos">{entry.part_of_speech}</span>{/if}
			{#if entry.sharing === 'community'}
				<span class="badge badge-info">{t('community_only')}</span>
			{:else if entry.sharing === 'restricted'}
				<span class="badge badge-warn">{t('restricted')}</span>
			{/if}
		</div>
		</div>
		{@render actions?.()}
	</header>
	{@render media?.()}

	<section class="entry-section">
		<svelte:element this={sub}>{t('meanings')}</svelte:element>
		<ol class="senses">
			{#each entry.senses as sense, i (i)}
				<li class="sense">
					<span class="num" aria-hidden="true">{i + 1}</span>
					<div>
						{#if sense.region}<p class="sense-region flush">{regionName(lang, sense.region)}</p>{/if}
						<p class="sense-def" lang={sense.definition_lang}>{sense.definition}</p>
						<div class="sense-meta">
							<span class="chip">{sense.definition_lang === 'om' ? t('def_in_om') : t('def_in_en')}</span>
						</div>
						{#if sense.usage_note}<p class="usage"><strong>{t('usage_note')}:</strong> {sense.usage_note}</p>{/if}
						{#if sense.examples.length}
							<ul class="examples" aria-label={t('examples')}>
								{#each sense.examples as ex, j (j)}
									<li class="example">
										<span class="example-text" lang="om">{ex.text}</span>
										{#if ex.translation}<span class="example-tr">{ex.translation}</span>{/if}
										{#if ex.region}<span class="meta">{regionName(lang, ex.region)}</span>{/if}
									</li>
								{/each}
							</ul>
						{/if}
					</div>
				</li>
			{/each}
		</ol>
	</section>

	{#if entry.variants.length}
		<section class="entry-section">
			<svelte:element this={sub}>{t('variants')}</svelte:element>
			<ul class="variants">
				{#each entry.variants as v, i (i)}
					<li class="variant">
						<strong lang="om">{v.form}</strong>
						<p>{t(`kind_${v.kind}` as MessageKey)}{#if v.region} · {regionName(lang, v.region)}{/if}</p>
						{#if v.note}<p>{v.note}</p>{/if}
					</li>
				{/each}
			</ul>
		</section>
	{/if}
</article>
