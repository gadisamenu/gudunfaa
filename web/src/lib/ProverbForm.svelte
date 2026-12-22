<script lang="ts">
	import ConsentFields from '#lib/ConsentFields.svelte';
	import Icon from '#lib/Icon.svelte';
	import type { ProverbFormValues } from '#lib/proverbForm.ts';
	import { errorMessage, href, regionName, translator, type Lang, type MessageKey } from '#lib/i18n.ts';
	import type { Region } from '#lib/types.ts';

	let {
		lang,
		regions,
		values,
		mode,
		error
	}: {
		lang: Lang;
		regions: Region[];
		values: ProverbFormValues;
		mode: 'new' | 'change';
		error?: { code: string; message?: string; status?: number } | null;
	} = $props();
	const t = $derived(translator(lang));
	const k = (s: string) => s as MessageKey;
</script>

{#snippet opt()}<span class="opt">({t('optional')})</span>{/snippet}

<div class="with-aside">
	<form class="form" method="POST">
		{#if error}
			<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(lang, error.code, error.message, error.status)}</p></div>
		{/if}

		<section class="card form-card">
			<h2>{t('section_proverb')}</h2>
			<label class="field">
				<span class="field-label">{t('proverb')}</span>
				<textarea name="text" rows="2" required maxlength="300" lang="om" spellcheck="false" aria-describedby="text-hint">{values.text}</textarea>
				<span class="hint" id="text-hint">{t('proverb_hint')}</span>
			</label>
			<label class="field">
				<span class="field-label">{t('meaning')}</span>
				<textarea name="meaning" rows="3" required maxlength="2000" aria-describedby="meaning-hint">{values.meaning}</textarea>
				<span class="hint" id="meaning-hint">{t('meaning_hint')}</span>
			</label>
			<div class="grid-2">
				<label class="field">
					<span class="field-label">{t('written_in')}</span>
					<select name="meaning_lang">
						<option value="om" selected={values.meaning_lang === 'om'}>Afaan Oromoo</option>
						<option value="en" selected={values.meaning_lang === 'en'}>English</option>
					</select>
				</label>
				<label class="field">
					<span class="field-label">{t('region')} {@render opt()}</span>
					<select name="region_id">
						<option value="">{t('no_region')}</option>
						{#each regions as r (r.id)}
							<option value={r.id} selected={r.id === values.region_id}>{regionName(lang, r)}</option>
						{/each}
					</select>
				</label>
			</div>
			<label class="field">
				<span class="field-label">{t('literal')} {@render opt()}</span>
				<input name="literal" value={values.literal} maxlength="500" aria-describedby="literal-hint" />
				<span class="hint" id="literal-hint">{t('literal_hint')}</span>
			</label>
			<label class="field">
				<span class="field-label">{t('usage')} {@render opt()}</span>
				<textarea name="usage" rows="3" maxlength="2000" aria-describedby="usage-hint">{values.usage}</textarea>
				<span class="hint" id="usage-hint">{t('usage_hint')}</span>
			</label>
			<label class="field">
				<span class="field-label">{t('linked_words')} {@render opt()}</span>
				<input name="words" value={values.words} lang="om" autocapitalize="off" spellcheck="false" aria-describedby="words-hint" />
				<span class="hint" id="words-hint">{t('linked_words_hint')}</span>
			</label>
		</section>

		<ConsentFields {lang} {values} showSharing={mode === 'new'} />

		<div class="submit-bar">
			<button class="btn btn-lg"><Icon name="check" />{t('submit')}</button>
		</div>
	</form>

	<aside class="aside-sticky">
		<section class="card">
			<h2 class="card-title">{t('guide_title')}</h2>
			<ul class="tips">
				{#each [1, 2, 3] as n (n)}
					<li class="licence"><Icon name="check" /><span>{t(k(`proverb_guide_${n}`))}</span></li>
				{/each}
				<li class="licence"><Icon name="lock" /><span>{t('guide_4')}</span></li>
			</ul>
			<div class="divider"></div>
			<p class="small"><a href={href(lang, '/policy')}>{t('policy')} →</a></p>
		</section>
	</aside>
</div>
