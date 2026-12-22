<script lang="ts">
	import EntryView from '#lib/EntryView.svelte';
	import Recordings from '#lib/Recordings.svelte';
	import Icon from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import ProverbView from '#lib/ProverbView.svelte';
	import WorkView from '#lib/WorkView.svelte';
	import { itemPath } from '#lib/collections.ts';
	import { inputToWork } from '#lib/workForm.ts';
	import { inputToEntry } from '#lib/entryForm.ts';
	import { inputToProverb } from '#lib/proverbForm.ts';
	import { statusClass } from '#lib/status.ts';
	import { errorMessage, href, label, translator, type MessageKey } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const sub = $derived(data.sub);
	const proposed = $derived(sub.entry ? inputToEntry(sub.entry, data.regions) : null);
	const proposedProverb = $derived(sub.proverb ? inputToProverb(sub.proverb, data.regions) : null);
	const proposedWork = $derived(sub.work ? inputToWork(sub.work, data.regions) : null);
	const sharing = $derived(sub.entry?.sharing ?? sub.proverb?.sharing ?? sub.work?.sharing ?? 'public');
	const ready = $derived(data.audio.filter((r) => r.status === 'ready'));
	// Reviewers may only restrict further (D5).
	const restrictOptions = $derived(
		(['community', 'restricted'] as const).filter((level) =>
			sharing === 'public' ? true : sharing === 'community' ? level === 'restricted' : false
		)
	);
	const short = $derived(sub.title.length > 60 ? sub.title.slice(0, 57) + '…' : sub.title);
	const when = $derived(
		new Date(sub.created_at).toLocaleString(data.lang === 'en' ? 'en-GB' : 'om', { dateStyle: 'medium', timeStyle: 'short' })
	);
	const credit = $derived(
		sub.attribution.mode === 'anonymous'
			? t('attr_anonymous')
			: sub.attribution.mode === 'chosen_name'
				? (sub.attribution.name ?? '')
				: sub.submitter_name
	);
</script>

<Seo site={t('site_name')} title={`${t('review')} · ${short}`} noindex />

<div class="container page">
	<nav aria-label="Breadcrumb">
		<ol class="breadcrumb">
			<li><a href={href(data.lang, '/review')}>{t('review')}</a></li>
			<li aria-current="page" lang="om">{short}</li>
		</ol>
	</nav>

	<header class="page-head">
		<div class="cluster cluster-sm badge-row">
			<span class="badge {sub.kind.startsWith('new_') ? 'badge-brand' : 'badge-accent'}">{label(data.lang, `kind_${sub.kind}`)}</span>
			<span class="badge {statusClass(sub.status)}">{label(data.lang, `status_${sub.status}`)}</span>
		</div>
		<h1 lang="om" class={{ 'proverb-heading': sub.item_type !== 'entry' }}>{sub.title}</h1>
		<p class="meta">{t('submitted_by')} <strong>{sub.submitter_name}</strong> · {when}</p>
	</header>

	{#if sub.duplicates?.length}
		<div class="alert alert-warn">
			<Icon name="alert" />
			<div>
				<p class="flush"><strong>{t('possible_duplicates')}</strong> ({t('similarity')} {Math.round(sub.duplicates[0].score * 100)}%)</p>
				<p class="flush small">
					{t('duplicate_check_body')}
					{#each sub.duplicates as d, i (d.id)}{#if i > 0}, {/if}<a href={href(data.lang, itemPath(sub.item_type, d.id, sub.work?.collection))} lang="om">{d.headword}</a> ({Math.round(d.score * 100)}%){/each}
				</p>
			</div>
		</div>
	{/if}

	<div class="with-aside">
		<div class="compare">
			{#if sub.current}
				<section class="compare-col">
					<header>{t('current_version')}</header>
					<div class="compare-body"><EntryView entry={sub.current} lang={data.lang} heading="h2" /></div>
				</section>
			{:else if sub.current_work}
				<section class="compare-col">
					<header>{t('current_version')} · v{sub.current_work.version}</header>
					<div class="compare-body"><WorkView work={sub.current_work} lang={data.lang} heading="h2" /></div>
				</section>
			{:else if sub.current_proverb}
				<section class="compare-col">
					<header>{t('current_version')}</header>
					<div class="compare-body"><ProverbView proverb={sub.current_proverb} lang={data.lang} heading="h2" /></div>
				</section>
			{/if}
			<section class="compare-col proposed">
				<header><Icon name="edit" size={16} />{t('proposed_version')}</header>
				<div class="compare-body">
					{#if proposed}<EntryView entry={proposed} lang={data.lang} heading="h2" />{/if}
					{#if proposedProverb}<ProverbView proverb={proposedProverb} lang={data.lang} heading="h2" />{/if}
					{#if proposedWork}<WorkView work={proposedWork} lang={data.lang} heading="h2" recordings={ready} />{/if}
					{#if !proposedWork && ready.length}<Recordings lang={data.lang} items={ready} heading="h3" />{/if}
					{#each data.audio.filter((r) => r.status !== 'ready') as r (r.id)}
						<p class="alert {r.status === 'failed' ? 'alert-error' : 'alert-info'}"><Icon name="volume" />{r.status === 'failed' ? t('recording_failed') : t('recording_processing')}{#if r.error} — {r.error}{/if}</p>
					{/each}
				</div>
			</section>
		</div>

		<aside class="aside-sticky stack">
			<section class="card">
				<h2 class="card-title">{t('submission_details')}</h2>
				<dl class="dl">
					<dt>{t('sharing')}</dt><dd>{t(`sharing_${sharing}` as MessageKey)}</dd>
					<dt>{t('licence')}</dt><dd>{t(`licence_${sub.licence}` as MessageKey)}</dd>
					<dt>{t('credit_me_as')}</dt><dd>{credit}</dd>
				</dl>
				{#if sub.holder}
					<div class="divider"></div>
					<h3 class="card-title">{t('knowledge_holder')}</h3>
					<dl class="dl">
						<dt>{t('holder_name')}</dt><dd>{sub.holder.name ?? t('anonymous')}</dd>
						<dt>{t('relationship')}</dt><dd>{sub.holder.relationship}</dd>
						<dt>{t('consent')}</dt><dd>{label(data.lang, `consent_${sub.holder.consent_method}`)} · {sub.holder.consent_date}</dd>
					</dl>
				{/if}
				{#if data.audio.length}
					<div class="divider"></div>
					<h3 class="card-title">{t('recordings')}</h3>
					<dl class="dl">
						{#each data.audio as r (r.id)}
							<dt>{r.speaker ?? t('anonymous')}</dt><dd>{label(data.lang, `consent_${r.consent_method}`)}{#if r.consent_date} · {r.consent_date}{/if}</dd>
						{/each}
					</dl>
				{/if}
				{#if sub.note}
					<div class="divider"></div>
					<p class="note-box"><strong>{t('note_for_reviewers')}:</strong> {sub.note}</p>
				{/if}
			</section>

			{#if sub.status === 'pending'}
				<section class="card">
					<h2 class="card-title">{t('decision')}</h2>
					<form class="form" method="POST">
						{#if form?.error}
							<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(data.lang, form.error.code, form.error.message, form.error.status)}</p></div>
						{/if}
						{#if sub.kind.startsWith('new_') && restrictOptions.length}
							<label class="field">
								<span class="field-label">{t('restrict_to')}</span>
								<select name="sharing">
									<option value="">{t('keep_as_submitted')}</option>
									{#each restrictOptions as level (level)}
										<option value={level}>{t(`sharing_${level}` as MessageKey)}</option>
									{/each}
								</select>
							</label>
						{/if}
						<label class="field">
							<span class="field-label">{t('decision_note')}</span>
							<textarea name="note" rows="3" maxlength="2000">{form?.note ?? ''}</textarea>
						</label>
						<div class="action-list">
							<button class="btn btn-block" name="action" value="approve"><Icon name="check" />{t('approve')}</button>
							<button class="btn btn-secondary btn-block" name="action" value="request_changes">{t('request_changes')}</button>
							<button class="btn btn-danger btn-block" name="action" value="reject">{t('reject')}</button>
						</div>
					</form>
				</section>
			{/if}
		</aside>
	</div>
</div>
