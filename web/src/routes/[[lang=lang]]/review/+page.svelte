<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import { errorMessage, href, label, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const date = (s: string) => new Date(s).toLocaleDateString(data.lang === 'en' ? 'en-GB' : 'om', { dateStyle: 'medium' });
	const tabs = $derived([
		{ id: 'pending', text: t('tab_pending'), n: data.counts.pending },
		{ id: 'changes_requested', text: t('tab_changes_requested'), n: data.counts.changes_requested },
		{ id: 'removals', text: t('removal_requests'), n: data.counts.removals }
	]);
	const quoteStyle = (type: string) => type === 'proverb' || type === 'work';
</script>

<Seo site={t('site_name')} title={t('review')} noindex />

<div class="container container-md page">
	<header class="page-head">
		<span class="eyebrow">{t('review_queue')}</span>
		<h1>{t('review_title')}</h1>
		<p class="lead">{t('review_lead')}</p>
	</header>

	<nav class="underline-tabs" aria-label={t('review_queue')}>
		{#each tabs as tab (tab.id)}
			<a href={href(data.lang, tab.id === 'pending' ? '/review' : `/review?tab=${tab.id}`)} aria-current={data.tab === tab.id ? 'page' : undefined}>
				{tab.text} <span class="count">{tab.n}</span>
			</a>
		{/each}
	</nav>

	{#if data.submissions}
		{#if data.submissions.items.length === 0}
			<div class="empty"><Icon name="inbox" /><h3>{t('nothing_yet')}</h3></div>
		{:else}
			<ul class="item-list">
				{#each data.submissions.items as sub (sub.id)}
					<li>
						<a class="item item-link" href={href(data.lang, `/review/submissions/${sub.id}`)}>
							<span class="item-top">
								<span class={quoteStyle(sub.item_type) ? 'word proverb-quote' : 'word'} lang="om">{sub.title}</span>
								<span class="badges">
									{#if sub.duplicate_of}<span class="badge badge-warn">{t('possible_duplicates')}</span>{/if}
									{#if sub.media?.length}<span class="badge badge-plain"><Icon name="volume" size={12} /> {sub.media.length}</span>{/if}
									{#if sub.work}<span class="badge badge-plain">{label(data.lang, `coll_one_${sub.work.collection}`)}</span>{/if}
									<span class="badge {sub.kind.startsWith('new_') ? 'badge-brand' : 'badge-accent'}">{label(data.lang, `kind_${sub.kind}`)}</span>
								</span>
							</span>
							<span class="meta">{t('submitted_by')} {sub.submitter_name} · {date(sub.created_at)}{#if sub.holder} · {t('on_behalf_short')}{/if}</span>
						</a>
					</li>
				{/each}
			</ul>
			{#if data.submissions.next_cursor}
				<nav class="pagination">
					<span></span>
					<a class="btn btn-secondary" href={href(data.lang, `/review?${new URLSearchParams({ tab: data.tab, cursor: data.submissions.next_cursor })}`)}>{t('next')}<Icon name="arrow" /></a>
				</nav>
			{/if}
		{/if}
	{/if}

	{#if data.removals}
		{#if form?.error}
			<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(data.lang, form.error.code, form.error.message, form.error.status)}</p></div>
		{/if}
		{#if data.removals.items.length === 0}
			<div class="empty"><Icon name="shield" /><h3>{t('nothing_yet')}</h3></div>
		{:else}
			<ul class="item-list">
				{#each data.removals.items as r (r.id)}
					<li class="item">
						<div class="item-top">
							<span class={quoteStyle(r.item_type) ? 'word proverb-quote' : 'word'} lang="om">{r.headword ?? r.item_id}</span>
							<span class="badges">
								{#if r.item_hidden}<span class="badge badge-warn">{label(data.lang, 'status_hidden')}</span>{/if}
								<span class="badge badge-plain">{label(data.lang, `item_${r.item_type}`)}</span>
								<span class="badge badge-plain">{label(data.lang, `reason_${r.reason}`)}</span>
							</span>
						</div>
						<span class="meta">{label(data.lang, `rel_${r.relation}`)} · {date(r.created_at)}{#if r.purge_after} · {t('purge_after')} {date(r.purge_after)}{/if}</span>
						{#if r.details}<p class="note-box">{r.details}</p>{/if}
						<form class="form form-compact" method="POST" action="?/removal">
							<input type="hidden" name="id" value={r.id} />
							<label class="field">
								<span class="field-label">{t('decision_note')}</span>
								<input name="note" maxlength="2000" />
							</label>
							<div class="form-actions">
								<button class="btn btn-sm" name="action" value="uphold"><Icon name="lock" />{t('uphold')}</button>
								<button class="btn btn-secondary btn-sm" name="action" value="reject">{t('reject')}</button>
								{#if data.isAdmin && r.item_hidden}
									<button class="btn btn-ghost btn-sm" name="action" value="restore">{t('restore')}</button>
								{/if}
							</div>
						</form>
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</div>
