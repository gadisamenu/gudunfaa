<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import { errorMessage, href, label, translator } from '#lib/i18n.ts';
	import type { Run } from '#lib/types.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const date = (s: string) => new Date(s).toLocaleString(data.lang === 'en' ? 'en-GB' : 'om', { dateStyle: 'medium', timeStyle: 'short' });
	const size = (b?: number) => (b === undefined ? '' : b > 1e6 ? `${(b / 1e6).toFixed(1)} MB` : `${Math.max(1, Math.round(b / 1e3))} KB`);
	const lastBackup = $derived(data.backups.find((b) => b.status === 'done'));
	const tone = { done: 'badge-ok', running: 'badge-info', failed: 'badge-danger', withdrawn: 'badge-plain' } as const;
	const counts = (r: Run) => (r.counts ? Object.entries(r.counts).filter(([, n]) => n).map(([k, n]) => `${n} ${label(data.lang, `count_${k}`)}`).join(' · ') : '');
</script>

<Seo site={t('site_name')} title={t('admin_backups')} noindex />

{#if form?.error}
	<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(data.lang, form.error.code, form.error.message, form.error.status)}</p></div>
{:else if form && 'started' in form}
	<div class="alert alert-success" role="status"><Icon name="check" /><p>{t('job_started')}</p></div>
{/if}

<div class="grid-2">
	<section class="card">
		<h2 class="card-title">{t('backups')}</h2>
		<p class="small muted">{t('backups_lead')}</p>
		{#if lastBackup}
			<p class="badge-row"><span class="badge badge-ok"><Icon name="check" size={12} /> {t('last_verified_backup')}: {date(lastBackup.finished_at ?? lastBackup.created_at)}</span></p>
		{:else}
			<p class="badge-row"><span class="badge badge-warn">{t('no_backup_yet')}</span></p>
		{/if}
		<form method="POST" action="?/backup"><button class="btn btn-secondary"><Icon name="archive" />{t('backup_now')}</button></form>
	</section>
	<section class="card">
		<h2 class="card-title">{t('open_export')}</h2>
		<p class="small muted">{t('open_export_lead')}</p>
		<div class="cluster">
			<form method="POST" action="?/export"><input type="hidden" name="scope" value="public" /><button class="btn btn-accent"><Icon name="download" />{t('export_public')}</button></form>
			<form method="POST" action="?/export"><input type="hidden" name="scope" value="full" /><button class="btn btn-secondary">{t('export_full')}</button></form>
		</div>
		<p class="small"><a href="/exports/public">{t('latest_open_export')} →</a> · <a href={href(data.lang, '/open-data')}>{t('open_data')}</a></p>
	</section>
</div>

{#each [{ title: t('backups'), runs: data.backups }, { title: t('exports'), runs: data.exports }] as group (group.title)}
	<section class="section-gap">
		<h2 class="h-sm">{group.title}</h2>
		{#if group.runs.length === 0}
			<p class="meta">{t('nothing_yet')}</p>
		{:else}
			<div class="table-wrap card">
				<table class="table">
					<thead><tr><th>{t('time')}</th><th>{t('status')}</th><th>{t('details')}</th><th></th></tr></thead>
					<tbody>
						{#each group.runs as r (r.id)}
							<tr>
								<td class="nowrap">{date(r.created_at)}</td>
								<td>
									<span class={['badge', tone[r.status]]}>{label(data.lang, `run_${r.status}`)}</span>
									{#if r.scope}<span class="badge badge-plain">{label(data.lang, `scope_${r.scope}`)}</span>{/if}
									{#if r.verified}<span class="badge badge-ok">{t('verified')}</span>{/if}
								</td>
								<td class="small">{size(r.bytes)}{#if counts(r)} · {counts(r)}{/if}{#if r.error}<span class="danger-text"> {r.error}</span>{/if}</td>
								<td>{#if r.status === 'done'}<a class="btn btn-ghost btn-sm" href={href(data.lang, `/admin/exports/${r.id}`)}><Icon name="download" />{t('download')}</a>{/if}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}
	</section>
{/each}
