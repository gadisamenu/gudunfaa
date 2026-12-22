<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import { errorMessage, label, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const kinds = ['region', 'diaspora', 'other'];
	const created = $derived(form && 'create' in form ? form.create : null);
</script>

<Seo site={t('site_name')} title={t('admin_regions')} noindex />

<p class="meta">{t('regions_admin_lead')}</p>

{#if form?.error}
	<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(data.lang, form.error.code, form.error.message, form.error.status)}</p></div>
{:else if form && 'saved' in form}
	<div class="alert alert-success" role="status"><Icon name="check" /><p>{t('saved')}: {form.saved}</p></div>
{/if}

<div class="table-wrap card">
	<table class="table">
		<thead><tr><th>{t('region_id')}</th><th>Afaan Oromoo</th><th>English</th><th>{t('kind')}</th><th>{t('order')}</th><th></th></tr></thead>
		<tbody>
			{#each data.regions as r, i (r.id)}
				<tr>
					<td><code>{r.id}</code></td>
					<td><input form={`r-${r.id}`} name="name_om" value={r.name_om} required maxlength="80" aria-label="Afaan Oromoo" /></td>
					<td><input form={`r-${r.id}`} name="name_en" value={r.name_en} required maxlength="80" aria-label="English" /></td>
					<td>
						<select form={`r-${r.id}`} name="kind" aria-label={t('kind')}>
							{#each kinds as k (k)}<option value={k} selected={r.kind === k}>{label(data.lang, `region_kind_${k}`)}</option>{/each}
						</select>
					</td>
					<td><input form={`r-${r.id}`} name="sort" type="number" value={(i + 1) * 10} class="input-num" aria-label={t('order')} /></td>
					<td>
						<form id={`r-${r.id}`} method="POST" action="?/update">
							<input type="hidden" name="id" value={r.id} />
							<button class="btn btn-secondary btn-sm">{t('save')}</button>
						</form>
					</td>
				</tr>
			{/each}
		</tbody>
	</table>
</div>

<section class="card section-gap">
	<h2 class="card-title">{t('add_region')}</h2>
	<form class="form" method="POST" action="?/create">
		<div class="grid-3">
			<label class="field"><span class="field-label">{t('region_id')}</span><input name="id" value={created?.id ?? ''} required pattern="[a-z0-9]+(-[a-z0-9]+)*" maxlength="40" /></label>
			<label class="field"><span class="field-label">Afaan Oromoo</span><input name="name_om" value={created?.name_om ?? ''} required maxlength="80" /></label>
			<label class="field"><span class="field-label">English</span><input name="name_en" value={created?.name_en ?? ''} required maxlength="80" /></label>
			<label class="field">
				<span class="field-label">{t('kind')}</span>
				<select name="kind">{#each kinds as k (k)}<option value={k}>{label(data.lang, `region_kind_${k}`)}</option>{/each}</select>
			</label>
			<label class="field"><span class="field-label">{t('order')}</span><input name="sort" type="number" value={(data.regions.length + 1) * 10} /></label>
		</div>
		<p class="hint">{t('region_id_hint')}</p>
		<div class="form-actions"><button class="btn"><Icon name="plus" />{t('add_region')}</button></div>
	</form>
</section>
