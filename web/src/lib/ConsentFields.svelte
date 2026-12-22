<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import type { ConsentValues } from '#lib/consentForm.ts';
	import { translator, type Lang, type MessageKey } from '#lib/i18n.ts';

	// showSharing is off for corrections: they keep the item's current sharing.
	let { lang, values, showSharing }: { lang: Lang; values: ConsentValues; showSharing: boolean } = $props();
	const t = $derived(translator(lang));
	const levels = ['public', 'community', 'restricted'] as const;
	const k = (s: string) => s as MessageKey;
</script>

{#snippet opt()}<span class="opt">({t('optional')})</span>{/snippet}

<section class="card form-card">
	<h2>{t('section_sharing')}</h2>
	{#if showSharing}
		<fieldset class="field fieldset-plain">
			<legend class="field-label">{t('who_can_see')}</legend>
			<div class="choices">
				{#each levels as level (level)}
					<label class="choice">
						<input type="radio" name="sharing" value={level} checked={values.sharing === level} />
						<span class="choice-body">
							<strong>{t(k(`sharing_${level}`))}</strong>
							<small>{t(k(`sharing_${level}_desc`))}</small>
						</span>
					</label>
				{/each}
			</div>
		</fieldset>
	{/if}

	<fieldset class="field fieldset-plain">
		<legend class="field-label">{t('credit_me_as')}</legend>
		<div class="choices choices-row">
			{#each ['named', 'chosen_name', 'anonymous'] as m (m)}
				<label class="choice">
					<input type="radio" name="attribution_mode" value={m} checked={values.attribution_mode === m} />
					<span class="choice-body"><strong>{t(k(`attr_${m}`))}</strong></span>
				</label>
			{/each}
		</div>
	</fieldset>
	<label class="field">
		<span class="field-label">{t('chosen_name')} {@render opt()}</span>
		<input name="attribution_name" value={values.attribution_name} maxlength="80" />
	</label>

	<fieldset class="field fieldset-plain">
		<legend class="field-label">{t('licence')}</legend>
		<div class="choices">
			{#each ['cc-by-nc-sa-4.0', 'all-rights-reserved'] as licence (licence)}
				<label class="choice">
					<input type="radio" name="licence" value={licence} checked={values.licence === licence} />
					<span class="choice-body"><strong>{t(k(`licence_${licence}`))}</strong></span>
				</label>
			{/each}
		</div>
	</fieldset>

	<details class="disclosure disclosure-proxy" open={values.on_behalf}>
		<summary><Icon name="users" />{t('on_behalf')}</summary>
		<div class="disclosure-body">
			<p class="hint">{t('section_on_behalf_hint')} {t('holder_choice_note')}</p>
			<label class="checkbox"><input type="checkbox" name="on_behalf" checked={values.on_behalf} /> {t('on_behalf')}</label>
			<div class="grid-2">
				<label class="field">
					<span class="field-label">{t('holder_name')}</span>
					<input name="holder_name" value={values.holder.name} maxlength="80" />
				</label>
				<label class="field">
					<span class="field-label">{t('holder_credit')}</span>
					<select name="holder_attribution">
						<option value="named" selected={values.holder.attribution === 'named'}>{t('holder_named')}</option>
						<option value="anonymous" selected={values.holder.attribution === 'anonymous'}>{t('holder_anonymous')}</option>
					</select>
				</label>
				<label class="field">
					<span class="field-label">{t('relationship')}</span>
					<input name="holder_relationship" value={values.holder.relationship} maxlength="80" />
				</label>
				<label class="field">
					<span class="field-label">{t('consent_method')}</span>
					<select name="holder_consent_method">
						{#each ['spoken', 'written', 'recorded'] as m (m)}
							<option value={m} selected={values.holder.consent_method === m}>{t(k(`consent_${m}`))}</option>
						{/each}
					</select>
				</label>
				<label class="field">
					<span class="field-label">{t('consent_date')}</span>
					<input type="date" name="holder_consent_date" value={values.holder.consent_date} />
				</label>
			</div>
		</div>
	</details>
</section>

<section class="card form-card">
	<label class="field">
		<span class="field-label">{t('note_for_reviewers')} {@render opt()}</span>
		<textarea name="note" rows="3" maxlength="2000">{values.note}</textarea>
	</label>
</section>

