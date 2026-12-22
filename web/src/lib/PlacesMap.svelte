<script lang="ts">
	// Places and their stories (F31) on a plain coordinate grid. No borders or
	// basemap are drawn: borders are contested, and a grid avoids taking sides.
	// Pins are SVG links, so the map works without JavaScript.
	import Icon from '#lib/Icon.svelte';
	import { itemPath } from '#lib/collections.ts';
	import { href, label, regionName, translator, type Lang } from '#lib/i18n.ts';
	import type { MapPoint } from '#lib/types.ts';

	let { lang, points, compact = false }: { lang: Lang; points: MapPoint[]; compact?: boolean } = $props();
	const t = $derived(translator(lang));
	const W = 800;
	const H = 560;
	const pad = 1;
	// Default view: the Horn of Africa; widened to fit every point.
	const box = $derived.by(() => {
		let [minLon, maxLon, minLat, maxLat] = [33, 48, 3, 15];
		for (const p of points) {
			minLon = Math.min(minLon, p.location.lon - pad);
			maxLon = Math.max(maxLon, p.location.lon + pad);
			minLat = Math.min(minLat, p.location.lat - pad);
			maxLat = Math.max(maxLat, p.location.lat + pad);
		}
		return { minLon, maxLon, minLat, maxLat };
	});
	const x = (lon: number) => ((lon - box.minLon) / (box.maxLon - box.minLon)) * W;
	const y = (lat: number) => ((box.maxLat - lat) / (box.maxLat - box.minLat)) * H;
	const range = (a: number, b: number, step: number) => {
		const out: number[] = [];
		for (let v = Math.ceil(a / step) * step; v <= b; v += step) out.push(v);
		return out;
	};
	const step = $derived(box.maxLon - box.minLon > 40 ? 10 : 2);
	const shown = $derived(compact ? points.slice(0, 6) : points);
</script>

<div class={['map-layout', compact && 'map-compact']}>
	<figure class="map-figure card">
		<svg viewBox={`0 0 ${W} ${H}`} role="img" aria-label={t('map_title')}>
			<rect width={W} height={H} class="map-bg" />
			{#each range(box.minLon, box.maxLon, step) as lon (lon)}
				<line x1={x(lon)} x2={x(lon)} y1="0" y2={H} class="map-grid" />
				<text x={x(lon) + 4} y={H - 6} class="map-tick">{lon}°E</text>
			{/each}
			{#each range(box.minLat, box.maxLat, step) as lat (lat)}
				<line x1="0" x2={W} y1={y(lat)} y2={y(lat)} class="map-grid" />
				<text x="4" y={y(lat) - 4} class="map-tick">{lat}°N</text>
			{/each}
			{#each points as p (p.id)}
				<a href={href(lang, itemPath('work', p.id, p.collection))} id={p.id}>
					<title>{p.title}</title>
					<g class="map-pin" transform={`translate(${x(p.location.lon)} ${y(p.location.lat)})`}>
						<path d="M0 0c-6-8-10-13-10-18a10 10 0 0 1 20 0c0 5-4 10-10 18z" />
						<circle cy="-18" r="3.5" />
						<text x="13" y="-14" class="map-label">{p.title.length > 24 ? p.title.slice(0, 22) + '…' : p.title}</text>
					</g>
				</a>
			{/each}
		</svg>
		<figcaption class="meta">{t('map_note')}</figcaption>
	</figure>

	<div class="map-list">
		{#if points.length}
			<ul class="plain-list stack">
				{#each shown as p (p.id)}
					<li>
						<a class="map-item" href={href(lang, itemPath('work', p.id, p.collection))}>
							<Icon name="map" />
							<span><strong lang="om">{p.title}</strong><small>{label(lang, `coll_${itemPath('work', p.id, p.collection).split('/')[1]}`)}{#if p.region}{' · '}{regionName(lang, p.region)}{/if}</small></span>
						</a>
					</li>
				{/each}
			</ul>
		{:else}
			<div class="empty">
				<Icon name="map" />
				<h3>{t('no_places')}</h3>
				<p>{t('no_places_body')}</p>
				<a class="btn" href={href(lang, '/contribute/places')}><Icon name="plus" />{label(lang, 'add_places')}</a>
			</div>
		{/if}
	</div>
</div>
