<script lang="ts">
	import '../../app.css';
	import favicon from '#lib/assets/favicon.svg';
	import Icon, { type IconName } from '#lib/Icon.svelte';
	import { COLLECTIONS } from '#lib/collections.ts';
	import Logo from '#lib/Logo.svelte';
	import darkCss from '#lib/styles/dark.css?url';
	import { darkMedia, themes, type Theme } from '#lib/theme.ts';
	import { href, label, translator, type MessageKey } from '#lib/i18n.ts';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
	const t = $derived(translator(data.lang));
	const otherLang = $derived(data.lang === 'en' ? 'om' : 'en');

	const nav: { path: string; key: MessageKey }[] = [
		{ path: '/entries', key: 'dictionary' },
		{ path: '/proverbs', key: 'proverbs' }
	];
	const navEnd = $derived(
		[
			{ path: '/regions', key: 'regions' as MessageKey, show: true },
			{ path: '/learn', key: 'learn' as MessageKey, show: true },
			{ path: '/contribute', key: 'contribute' as MessageKey, show: true },
			{ path: '/review', key: 'review' as MessageKey, show: data.canReview }
		].filter((n) => n.show)
	);
	const collectionLinks = [
		...COLLECTIONS.map((c) => ({ path: `/${c.slug}`, key: `coll_${c.slug}`, icon: c.icon })),
		{ path: '/map', key: 'map_title', icon: 'map' as IconName }
	];
	const isAdmin = $derived(data.user?.role === 'admin');
	const current = (path: string) => (data.path === path || data.path.startsWith(path + '/') ? 'page' : undefined);
	const themeIcon = { light: 'sun', dark: 'moon', system: 'monitor' } as const;
	const themeLabel = (th: Theme) => t(`theme_${th}` as MessageKey);
	const inCollections = $derived(collectionLinks.some((c) => current(c.path)));
	const initial = $derived(data.user?.display_name.trim().charAt(0).toUpperCase() ?? '');
</script>

<svelte:head>
	<link rel="icon" href={favicon} type="image/svg+xml" />
	<link rel="canonical" href={data.origin + href(data.lang, data.path)} />
	<link rel="alternate" hreflang="om" href={data.origin + href('om', data.path)} />
	<link rel="alternate" hreflang="en" href={data.origin + href('en', data.path)} />
	<link rel="alternate" hreflang="x-default" href={data.origin + href('om', data.path)} />
	<link rel="stylesheet" href={darkCss} media={darkMedia(data.theme)} />
	<meta name="color-scheme" content={data.theme === 'system' ? 'light dark' : data.theme} />
	<meta name="theme-color" content="#141414" />
	<meta property="og:site_name" content={t('site_name')} />
	<meta property="og:type" content="website" />
	<meta property="og:locale" content={data.lang === 'en' ? 'en_GB' : 'om_ET'} />
	<meta property="og:url" content={data.origin + href(data.lang, data.path)} />
	<meta name="twitter:card" content="summary" />
</svelte:head>

<a class="skip-link" href="#main">{t('skip_to_content')}</a>

{#snippet brand()}
	<a class="brand" href={href(data.lang, '/')} aria-label={t('site_name')}>
		<Logo />
		<span class="brand-name">{t('site_name')}<small>{t('site_sub')}</small></span>
	</a>
{/snippet}

<div class="tricolor" aria-hidden="true"><span></span><span></span><span></span></div>
<header class="site-header">
	<div class="container header-inner">
		{@render brand()}

		<nav class="nav-main" aria-label={t('menu')}>
			{#each nav as n (n.path)}
				<a class="nav-link" href={href(data.lang, n.path)} aria-current={current(n.path)}>{t(n.key)}</a>
			{/each}
			<details class="dropdown nav-drop">
				<summary class="nav-link" aria-current={inCollections ? 'page' : undefined}>{t('collections')}<Icon name="menu" /></summary>
				<div class="dropdown-panel nav-panel">
					{#each collectionLinks as c (c.path)}
						<a class="dropdown-item" href={href(data.lang, c.path)}><Icon name={c.icon} />{label(data.lang, c.key)}</a>
					{/each}
				</div>
			</details>
			{#each navEnd as n (n.path)}
				<a class="nav-link" href={href(data.lang, n.path)} aria-current={current(n.path)}>{t(n.key)}</a>
			{/each}
		</nav>

		<div class="header-end">
			<span class="lang-seg" title={t('other_lang')}>
				{#if data.lang === 'om'}
					<span class="is-on">OM</span><a href={href('en', data.path)} hreflang="en" lang="en">EN<span class="visually-hidden"> — {t('other_lang')}</span></a>
				{:else}
					<a href={href('om', data.path)} hreflang="om" lang="om">OM<span class="visually-hidden"> — {t('other_lang')}</span></a><span class="is-on">EN</span>
				{/if}
			</span>

			<details class="dropdown theme-menu">
				<summary class="tool-btn" aria-label={t('theme')} title={t('theme')}><Icon name={themeIcon[data.theme]} /><span class="theme-label">{themeLabel(data.theme)}</span></summary>
				<form class="dropdown-panel" method="POST" action={href(data.lang, '/theme')}>
					<input type="hidden" name="next" value={href(data.lang, data.path)} />
					<p class="dropdown-title">{t('theme')}</p>
					{#each themes as th (th)}
						<button class="dropdown-item" name="theme" value={th} aria-pressed={data.theme === th}>
							<Icon name={themeIcon[th]} />{themeLabel(th)}
							{#if data.theme === th}<span class="dropdown-check"><Icon name="check" /></span>{/if}
						</button>
					{/each}
				</form>
			</details>

			<div class="header-auth">
				{#if data.user}
					<details class="dropdown">
						<summary class="avatar" aria-label={t('account')}>{initial}</summary>
						<div class="dropdown-panel">
							<div class="dropdown-head">
								<span class="meta">{t('signed_in_as')}</span>
								<strong>{data.user.display_name}</strong>
								<span class="meta">{data.user.email}</span>
							</div>
							<a class="dropdown-item" href={href(data.lang, '/me/contributions')}><Icon name="archive" />{t('my_contributions')}</a>
							<a class="dropdown-item" href={href(data.lang, '/contribute')}><Icon name="plus" />{t('contribute')}</a>
							{#if data.canReview}
								<a class="dropdown-item" href={href(data.lang, '/review')}><Icon name="inbox" />{t('review')}</a>
								<a class="dropdown-item" href={href(data.lang, isAdmin ? '/admin' : '/admin/learn')}><Icon name="shield" />{t('governance')}</a>
							{/if}
							<form method="POST" action={href(data.lang, '/logout')}>
								<button class="dropdown-item"><Icon name="logout" />{t('sign_out')}</button>
							</form>
						</div>
					</details>
				{:else}
					<a class="tool-btn tool-btn-lg" href={href(data.lang, '/login')}><Icon name="user" />{t('sign_in')}</a>
				{/if}
			</div>

			<details class="mobile-menu">
				<summary class="menu-toggle" aria-label={t('menu')}><Icon name="menu" /></summary>
				<nav class="mobile-panel" aria-label={t('menu')}>
					{#each [...nav, ...navEnd] as n (n.path)}
						<a class="nav-link" href={href(data.lang, n.path)} aria-current={current(n.path)}>{t(n.key)}</a>
					{/each}
					<a class="nav-link" href={href(data.lang, '/search')} aria-current={current('/search')}>{t('search')}</a>
					<p class="mobile-label">{t('collections')}</p>
					{#each collectionLinks as c (c.path)}
						<a class="nav-link" href={href(data.lang, c.path)} aria-current={current(c.path)}>{label(data.lang, c.key)}</a>
					{/each}
					<div class="divider"></div>
					<a class="nav-link" href={href(data.lang, '/about')} aria-current={current('/about')}>{t('about')}</a>
					{#if data.canReview}
						<a class="nav-link" href={href(data.lang, isAdmin ? '/admin' : '/admin/learn')} aria-current={current('/admin')}>{t('governance')}</a>
					{/if}
					<div class="divider"></div>
					{#if data.user}
						<p class="meta mobile-user">{t('signed_in_as')} <strong>{data.user.display_name}</strong></p>
						<a class="nav-link" href={href(data.lang, '/me/contributions')}>{t('my_contributions')}</a>
						<form method="POST" action={href(data.lang, '/logout')}>
							<button class="btn btn-secondary btn-block mobile-signout">{t('sign_out')}</button>
						</form>
					{:else}
						<div class="grid-2">
							<a class="btn btn-secondary" href={href(data.lang, '/login')}>{t('sign_in')}</a>
							<a class="btn" href={href(data.lang, '/register')}>{t('register')}</a>
						</div>
					{/if}
				</nav>
			</details>
		</div>
	</div>
</header>

<main id="main" tabindex="-1">
	{#if data.notice === 'hidden'}
		<div class="container notice-bar">
			<div class="alert alert-success" role="status"><Icon name="check" /><p>{t('removal_sent')}</p></div>
		</div>
	{/if}
	{@render children()}
</main>

<footer class="site-footer">
	<div class="container">
		<div class="footer-grid">
			<div class="footer-brand">
				{@render brand()}
				<p>{t('footer_blurb')} {t('footer_licence')}</p>
			</div>
			<div class="footer-col">
				<h2>{t('footer_archive')}</h2>
				<ul>
					<li><a href={href(data.lang, '/entries')}>{t('dictionary')}</a></li>
					<li><a href={href(data.lang, '/proverbs')}>{t('proverbs')}</a></li>
					<li><a href={href(data.lang, '/riddles')}>{t('coll_riddles')}</a></li>
					<li><a href={href(data.lang, '/folktales')}>{t('coll_folktales')}</a></li>
					<li><a href={href(data.lang, '/regions')}>{t('regions')}</a></li>
					<li><a href={href(data.lang, '/map')}>{t('map_title')}</a></li>
					<li><a href={href(data.lang, '/search')}>{t('search')}</a></li>
				</ul>
			</div>
			<div class="footer-col">
				<h2>{t('footer_governance')}</h2>
				<ul>
					<li><a href={href(data.lang, '/policy')}>{t('policy')}</a></li>
					<li><a href={href(data.lang, '/policy#removal')}>{t('request_removal')}</a></li>
					<li><a href={href(data.lang, '/about#review')}>{t('community_review')}</a></li>
					<li><a href={href(data.lang, '/contribute')}>{t('contribute')}</a></li>
					<li><a href={href(data.lang, '/about')}>{t('about')}</a></li>
					<li><a href={href(data.lang, '/policy')}>{t('privacy')}</a></li>
				</ul>
			</div>
			<div class="footer-col">
				<h2>{t('open_export')}</h2>
				<ul>
					<li><a href={href(data.lang, '/open-data')}>{t('open_data')}</a></li>
					<li><a href="/exports/public">{t('download_open_export')}</a></li>
					<li><a href={href(data.lang, '/learn')}>{t('learn')}</a></li>
					{#if data.user}
						<li><a href={href(data.lang, '/me/contributions')}>{t('my_contributions')}</a></li>
					{:else}
						<li><a href={href(data.lang, '/register')}>{t('register')}</a></li>
					{/if}
					<li><a href={href(otherLang, data.path)} hreflang={otherLang} lang={otherLang}>{t('other_lang')}</a></li>
				</ul>
			</div>
		</div>
		<div class="footer-bottom">
			<span>© {new Date().getFullYear()} {t('site_name')} — {t('site_sub')}</span>
			<span>{t('footer_made_for')}</span>
			<span class="tricolor" aria-hidden="true"><span></span><span></span><span></span></span>
		</div>
	</div>
</footer>
