<script lang="ts">
	import ConsentFields from '#lib/ConsentFields.svelte';
	import Icon from '#lib/Icon.svelte';
	import { byId } from '#lib/collections.ts';
	import { errorMessage, href, label, regionName, translator, type Lang, type MessageKey } from '#lib/i18n.ts';
	import type { Region } from '#lib/types.ts';
	import type { WorkFormValues } from '#lib/workForm.ts';

	let {
		lang,
		regions,
		values,
		mode,
		hasAudio = false,
		error
	}: {
		lang: Lang;
		regions: Region[];
		values: WorkFormValues;
		mode: 'new' | 'change';
		/** The work already has recordings, so the text may stay empty. */
		hasAudio?: boolean;
		error?: { code: string; message?: string; status?: number } | null;
	} = $props();
	const t = $derived(translator(lang));
	const spec = $derived(byId.get(values.collection)!);
	const riddle = $derived(!!spec.riddle);
	const k = (s: string) => s as MessageKey;
</script>

{#snippet opt()}<span class="opt">({t('optional')})</span>{/snippet}

<div class="with-aside">
	<form class="form" method="POST" enctype="multipart/form-data">
		{#if error}
			<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(lang, error.code, error.message, error.status)}</p></div>
		{/if}
		<input type="hidden" name="media" value={values.media.join(',')} />

		<section class="card form-card">
			<h2>{label(lang, `coll_${spec.slug}`)}</h2>
			{#if spec.subtypes.length}
				<label class="field">
					<span class="field-label">{t('kind')}</span>
					<select name="subtype">
						<option value="">{t('choose')}</option>
						{#each spec.subtypes as s (s)}
							<option value={s} selected={values.subtype === s}>{label(lang, `sub_${s}`)}</option>
						{/each}
					</select>
				</label>
			{/if}
			<label class="field">
				<span class="field-label">{riddle ? t('riddle') : t('title')}</span>
				{#if riddle}
					<textarea name="title" rows="2" required maxlength="500" lang="om" spellcheck="false" aria-describedby="title-hint">{values.title}</textarea>
				{:else}
					<input name="title" value={values.title} required maxlength="200" lang="om" aria-describedby="title-hint" />
				{/if}
				<span class="hint" id="title-hint">{riddle ? t('riddle_hint') : t('title_hint')}</span>
			</label>
			{#if riddle}
				<label class="field">
					<span class="field-label">{t('answer')}</span>
					<input name="answer" value={values.answer} required maxlength="500" lang="om" />
				</label>
			{:else}
				<label class="field">
					<span class="field-label">{t('summary')} {@render opt()}</span>
					<input name="summary" value={values.summary} maxlength="500" aria-describedby="summary-hint" />
					<span class="hint" id="summary-hint">{t('summary_hint')}</span>
				</label>
			{/if}
			<label class="field">
				<span class="field-label">{riddle ? t('explanation') : t('text')} {#if riddle || hasAudio || values.media.length}{@render opt()}{/if}</span>
				<textarea name="body" rows={riddle ? 3 : 12} maxlength="100000" lang={values.body_lang} aria-describedby="body-hint">{values.body}</textarea>
				<span class="hint" id="body-hint">{riddle ? t('explanation_hint') : t('text_hint')}</span>
			</label>
			<div class="grid-2">
				<label class="field">
					<span class="field-label">{t('written_in')}</span>
					<select name="body_lang">
						<option value="om" selected={values.body_lang === 'om'}>Afaan Oromoo</option>
						<option value="en" selected={values.body_lang === 'en'}>English</option>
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
			{#if !riddle}
				<label class="field">
					<span class="field-label">{t('work_translation')} {@render opt()}</span>
					<textarea name="translation" rows="5" maxlength="100000">{values.translation}</textarea>
				</label>
			{/if}
			<label class="field">
				<span class="field-label">{t('context')} {@render opt()}</span>
				<textarea name="context" rows="3" maxlength="5000" aria-describedby="context-hint">{values.context}</textarea>
				<span class="hint" id="context-hint">{t('context_hint')}</span>
			</label>
			{#if spec.mapped}
				<fieldset class="field fieldset-plain">
					<legend class="field-label">{t('location')} {@render opt()}</legend>
					<div class="grid-2">
						<label class="field">
							<span class="field-label">{t('latitude')}</span>
							<input name="lat" value={values.lat} inputmode="decimal" pattern="-?[0-9]+(\.[0-9]+)?" placeholder="9.03" />
						</label>
						<label class="field">
							<span class="field-label">{t('longitude')}</span>
							<input name="lon" value={values.lon} inputmode="decimal" pattern="-?[0-9]+(\.[0-9]+)?" placeholder="38.74" />
						</label>
					</div>
					<span class="hint">{t('location_hint')}</span>
				</fieldset>
			{/if}
			<label class="field">
				<span class="field-label">{t('linked_words')} {@render opt()}</span>
				<input name="words" value={values.words} lang="om" autocapitalize="off" spellcheck="false" aria-describedby="words-hint" />
				<span class="hint" id="words-hint">{t('linked_words_hint')}</span>
			</label>
		</section>

		<section class="card form-card audio-card">
			<h2><Icon name="volume" />{t('recording')}</h2>
			{#if values.media.length}
				<div class="alert alert-success"><Icon name="check" /><p>{t('recording_uploaded')} ({values.media.length})</p></div>
			{/if}
			<label class="upload">
				<Icon name="upload" />
				<span><strong>{t('upload_audio')}</strong><small>{t('upload_audio_hint')}</small></span>
				<input type="file" name="audio" accept="audio/*,.m4a,.mp3,.wav,.ogg,.opus,.flac,.aac,.amr,.3gp,.webm" />
			</label>
			<div class="grid-2">
				<label class="field">
					<span class="field-label">{t('recording_title')} {@render opt()}</span>
					<input name="audio_title" value={values.audio_title} maxlength="200" />
				</label>
				<label class="field">
					<span class="field-label">{t('speaker_name')}</span>
					<input name="speaker_name" value={values.speaker_name} maxlength="80" />
				</label>
				<label class="field">
					<span class="field-label">{t('speaker_credit')}</span>
					<select name="speaker_mode">
						<option value="named" selected={values.speaker_mode === 'named'}>{t('holder_named')}</option>
						<option value="anonymous" selected={values.speaker_mode === 'anonymous'}>{t('holder_anonymous')}</option>
					</select>
				</label>
				<label class="field">
					<span class="field-label">{t('speaker_consent')}</span>
					<select name="audio_consent_method">
						{#each ['self', 'spoken', 'written', 'recorded'] as m (m)}
							<option value={m} selected={values.audio_consent_method === m}>{t(k(`consent_${m}`))}</option>
						{/each}
					</select>
				</label>
				<label class="field">
					<span class="field-label">{t('consent_date')}</span>
					<input type="date" name="audio_consent_date" value={values.audio_consent_date} />
				</label>
			</div>
			<p class="hint flush">{t('recording_consent_hint')}</p>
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
					<li class="licence"><Icon name="check" /><span>{t(k(`work_guide_${n}`))}</span></li>
				{/each}
				<li class="licence"><Icon name="lock" /><span>{t('guide_4')}</span></li>
			</ul>
			<div class="divider"></div>
			<p class="small"><a href={href(lang, '/policy')}>{t('policy')} →</a></p>
		</section>
	</aside>
</div>
