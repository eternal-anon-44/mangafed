# MangaFed

A decentralized, federated, IPFS-backed manga network built to stop the DMCA whack-a-mole.

Centralized scanlation platforms are a dead end. Aggregators steal rips and plaster them with ads, Tachiyomi extensions get nuked by Kakao, and major hubs inevitably run out of server funds or get targeted by Shueisha's lawyers. 

MangaFed is the alternative. It is an open-source engine that allows scanlation groups and archivists to run their own lightweight, federated nodes. There is no central server to kill. 

### Architecture
1. **Decentralized Storage:** When a scanlator uploads a chapter `.zip`, the Go backend extracts it and pins the images directly to a local IPFS (Kubo) node. 
2. **Federation (ActivityPub):** The server generates a lightweight JSON-LD `Announce` activity containing the manga metadata and the IPFS CID, broadcasting it to other MangaFed nodes using the Fediverse protocols.
3. **P2P Reading:** The SvelteKit frontend fetches the IPFS hashes from the database and loads the images directly from the decentralized IPFS swarm. Bandwidth costs for node operators drop to near zero.

### Tech Stack
* **Backend:** Go (Gin Framework)
* **Frontend:** SvelteKit (Svelte 5 Runes)
* **Database:** PostgreSQL
* **Storage:** IPFS (Kubo)
* **Infrastructure:** Docker & Docker Compose

### Quickstart
You need Docker installed.

1. `git clone https://github.com/eternal-anon-44/mangafed.git`
2. `cd mangafed`
3. `docker compose up --build -d`
4. Open http://localhost:5173 
5. Access the Admin panel at http://localhost:5173/admin to fetch MU metadata and mint series.

Do what you want with this.
