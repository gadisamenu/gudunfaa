<script lang="ts">
	import ConsentFields from '#lib/ConsentFields.svelte';
	import Icon from '#lib/Icon.svelte';
	import { blankExample, blankSense, blankVariant, type EntryFormValues } from '#lib/entryForm.ts';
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
		values: EntryFormValues;
		/** "change" hides sharing: a correction keeps the entry's current sharing. */
		mode: 'new' | 'change';
		error?: { code: string; message?: string; status?: number } | null;
	} = $props();

	const t = $derived(translator(lang));
	// One empty row more than filled, and at least two meanings/forms to start.
	const senses = $derived([...values.senses, blankSense(), ...(values.senses.length ? [] : [blankSense()])]);
	const variants = $derived([...values.variants, blankVariant(), ...(values.variants.length ? [] : [blankVariant()])]);
	const kinds = ['regional', 'dialect', 'spelling', 'script'] as const;
	const k = (s: string) => s as MessageKey;
</script>

{#snippet regionSelect(name: string, selected: string)}
	<select {name}>
		<option value="">{t('no_region')}</option>
		{#each regions as r (r.id)}
			<option value={r.id} selected={r.id === selected}>{regionName(lang, r)}</option>
		{/each}
	</select>
{/snippet}

{#snippet opt()}<span class="opt">({t('optional')})</span>{/snippet}

<div class="with-aside">
	<form class="form" method="POST">
		{#if error}
			<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(lang, error.code, error.message, error.status)}</p></div>
		{/if}

		<section class="card form-card">
			<h2>{t('section_word')}</h2>
			<div class="grid-2">
				<label class="field">
					<span class="field-label">{t('headword')}</span>
					<input name="headword" value={values.headword} required maxlength="100" lang="om" autocapitalize="off" spellcheck="false" />
				</label>
				<label class="field">
					<span class="field-label">{t('part_of_speech')} {@render opt()}</span>
					<input name="part_of_speech" value={values.part_of_speech} maxlength="40" />
				</label>
			</div>
		</section>

		<section class="card form-card">
			<h2>{t('section_meanings')}</h2>
			{#each senses as sense, i (i)}
				<fieldset class="subcard">
					<legend class="visually-hidden">{t('meaning')} {i + 1}</legend>
					<div class="subcard-head" aria-hidden="true"><span class="num">{i + 1}</span>{t('meaning')}</div>
					<label class="field">
						<span class="field-label">{t('definition')}</span>
						<textarea name="s{i}_def" rows="2" required={i === 0}>{sense.definition}</textarea>
					</label>
					<div class="grid-2">
						<label class="field">
							<span class="field-label">{t('written_in')}</span>
							<select name="s{i}_lang">
								<option value="om" selected={sense.definition_lang === 'om'}>Afaan Oromoo</option>
								<option value="en" selected={sense.definition_lang === 'en'}>English</option>
							</select>
						</label>
						<label class="field">
							<span class="field-label">{t('region')} {@render opt()}</span>
							{@render regionSelect(`s${i}_region`, sense.region_id)}
						</label>
					</div>
					<label class="field">
						<span class="field-label">{t('usage_note')} {@render opt()}</span>
						<input name="s{i}_note" value={sense.usage_note} />
					</label>
					{#each [...sense.examples, blankExample()] as ex, j (j)}
						<div class="example-row">
							<label class="field">
								<span class="field-label">{t('example')} {@render opt()}</span>
								<input name="s{i}_x{j}_text" value={ex.text} lang="om" />
							</label>
							<label class="field">
								<span class="field-label">{t('translation')} {@render opt()}</span>
								<input name="s{i}_x{j}_tr" value={ex.translation} />
							</label>
							<input type="hidden" name="s{i}_x{j}_region" value={ex.region_id} />
						</div>
					{/each}
				</fieldset>
			{/each}
			<p class="hint">{t('empty_row_hint')}</p>
		</section>

		<section class="card form-card">
			<h2>{t('variants')}</h2>
			<p class="hint">{t('section_variants_hint')}</p>
			{#each variants as v, i (i)}
				<fieldset class="subcard">
					<legend class="visually-hidden">{t('variant')} {i + 1}</legend>
					<div class="grid-3">
						<label class="field">
							<span class="field-label">{t('variant')}</span>
							<input name="v{i}_form" value={v.form} lang="om" />
						</label>
						<label class="field">
							<span class="field-label">{t('kind')}</span>
							<select name="v{i}_kind">
								{#each kinds as kind (kind)}
									<option value={kind} selected={v.kind === kind}>{t(k(`kind_${kind}`))}</option>
								{/each}
							</select>
						</label>
						<label class="field">
							<span class="field-label">{t('region')}</span>
							{@render regionSelect(`v${i}_region`, v.region_id)}
						</label>
					</div>
					<input type="hidden" name="v{i}_note" value={v.note} />
				</fieldset>
			{/each}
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
				{#each [1, 2, 3, 4] as n (n)}
					<li class="licence"><Icon name={n === 4 ? 'lock' : 'check'} /><span>{t(k(`guide_${n}`))}</span></li>
				{/each}
			</ul>
			<div class="divider"></div>
			<p class="small"><a href={href(lang, '/policy')}>{t('policy')} →</a></p>
		</section>
	</aside>
</div>
