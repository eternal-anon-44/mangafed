<script lang="ts">
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
	
	// Svelte 5 reactive page store
	let cid = $derived($page.params.cid as string);
	
	const IPFS_GATEWAY = 'http://localhost:8080/ipfs';

	// Use $state for reactive variables
	let pages = $state<string[]>([]);
	let hasMorePages = $state(true);
	let currentPage = $state(1);

	const pad = (num: number) => num.toString().padStart(2, '0');

	async function loadNextPage() {
		if (!hasMorePages) return;

		const imageUrl = `${IPFS_GATEWAY}/${cid}/${pad(currentPage)}.jpg`;
		
		try {
			const res = await fetch(imageUrl, { method: 'HEAD' });
			if (res.ok) {
				pages = [...pages, imageUrl];
				currentPage++;
				loadNextPage(); 
			} else {
				hasMorePages = false;
			}
		} catch (error) {
			console.error("IPFS Gateway missing file or unreachable:", error);
			hasMorePages = false;
		}
	}

	onMount(() => {
		loadNextPage();
	});
</script>

<div class="reader-container">
	<div class="nav">
		<a href="/">← Back to Manga List</a>
		<span>Hash: {cid?.substring(0, 10)}...</span>
	</div>

	<div class="pages">
		{#if pages.length === 0}
			<p>Connecting to IPFS swarm and resolving CID...</p>
		{:else}
			{#each pages as pageUrl}
				<img src={pageUrl} alt="Manga Page" loading="lazy" />
			{/each}
			
			{#if !hasMorePages}
				<div class="end-chapter">
					<h2>End of Chapter</h2>
				</div>
			{/if}
		{/if}
	</div>
</div>

<style>
	.reader-container { background: #000; color: #eee; min-height: 100vh; }
	.nav { padding: 15px; background: #111; display: flex; justify-content: space-between; position: sticky; top: 0; }
	.nav a { color: #bb86fc; text-decoration: none; font-weight: bold; }
	.pages { display: flex; flex-direction: column; align-items: center; padding-top: 20px; }
	img { max-width: 100%; height: auto; margin-bottom: 0; display: block; }
	.end-chapter { padding: 50px 0; text-align: center; color: #888; }
</style>