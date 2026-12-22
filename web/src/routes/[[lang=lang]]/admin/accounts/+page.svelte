<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import { errorMessage, href, label, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const date = (s: string) => new Date(s).toLocaleDateString(data.lang === 'en' ? 'en-GB' : 'om', { dateStyle: 'medium' });
</script>

<Seo site={t('site_name')} title={t('admin_accounts')} noindex />

<form class="search-box" method="GET" role="search">
	<Icon name="search" />
	<input type="search" name="q" value={data.q} placeholder={t('search_accounts')} aria-label={t('search_accounts')} />
	<button class="btn"><span>{t('search')}</span></button>
</form>

{#if form?.error}
	<div class="alert alert-error section-gap" role="alert"><Icon name="alert" /><p>{errorMessage(data.lang, form.error.code, form.error.message, form.error.status)}</p></div>
{/if}

<ul class="item-list section-gap">
	{#each data.items as u (u.id)}
		<li class="item">
			<div class="item-top">
				<span class="word">{u.display_name}{#if u.id === data.me} <span class="muted">({t('you')})</span>{/if}</span>
				<span class="badges">
					<span class="badge badge-plain">{label(data.lang, `role_${u.role}`)}</span>
					{#if u.status === 'blocked'}<span class="badge badge-danger">{t('blocked')}</span>{/if}
				</span>
			</div>
			<span class="meta">{u.email} · {t('joined')} {date(u.created_at)}</span>
			{#if u.id !== data.me}
				<div class="cluster account-actions">
					<form class="cluster cluster-sm" method="POST" action="?/role">
						<input type="hidden" name="id" value={u.id} />
						<select name="role" aria-label={t('role')}>
							{#each ['contributor', 'reviewer', 'admin'] as r (r)}<option value={r} selected={u.role === r}>{label(data.lang, `role_${r}`)}</option>{/each}
						</select>
						<button class="btn btn-secondary btn-sm">{t('change_role')}</button>
					</form>
					<form class="cluster cluster-sm" method="POST" action="?/status">
						<input type="hidden" name="id" value={u.id} />
						{#if u.status === 'blocked'}
							<button class="btn btn-secondary btn-sm" name="status" value="active">{t('unblock')}</button>
						{:else}
							<input name="reason" placeholder={t('block_reason')} aria-label={t('block_reason')} maxlength="500" required />
							<button class="btn btn-danger btn-sm" name="status" value="blocked">{t('block')}</button>
						{/if}
					</form>
				</div>
			{/if}
		</li>
	{:else}
		<li class="empty"><Icon name="users" /><h3>{t('no_results')}</h3></li>
	{/each}
</ul>
{#if data.next_cursor}
	<nav class="pagination"><span></span><a class="btn btn-secondary" href={href(data.lang, `/admin/accounts?${new URLSearchParams({ q: data.q, cursor: data.next_cursor })}`)}>{t('next')}<Icon name="arrow" /></a></nav>
{/if}
