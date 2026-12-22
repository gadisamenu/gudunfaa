<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import { itemPath } from '#lib/collections.ts';
	import { href, label, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const filters = ['', 'review.', 'removal.', 'sharing.', 'report.', 'account.', 'region.', 'item.', 'backup.', 'export.', 'learn.'];
	const date = (s: string) => new Date(s).toLocaleString(data.lang === 'en' ? 'en-GB' : 'om', { dateStyle: 'short', timeStyle: 'short' });
	const tone = (action: string) =>
		/approve|restore|unblocked|done|created/.test(action) ? 'badge-ok' : /reject|purged|blocked|uphold|deleted/.test(action) ? 'badge-danger' : 'badge-info';
	const linkable = (type?: string) => type === 'entry' || type === 'proverb' || type === 'work';
</script>

<Seo site={t('site_name')} title={t('admin_audit')} noindex />

<form class="cluster cluster-sm audit-filter" method="GET">
	<label class="field field-inline">
		<span class="field-label">{t('filter')}</span>
		<select name="action">
			{#each filters as f (f)}<option value={f} selected={data.action === f}>{f ? label(data.lang, `audit_${f.slice(0, -1)}`) : t('all')}</option>{/each}
		</select>
	</label>
	<button class="btn btn-secondary btn-sm">{t('apply')}</button>
</form>
<p class="meta">{t('audit_lead')}</p>

{#if data.items.length === 0}
	<div class="empty"><Icon name="history" /><h3>{t('nothing_yet')}</h3></div>
{:else}
	<div class="table-wrap card">
		<table class="table">
			<thead><tr><th>{t('time')}</th><th>{t('action')}</th><th>{t('item')}</th><th>{t('actor')}</th></tr></thead>
			<tbody>
				{#each data.items as e (e.id)}
					<tr>
						<td class="nowrap"><time datetime={e.created_at}>{date(e.created_at)}</time></td>
						<td><span class={['badge', tone(e.action)]}>{e.action}</span></td>
						<td>
							{#if e.item_id && linkable(e.item_type) && e.item_title}
								<a href={href(data.lang, itemPath(e.item_type!, e.item_id, e.item_collection))} lang="om">{e.item_title}</a>
							{:else if e.item_type}
								<span class="meta">{label(data.lang, `item_${e.item_type}`)}</span>
							{/if}
						</td>
						<td>{e.actor_name}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
	{#if data.next_cursor}
		<nav class="pagination"><span></span><a class="btn btn-secondary" href={href(data.lang, `/admin/audit?${new URLSearchParams({ action: data.action, cursor: data.next_cursor })}`)}>{t('next')}<Icon name="arrow" /></a></nav>
	{/if}
{/if}
