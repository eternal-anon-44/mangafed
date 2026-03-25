import { json } from '@sveltejs/kit';

export async function GET({ params }) {
    const muId = params.id;
    
    try {
        // The Svelte server makes the request to MU (bypassing CORS!)
        const res = await fetch(`https://api.mangaupdates.com/v1/series/${muId}`);
        
        if (!res.ok) {
            return json({ error: "Failed to fetch from MU" }, { status: res.status });
        }
        
        const data = await res.json();
        
        // Pass the data back down to our frontend
        return json(data);
    } catch (error: any) {
        return json({ error: error.message }, { status: 500 });
    }
}