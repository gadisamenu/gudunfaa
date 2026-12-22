<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import PathForm from '#lib/PathForm.svelte';
	import Seo from '#lib/Seo.svelte';
	import { href, translator, type MessageKey } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
</script>

<Seo site={t('site_name')} title={t('admin_learn')} noindex />

<p class="meta">{t('learn_admin_lead')}</p>
{#if data.paths.length}
	<ul class="item-list">
		{#each data.paths as p (p.id)}
			<li>
				<a class="item item-link" href={href(data.lang, `/admin/learn/${p.slug}`)}>
					<span class="item-top">
						<span class="word">{p.title}</span>
						<span class="badges">
							<span class={['badge', p.status === 'published' ? 'badge-ok' : 'badge-warn']}>{p.status === 'published' ? t('published') : t('draft')}</span>
							<span class="badge badge-plain">{t(`level_${p.level}` as MessageKey)}</span>
						</span>
					</span>
					<span class="meta">/{p.slug} · {p.steps} {t('steps')}</span>
				</a>
			</li>
		{/each}
	</ul>
{/if}

<section class="section-gap">
	<h2 class="h-sm"><Icon name="plus" /> {t('new_path')}</h2>
	<PathForm lang={data.lang} values={form?.values ?? data.values} error={form?.error} />
</section>
