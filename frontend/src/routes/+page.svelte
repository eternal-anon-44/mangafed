<script lang="ts">
	import { onMount } from 'svelte';

	let recentChapters = $state<any[]>([]);
	let loading = $state(true);

	const API_URL = 'http://localhost:8081/api/v1';

	onMount(async () => {
		try {
			const res = await fetch(`${API_URL}/manga/00000000-0000-0000-0000-000000000000/chapters`);
			if (res.ok) {
				const data = await res.json();
				recentChapters = data || []; 
			}
		} catch (error) {
			console.error("Failed to fetch chapters from Go backend:", error);
		} finally {
			loading = false;
		}
	});
</script>

<main class="container">
	<h1>MangaFed Instance</h1>
	
	{#if loading}
		<p>Connecting to the federation network...</p>
	{:else if recentChapters.length === 0}
		<p>No chapters found in the database. (Upload one via the API first!)</p>
	{:else}
		<div class="grid">
			{#each recentChapters as chapter}
				<div class="card">
					<h3>Chapter {chapter.chapter_number}: {chapter.title}</h3>
					<p>CID: {chapter.ipfs_directory_hash.substring(0, 8)}...</p>
					<a href="/read/{chapter.ipfs_directory_hash}">Read Now</a>
				</div>
			{/each}
		</div>
	{/if}
</main>

<style>
	.container { max-width: 800px; margin: 0 auto; padding: 20px; font-family: sans-serif; color: #fff; }
	:global(body) { background-color: #121212; margin: 0; }
	.card { background: #1e1e1e; border: 1px solid #333; padding: 15px; margin-bottom: 10px; border-radius: 8px; }
	h1, h3, p { margin: 0 0 10px 0; }
	a { display: inline-block; background: #bb86fc; color: #000; padding: 8px 12px; text-decoration: none; border-radius: 4px; font-weight: bold; }
	a:hover { background: #9965f4; }
</style>