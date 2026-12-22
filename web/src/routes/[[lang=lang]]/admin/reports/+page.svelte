<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import { itemPath } from '#lib/collections.ts';
	import { errorMessage, href, label, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const date = (s: string) => new Date(s).toLocaleString(data.lang === 'en' ? 'en-GB' : 'om', { dateStyle: 'medium', timeStyle: 'short' });
</script>

<Seo site={t('site_name')} title={t('admin_reports')} noindex />

<div class="section-title">
	<h2 class="h-sm">{t('admin_reports')} <span class="count">{data.open} {t('open')}</span></h2>
	<nav class="cluster cluster-sm" aria-label={t('status')}>
		{#each ['open', 'resolved', 'dismissed'] as s (s)}
			<a class="region-chip" href={href(data.lang, `/admin/reports?status=${s}`)} aria-current={data.status === s ? 'true' : undefined}>{label(data.lang, `report_status_${s}`)}</a>
		{/each}
	</nav>
</div>
<p class="meta">{t('reports_lead')}</p>

{#if form?.error}
	<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(data.lang, form.error.code, form.error.message, form.error.status)}</p></div>
{/if}

{#if data.items.length === 0}
	<div class="empty"><Icon name="flag" /><h3>{t('nothing_yet')}</h3></div>
{:else}
	<ul class="item-list">
		{#each data.items as r (r.id)}
			<li class="item">
				<div class="item-top">
					{#if r.item_id && r.item_type}
						{#if r.item_status === 'removed'}
							<span class="word">{t('item_gone')}</span>
						{:else}
							<a class="word" href={href(data.lang, itemPath(r.item_type, r.item_id, r.item_collection))} lang="om">{r.item_title}</a>
						{/if}
					{:else}
						<span class="word"><Icon name="user" /> {r.reported_user}</span>
					{/if}
					<span class="badges">
						<span class="badge badge-warn">{label(data.lang, `report_${r.reason}`)}</span>
						{#if r.item_status === 'hidden'}<span class="badge badge-plain">{label(data.lang, 'status_hidden')}</span>{/if}
					</span>
				</div>
				<span class="meta">{date(r.created_at)}</span>
				{#if r.details}<p class="note-box">{r.details}</p>{/if}
				{#if r.status === 'open'}
					<form class="form form-compact" method="POST" action="?/decide">
						<input type="hidden" name="id" value={r.id} />
						<label class="field">
							<span class="field-label">{t('what_was_done')}</span>
							<input name="note" maxlength="2000" required />
						</label>
						<div class="form-actions">
							<button class="btn btn-sm" name="action" value="resolve"><Icon name="check" />{t('resolve')}</button>
							<button class="btn btn-secondary btn-sm" name="action" value="dismiss">{t('dismiss')}</button>
							{#if r.item_id && r.item_type && r.item_status !== 'removed'}
								<a class="btn btn-ghost btn-sm" href={href(data.lang, `${itemPath(r.item_type, r.item_id, r.item_collection)}/remove`)}>{t('hide_item')}</a>
							{/if}
							{#if r.reported_user_id}
								<a class="btn btn-ghost btn-sm" href={href(data.lang, `/admin/accounts?q=${encodeURIComponent(r.reported_user ?? '')}`)}>{t('admin_accounts')}</a>
							{/if}
						</div>
					</form>
				{:else if r.resolution_note}
					<p class="meta"><strong>{label(data.lang, `report_status_${r.status}`)}:</strong> {r.resolution_note}</p>
				{/if}
			</li>
		{/each}
	</ul>
	{#if data.next_cursor}
		<nav class="pagination"><span></span><a class="btn btn-secondary" href={href(data.lang, `/admin/reports?${new URLSearchParams({ status: data.status, cursor: data.next_cursor })}`)}>{t('next')}<Icon name="arrow" /></a></nav>
	{/if}
{/if}
