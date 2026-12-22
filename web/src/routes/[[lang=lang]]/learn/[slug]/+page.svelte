<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import { byId, itemPath } from '#lib/collections.ts';
	import { href, label, translator, type MessageKey } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const p = $derived(data.path);
	const pct = $derived(p.steps ? Math.round((p.done / p.steps) * 100) : 0);
	const kind = (type: string, collection?: string) =>
		type === 'entry' ? t('dictionary') : type === 'proverb' ? t('proverbs') : label(data.lang, `coll_${byId.get(collection as never)?.slug}`);
</script>

<Seo site={t('site_name')} title={p.title} description={p.summary} noindex={p.status !== 'published'} />

<div class="container container-md page">
	<nav aria-label="Breadcrumb">
		<ol class="breadcrumb">
			<li><a href={href(data.lang, '/learn')}>{t('learn')}</a></li>
			<li aria-current="page">{p.title}</li>
		</ol>
	</nav>
	<header class="page-head">
		<span class="badge badge-plain">{t(`level_${p.level}` as MessageKey)}</span>
		<h1>{p.title}</h1>
		{#if p.summary}<p class="lead">{p.summary}</p>{/if}
		{#if data.user}
			<div class="progress-row">
				<span class="progress"><span style={`width:${pct}%`}></span></span>
				<span class="meta">{p.done} / {p.steps} · {pct}%</span>
			</div>
		{:else}
			<p class="meta"><a href={href(data.lang, `/login?next=${encodeURIComponent(href(data.lang, `/learn/${p.slug}`))}`)}>{t('sign_in')}</a> {t('sign_in_to_track')}</p>
		{/if}
	</header>

	<ol class="path-steps">
		{#each p.items as s, i (s.id)}
			<li class={['path-step', s.done && 'is-done']}>
				<span class="path-n" aria-hidden="true">{#if s.done}<Icon name="check" />{:else}{i + 1}{/if}</span>
				<div class="path-step-body">
					<span class="meta">{kind(s.item_type, s.collection)}</span>
					<a class="path-step-title" href={href(data.lang, itemPath(s.item_type, s.item_id, s.collection))} lang="om">{s.title}</a>
					{#if s.note}<p class="small muted flush">{s.note}</p>{/if}
				</div>
				{#if data.user}
					<form method="POST" action="?/progress">
						<input type="hidden" name="step" value={s.id} />
						<input type="hidden" name="done" value={s.done ? 'false' : 'true'} />
						<button class={['btn', 'btn-sm', s.done ? 'btn-ghost' : 'btn-secondary']}>{s.done ? t('mark_not_done') : t('mark_done')}</button>
					</form>
				{/if}
			</li>
		{/each}
	</ol>
	{#if !p.items.length}<p class="meta">{t('no_steps')}</p>{/if}
</div>
