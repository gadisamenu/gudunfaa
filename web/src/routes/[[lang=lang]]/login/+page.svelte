<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import Logo from '#lib/Logo.svelte';
	import Seo from '#lib/Seo.svelte';
	import { errorMessage, href, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
	const registerHref = $derived(href(data.lang, data.next ? `/register?${new URLSearchParams({ next: data.next })}` : '/register'));
</script>

<Seo site={t('site_name')} title={t('sign_in')} noindex />

<div class="container auth">
	<div class="auth-card">
		<div class="card">
			<div class="auth-head">
				<Logo />
				<h1>{t('sign_in')}</h1>
				<p>{t('login_lead')}</p>
			</div>
			<form class="form" method="POST">
				{#if form?.code}
					<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(data.lang, form.code)}</p></div>
				{/if}
				<label class="field">
					<span class="field-label">{t('email')}</span>
					<input type="email" name="email" value={form?.email ?? ''} required autocomplete="email" />
				</label>
				<label class="field">
					<span class="field-label">{t('password')}</span>
					<input type="password" name="password" required autocomplete="current-password" />
				</label>
				{#if data.next}<input type="hidden" name="next" value={data.next} />{/if}
				<button class="btn btn-block btn-lg">{t('sign_in')}</button>
			</form>
		</div>
		<p class="auth-foot">{t('no_account')} <a href={registerHref}>{t('register')}</a></p>
	</div>
</div>
