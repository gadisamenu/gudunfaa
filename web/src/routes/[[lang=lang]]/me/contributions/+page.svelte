<script lang="ts">
	import { itemPath } from '#lib/collections.ts';
	import Icon from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import { statusClass } from '#lib/status.ts';
	import { errorMessage, href, label, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const editable = (status: string) => status === 'pending' || status === 'changes_requested';
	const date = (s: string) => new Date(s).toLocaleDateString(data.lang === 'en' ? 'en-GB' : 'om', { dateStyle: 'medium' });
</script>

<Seo site={t('site_name')} title={t('my_contributions')} noindex />

<div class="container container-md page">
	<header class="page-head section-title">
		<div>
			<h1>{t('my_contributions')}</h1>
			<p class="lead">{t('my_lead')}</p>
		</div>
		<a class="btn" href={href(data.lang, '/contribute')}><Icon name="plus" />{t('add_word')}</a>
	</header>

	{#if data.submitted}<div class="alert alert-success" role="status"><Icon name="check" /><p>{t('submitted_ok')}</p></div>{/if}
	{#if form?.error}<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(data.lang, form.error.code)}</p></div>{/if}

	{#if data.items.length === 0}
		<div class="empty">
			<Icon name="archive" />
			<h3>{t('nothing_yet')}</h3>
			<p>{t('cta_body')}</p>
			<a class="btn" href={href(data.lang, '/contribute')}><Icon name="plus" />{t('add_word')}</a>
		</div>
	{:else}
		<ul class="item-list">
			{#each data.items as sub (sub.id)}
				<li class="item">
					<div class="item-top">
						<span class={sub.item_type !== 'entry' ? 'word proverb-quote' : 'word'} lang="om">{sub.title}</span>
						<span class="meta">{label(data.lang, `kind_${sub.kind}`)} · {date(sub.created_at)}</span>
						<span class="badges"><span class="badge {statusClass(sub.status)}">{label(data.lang, `status_${sub.status}`)}</span></span>
					</div>
					{#if sub.review_note}<p class="note-box"><strong>{t('reviewer_note')}:</strong> {sub.review_note}</p>{/if}
					{#if (sub.result_id && sub.status === 'approved') || editable(sub.status)}
						<div class="cluster cluster-sm">
							{#if sub.result_id && sub.status === 'approved'}
								<a class="btn btn-secondary btn-sm" href={href(data.lang, itemPath(sub.item_type, sub.result_id, sub.work?.collection))}><Icon name="eye" />{t('view')}</a>
							{/if}
							{#if editable(sub.status)}
								<a class="btn btn-secondary btn-sm" href={href(data.lang, `/contributions/${sub.id}/edit`)}><Icon name="edit" />{t('edit_resubmit')}</a>
								<form method="POST" action="?/withdraw">
									<input type="hidden" name="id" value={sub.id} />
									<button class="btn btn-ghost btn-sm">{t('withdraw')}</button>
								</form>
							{/if}
						</div>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</div>
