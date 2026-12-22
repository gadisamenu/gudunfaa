<script lang="ts">
	// Report a problem with an item to the admins (F19). Taking an item down
	// for consent reasons is a removal request instead, linked from here.
	import Icon from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import { errorMessage, href, translator, type Lang, type MessageKey } from '#lib/i18n.ts';

	let {
		lang,
		title,
		path,
		section,
		form
	}: {
		lang: Lang;
		title: string;
		path: string;
		section: { label: string; path: string };
		form?: { error?: { code: string; message?: string; status?: number }; values?: { reason?: string; details?: string } } | null;
	} = $props();
	const t = $derived(translator(lang));
	const reasons = ['wrong', 'offensive', 'sensitive', 'copyright', 'spam', 'other'];
	const short = $derived(title.length > 60 ? title.slice(0, 57) + '…' : title);
</script>

<Seo site={t('site_name')} title={`${t('report_problem')} · ${short}`} noindex />

<div class="container container-narrow page">
	<nav aria-label="Breadcrumb">
		<ol class="breadcrumb">
			<li><a href={href(lang, section.path)}>{section.label}</a></li>
			<li><a href={href(lang, path)} lang="om">{short}</a></li>
			<li aria-current="page">{t('report_problem')}</li>
		</ol>
	</nav>
	<header class="page-head">
		<h1>{t('report_problem')}</h1>
		<p class="lead">{t('report_lead')}</p>
	</header>

	<div class="alert alert-info"><Icon name="shield" /><p>{t('report_vs_removal')} <a href={href(lang, `${path}/remove`)}>{t('request_removal')}</a></p></div>

	<form class="card form" method="POST">
		{#if form?.error}
			<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(lang, form.error.code, form.error.message, form.error.status)}</p></div>
		{/if}
		<fieldset class="field fieldset-plain">
			<legend class="field-label">{t('reason')}</legend>
			<div class="choices">
				{#each reasons as r, i (r)}
					<label class="choice">
						<input type="radio" name="reason" value={r} required checked={form?.values?.reason ? form.values.reason === r : i === 0} />
						<span class="choice-body"><strong>{t(`report_${r}` as MessageKey)}</strong></span>
					</label>
				{/each}
			</div>
		</fieldset>
		<label class="field">
			<span class="field-label">{t('details')} <span class="opt">({t('optional')})</span></span>
			<textarea name="details" rows="4" maxlength="2000">{form?.values?.details ?? ''}</textarea>
		</label>
		<div class="form-actions">
			<button class="btn"><Icon name="flag" />{t('send_report')}</button>
			<a class="btn btn-ghost" href={href(lang, path)}><Icon name="back" />{t('back_to_item')}</a>
		</div>
	</form>
</div>
