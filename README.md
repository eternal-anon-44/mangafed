had a little too much adderall one night and made… whatever this is

# Mangafed

centralized manga sites are a dead end. aggregators are ad-riddled parasites, tachiyomi got nuked by kakao, and shueisha's lawyers inevitably DMCA every major hub to death.

we need something better. an open-source, federated, IPFS-backed engine for scanlators and archivists. no central server for corpos to kill. 

1. upload chapter `.zip`
2. Go backend extracts and pins images to a local IPFS node
3. server broadcasts ActivityPub JSON-LD with metadata + CIDs to the fediverse
4. SvelteKit frontend loads images direct from the P2P swarm
5. node bandwidth costs drop to literal**** zero

(*not literally, duh. idiot.)

stack is Go, Svelte 5, Postgres, and IPFS. 

just use docker:

```text
git clone [https://github.com/eternal-anon-44/mangafed.git](https://github.com/eternal-anon-44/mangafed.git)
cd mangafed
docker compose up --build -d
```

app is on http://localhost:5173. admin panel is at /admin to pull MU metadata and mint series.
do whatever the fuck you want with it.

