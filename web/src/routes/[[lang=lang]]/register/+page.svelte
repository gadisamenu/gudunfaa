<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import Logo from '#lib/Logo.svelte';
	import Seo from '#lib/Seo.svelte';
	import { errorMessage, href, translator } from '#lib/i18n.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const t = $derived(translator(data.lang));
</script>

<Seo site={t('site_name')} title={t('register')} noindex />

<div class="container auth">
	<div class="auth-card">
		<div class="card">
			<div class="auth-head">
				<Logo />
				<h1>{t('register')}</h1>
				<p>{t('register_lead')}</p>
			</div>
			<form class="form" method="POST">
				{#if form?.code}
					<div class="alert alert-error" role="alert"><Icon name="alert" /><p>{errorMessage(data.lang, form.code)}</p></div>
				{/if}
				<label class="field">
					<span class="field-label">{t('display_name')}</span>
					<input name="display_name" value={form?.displayName ?? ''} required maxlength="80" autocomplete="nickname" />
				</label>
				<label class="field">
					<span class="field-label">{t('email')}</span>
					<input type="email" name="email" value={form?.email ?? ''} required autocomplete="email" />
				</label>
				<label class="field">
					<span class="field-label">{t('password')}</span>
					<input type="password" name="password" required minlength="10" maxlength="200" autocomplete="new-password" aria-describedby="pw-hint" />
					<span class="hint" id="pw-hint">{t('password_hint')}</span>
				</label>
				{#if data.next}<input type="hidden" name="next" value={data.next} />{/if}
				<button class="btn btn-block btn-lg">{t('register')}</button>
				<p class="hint text-center">
					<a href={href(data.lang, '/policy')}>{t('policy')}</a>
				</p>
			</form>
		</div>
		<p class="auth-foot">{t('have_account')} <a href={href(data.lang, data.next ? `/login?${new URLSearchParams({ next: data.next })}` : '/login')}>{t('sign_in')}</a></p>
	</div>
</div>
