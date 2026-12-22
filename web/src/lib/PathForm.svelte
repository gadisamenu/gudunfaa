<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import { errorMessage, translator, type Lang, type MessageKey } from '#lib/i18n.ts';
	import type { PathFormValues } from '#lib/server/learn.ts';

	let { lang, values, error }: { lang: Lang; values: PathFormValues; error?: { code: string; message?: string; status?: number } | null } = $props();
	const t = $derived(translator(lang));
</script>

<form class="form card" method="POST" action="?/save">
	{#if error}
		<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(lang, error.code, error.message, error.status)}</p></div>
	{/if}
	<div class="grid-2">
		<label class="field"><span class="field-label">{t('title')}</span><input name="title" value={values.title} required maxlength="120" /></label>
		<label class="field"><span class="field-label">{t('path_slug')}</span><input name="slug" value={values.slug} required pattern="[a-z0-9]+(-[a-z0-9]+)*" maxlength="60" /></label>
	</div>
	<label class="field"><span class="field-label">{t('summary')}</span><textarea name="summary" rows="2" maxlength="1000">{values.summary}</textarea></label>
	<div class="grid-3">
		<label class="field">
			<span class="field-label">{t('level')}</span>
			<select name="level">
				{#each ['beginner', 'intermediate', 'advanced'] as l (l)}<option value={l} selected={values.level === l}>{t(`level_${l}` as MessageKey)}</option>{/each}
			</select>
		</label>
		<label class="field">
			<span class="field-label">{t('status')}</span>
			<select name="status">
				<option value="draft" selected={values.status !== 'published'}>{t('draft')}</option>
				<option value="published" selected={values.status === 'published'}>{t('published')}</option>
			</select>
		</label>
		<label class="field"><span class="field-label">{t('order')}</span><input name="position" type="number" value={values.position} /></label>
	</div>
	<label class="field">
		<span class="field-label">{t('path_steps')}</span>
		<textarea name="steps" rows="10" class="mono" spellcheck="false" aria-describedby="steps-hint">{values.steps}</textarea>
		<span class="hint" id="steps-hint">{t('path_steps_hint')}</span>
	</label>
	<div class="form-actions"><button class="btn"><Icon name="check" />{t('save')}</button></div>
</form>
