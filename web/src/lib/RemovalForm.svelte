<script lang="ts">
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
		/** The item's headword or text. */
		title: string;
		/** The item's page, e.g. /entries/<id>. */
		path: string;
		/** Breadcrumb for the collection: label and list path. */
		section: { label: string; path: string };
		form?: { error?: { code: string; message?: string; status?: number }; values?: { relation?: string; reason?: string; details?: string } } | null;
	} = $props();
	const t = $derived(translator(lang));
	const relations = ['contributor', 'knowledge_holder', 'family', 'reviewer', 'other'];
	const reasons = ['consent_withdrawn', 'sensitive', 'incorrect', 'other'];
	const k = (s: string) => s as MessageKey;
	const short = $derived(title.length > 60 ? title.slice(0, 57) + '…' : title);
</script>

<Seo site={t('site_name')} title={`${t('request_removal')} · ${short}`} noindex />

<div class="container container-narrow page">
	<nav aria-label="Breadcrumb">
		<ol class="breadcrumb">
			<li><a href={href(lang, section.path)}>{section.label}</a></li>
			<li><a href={href(lang, path)} lang="om">{short}</a></li>
			<li aria-current="page">{t('request_removal')}</li>
		</ol>
	</nav>
	<header class="page-head">
		<h1>{t('removal_title')}: <span lang="om">{short}</span></h1>
	</header>

	<div class="alert alert-info"><Icon name="shield" /><p>{t('removal_explain')} <a href={href(lang, '/policy#removal')}>{t('policy')}</a></p></div>

	<form class="card form" method="POST">
		{#if form?.error}
			<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(lang, form.error.code, form.error.message, form.error.status)}</p></div>
		{/if}
		<fieldset class="field fieldset-plain">
			<legend class="field-label">{t('relation')}</legend>
			<div class="choices">
				{#each relations as r, i (r)}
					<label class="choice">
						<input type="radio" name="relation" value={r} required checked={form?.values?.relation ? form.values.relation === r : i === 0} />
						<span class="choice-body"><strong>{t(k(`rel_${r}`))}</strong></span>
					</label>
				{/each}
			</div>
		</fieldset>
		<label class="field">
			<span class="field-label">{t('reason')}</span>
			<select name="reason" required>
				{#each reasons as r (r)}
					<option value={r} selected={form?.values?.reason === r}>{t(k(`reason_${r}`))}</option>
				{/each}
			</select>
		</label>
		<label class="field">
			<span class="field-label">{t('details')} <span class="opt">({t('optional')})</span></span>
			<textarea name="details" rows="4" maxlength="2000">{form?.values?.details ?? ''}</textarea>
		</label>
		<div class="form-actions">
			<button class="btn"><Icon name="shield" />{t('request_removal')}</button>
			<a class="btn btn-ghost" href={href(lang, path)}><Icon name="back" />{t('view')}</a>
		</div>
	</form>
</div>
