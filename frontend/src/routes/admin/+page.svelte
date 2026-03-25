<script lang="ts">
	// Main Info
	let title = $state('');
	let titleRomaji = $state('');
	let titleJapanese = $state('');
	
	// Author Info
	let author = $state('');
	let authorRomaji = $state('');
	let authorJapanese = $state('');
	
	// Details
	let description = $state('');
	let mangaUpdatesId = $state('');
	let coverFiles = $state<FileList | null>(null);

	// Status
	let statusMessage = $state('');
	let isError = $state(false);
	let newMangaId = $state('');

	const API_URL = 'http://localhost:8081/api/v1';

	// Real Auto-Fetch from MangaUpdates API
	async function fetchMangaUpdates() {
		if (!mangaUpdatesId) {
			statusMessage = "Please enter a MangaUpdates ID or URL first.";
			isError = true;
			return;
		}
		
		statusMessage = "Querying MangaUpdates API...";
		isError = false;

		try {
			// If they pasted a full URL (e.g., https://www.mangaupdates.com/series/qwer123/name), extract just the ID
			let id = mangaUpdatesId.trim();
			const match = id.match(/series\/([a-zA-Z0-9]+)/);
			if (match) {
				id = match[1];
			}

			// Hit the official MU v1 API
			const res = await fetch(`/api/mu/${id}`);
			if (!res.ok) throw new Error("Series not found or API rejected the request.");
			const data = await res.json();

			// Auto-fill the fields!
			title = data.title || '';
			
			// Grab the primary author
			if (data.authors && data.authors.length > 0) {
				author = data.authors[0].author_name || '';
			}
			
			// Clean up the description (MU uses weird HTML tags sometimes, this strips them)
			let desc = data.description || '';
			desc = desc.replace(/<br>/g, '\n').replace(/<[^>]*>?/gm, ''); 
			description = desc;

			statusMessage = "Metadata pulled successfully! You can now edit or publish.";
		} catch (error: any) {
			console.error(error);
			statusMessage = "Failed to fetch from MU: " + error.message;
			isError = true;
		}
	}

	async function addManga(event: Event) {
		event.preventDefault();
		statusMessage = "Publishing to network...";
		isError = false;

		try {
			// Note: The Go API currently only expects title, description, and author.
			// The community will expand the Go models to accept the Romaji/Japanese fields and the Cover File hash!
			const res = await fetch(`${API_URL}/manga`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ title, description, author }) 
			});

			const data = await res.json();

			if (res.ok) {
				statusMessage = "Success! Manga series added to the federation.";
				newMangaId = data.manga.id;
			} else {
				throw new Error(data.error || "Failed to add manga");
			}
		} catch (error: any) {
			console.error(error);
			statusMessage = error.message;
			isError = true;
		}
	}
</script>

<div class="admin-container">
	<div class="nav">
		<a href="/">← Back to Reader</a>
		<span>MangaFed Node Admin</span>
	</div>

	<main>
		<h1>Add Manga Series</h1>
		
		<div class="auto-fetch-box">
			<label for="mu-id">Auto-Fill via MangaUpdates</label>
			<div class="mu-row">
				<input type="text" id="mu-id" bind:value={mangaUpdatesId} placeholder="e.g., 166 or URL" />
				<button type="button" class="btn-secondary" onclick={fetchMangaUpdates}>Fetch Data</button>
			</div>
		</div>

		<form onsubmit={addManga}>
			<div class="section-title">Series Titles</div>
			<div class="form-group">
				<label for="title">Main Title (English) *</label>
				<input type="text" id="title" bind:value={title} required placeholder="e.g., Berserk" />
			</div>
			<div class="form-row">
				<div class="form-group half">
					<label for="title-romaji">Romaji</label>
					<input type="text" id="title-romaji" bind:value={titleRomaji} placeholder="e.g., Beruseruku" />
				</div>
				<div class="form-group half">
					<label for="title-jp">Japanese</label>
					<input type="text" id="title-jp" bind:value={titleJapanese} placeholder="e.g., ベルセルク" />
				</div>
			</div>

			<div class="section-title">Mangaka</div>
			<div class="form-group">
				<label for="author">Main Name (English)</label>
				<input type="text" id="author" bind:value={author} placeholder="e.g., Kentaro Miura" />
			</div>
			<div class="form-row">
				<div class="form-group half">
					<label for="author-romaji">Romaji</label>
					<input type="text" id="author-romaji" bind:value={authorRomaji} />
				</div>
				<div class="form-group half">
					<label for="author-jp">Japanese</label>
					<input type="text" id="author-jp" bind:value={authorJapanese} />
				</div>
			</div>

			<div class="section-title">Details & Media</div>
			<div class="form-group">
				<label for="cover">Volume 1 Cover (Uploads to IPFS)</label>
				<input type="file" id="cover" accept="image/*" bind:files={coverFiles} class="file-input"/>
			</div>

			<div class="form-group">
				<label for="description">Synopsis</label>
				<textarea id="description" bind:value={description} rows="5" placeholder="What is this manga about?"></textarea>
			</div>

			<button type="submit" class="btn-primary">Add Series to Network</button>
		</form>

		{#if statusMessage}
			<div class="status {isError ? 'error' : 'success'}">
				<p>{statusMessage}</p>
				{#if newMangaId}
					<p class="uuid"><strong>Series UUID:</strong> {newMangaId}</p>
					<p><small>(Use this UUID in the API to upload chapters!)</small></p>
				{/if}
			</div>
		{/if}
	</main>
</div>

<style>
	.admin-container { background: #121212; color: #eee; min-height: 100vh; font-family: sans-serif; padding-bottom: 50px;}
	.nav { padding: 15px; background: #1e1e1e; display: flex; justify-content: space-between; border-bottom: 1px solid #333;}
	.nav a { color: #bb86fc; text-decoration: none; font-weight: bold; }
	
	main { max-width: 700px; margin: 40px auto; padding: 30px; background: #1e1e1e; border-radius: 8px; border: 1px solid #333; }
	h1 { margin-top: 0; margin-bottom: 25px; border-bottom: 2px solid #bb86fc; padding-bottom: 10px; display: inline-block;}
	
	.section-title { font-size: 1.2em; font-weight: bold; color: #bb86fc; margin: 25px 0 15px 0; border-bottom: 1px solid #333; padding-bottom: 5px;}
	
	.auto-fetch-box { background: #2a2a2a; padding: 15px; border-radius: 6px; margin-bottom: 30px; border: 1px dashed #555; }
	.mu-row { display: flex; gap: 10px; margin-top: 8px;}
	.mu-row input { flex: 1; margin: 0; }
	
	.form-group { margin-bottom: 15px; }
	.form-row { display: flex; gap: 15px; }
	.half { flex: 1; }
	
	label { display: block; margin-bottom: 6px; font-weight: 500; color: #ccc; font-size: 0.9em; }
	input[type="text"], textarea { width: 100%; padding: 10px; background: #2c2c2c; border: 1px solid #444; color: white; border-radius: 4px; box-sizing: border-box; }
	input[type="text"]:focus, textarea:focus { outline: none; border-color: #bb86fc; }
	
	.file-input { background: #2c2c2c; width: 100%; padding: 8px; border-radius: 4px; border: 1px solid #444; color: #ccc;}
	
	button { padding: 12px 20px; font-weight: bold; font-size: 15px; border-radius: 4px; cursor: pointer; border: none; transition: background 0.2s;}
	.btn-primary { width: 100%; background: #bb86fc; color: black; margin-top: 20px; font-size: 18px;}
	.btn-primary:hover { background: #9965f4; }
	.btn-secondary { background: #444; color: white; white-space: nowrap; }
	.btn-secondary:hover { background: #555; }
	
	.status { margin-top: 25px; padding: 15px; border-radius: 4px; }
	.success { background: rgba(3, 218, 198, 0.1); border: 1px solid #03dac6; color: #03dac6; }
	.error { background: rgba(207, 102, 121, 0.1); border: 1px solid #cf6679; color: #cf6679; }
	.uuid { font-family: monospace; font-size: 1.1em; background: #000; padding: 10px; border-radius: 4px; border: 1px solid #333;}
</style>