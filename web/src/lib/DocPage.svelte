<script lang="ts">
	import Icon from '#lib/Icon.svelte';
	import Seo from '#lib/Seo.svelte';
	import type { Doc } from '#lib/content.ts';

	let { doc, site, eyebrow, draft }: { doc: Doc; site: string; eyebrow: string; draft?: string } = $props();
</script>

<Seo {site} title={doc.title} description={doc.lead} />

<div class="container page">
	<header class="page-head">
		<span class="eyebrow">{eyebrow}</span>
		<h1>{doc.title}</h1>
		<p class="lead">{doc.lead}</p>
	</header>
	{#if draft}<div class="alert alert-info"><Icon name="info" /><p>{draft}</p></div>{/if}

	<div class="with-aside">
		<article class="prose">
			{#each doc.sections as s (s.id)}
				<section id={s.id}>
					<h2>{s.title}</h2>
					{#each s.body as p, i (i)}<p>{p}</p>{/each}
					{#if s.list}<ul>{#each s.list as li, i (i)}<li>{li}</li>{/each}</ul>{/if}
				</section>
			{/each}
		</article>
		<aside class="aside-sticky toc" aria-label={doc.title}>
			<ol>
				{#each doc.sections as s (s.id)}<li><a href="#{s.id}">{s.title}</a></li>{/each}
			</ol>
		</aside>
	</div>
</div>
