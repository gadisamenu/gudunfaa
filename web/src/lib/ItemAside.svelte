<script lang="ts">
	// Sidebar of an item page: credits and licence, ways to improve it, its
	// history, reporting, and the visibility control for people credited on it (D5).
	import Icon from '#lib/Icon.svelte';
	import { errorMessage, href, translator, type Lang, type MessageKey } from '#lib/i18n.ts';
	import type { Credits, Sharing } from '#lib/types.ts';

	let {
		lang,
		credits,
		sharing,
		path,
		version,
		error
	}: {
		lang: Lang;
		credits: Credits;
		sharing: Sharing;
		/** The item's page path, e.g. /entries/<id>. */
		path: string;
		version?: number;
		error?: { code: string; message?: string; status?: number } | null;
	} = $props();
	const t = $derived(translator(lang));
	const credited = $derived(credits.credits.some((c) => c.mine));
	const levels = ['public', 'community', 'restricted'] as const;
	const sharingBadge = { public: 'badge-ok', community: 'badge-info', restricted: 'badge-warn' } as const;
</script>

<aside class="aside-sticky stack" aria-label={t('contributors')}>
	<section class="card">
		<p class="badge-row"><span class={['badge', sharingBadge[sharing]]}>{t(`sharing_${sharing}` as MessageKey)}</span></p>
		<h2 class="card-title">{t('contributors')}</h2>
		{#if credits.credits.length}
			<ul class="credit-list">
				{#each credits.credits as c, i (i)}
					<li class="credit">
						<span class="avatar" aria-hidden="true">{c.name ? c.name.charAt(0).toUpperCase() : '?'}</span>
						<span>
							{c.name ?? t('anonymous')}{#if c.mine}<span class="muted"> ({t('you')})</span>{/if}
							<small>{c.role === 'knowledge_holder' ? t('role_knowledge_holder') : t('role_contributor')}</small>
						</span>
					</li>
				{/each}
			</ul>
		{:else}
			<p class="meta">{t('no_credits')}</p>
		{/if}
		<div class="divider"></div>
		<p class="licence">
			<Icon name="licence" />
			<span><strong>{t('licence')}:</strong> {t(`licence_${credits.licence}` as MessageKey)}</span>
		</p>
	</section>

	<section class="card no-print">
		<h2 class="card-title">{t('improve_title')}</h2>
		<p class="small muted">{t('improve_body')}</p>
		<ul class="link-list plain-list">
			<li><a href={href(lang, `${path}/suggest`)}><Icon name="edit" />{t('suggest_correction')}</a></li>
			<li><a href={href(lang, `${path}/history`)}><Icon name="history" />{t('version_history')}{#if version}{' '}(v{version}){/if}</a></li>
			<li><a href={href(lang, `${path}/report`)}><Icon name="flag" />{t('report_problem')}</a></li>
			<li><a href={href(lang, `${path}/remove`)}><Icon name="shield" />{t('request_removal')}</a></li>
		</ul>
	</section>

	{#if credited}
		<section class="card no-print">
			<h2 class="card-title">{t('visibility')}</h2>
			<form class="form" method="POST" action="?/sharing">
				{#if error}
					<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(lang, error.code, error.message, error.status)}</p></div>
				{/if}
				<label class="field">
					<span class="field-label">{t('change_visibility')}</span>
					<select name="sharing">
						{#each levels as level (level)}
							<option value={level} selected={sharing === level}>{t(`sharing_${level}`)}</option>
						{/each}
					</select>
				</label>
				<button class="btn btn-secondary">{t('save')}</button>
			</form>
		</section>
	{/if}
</aside>
