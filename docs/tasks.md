# 📌 Task Division Plan

## **Phase 1 – Core Torrent Engine (Backend in Go)**

1. **Torrent File Handling**

   - Parse `.torrent` files (Bencode decoding).
   - Extract metadata (announce URL, piece hashes, file info).
   - Parse **magnet links**.

2. **Tracker Communication**

   - Connect to tracker (HTTP/UDP).
   - Get list of peers.

3. **Peer Communication**

   - Handshake with peers.
   - Implement message types: `interested`, `choke/unchoke`, `request`, `piece`.
   - Maintain active peer connections.

4. **Piece Download Logic**

   - Implement **piece selection strategy** (start with sequential, then maybe rarest-first).
   - Download + verify with SHA1 hash.
   - Write pieces to disk.

5. **Seeding (Upload)**

   - Allow other peers to request pieces.

---

## **Phase 2 – Download Management (CLI Layer)**

1. CLI commands:

   - `add <torrent-file/magnet>`
   - `list` (show downloads, progress, peers, speeds)
   - `pause <id>` / `resume <id>`
   - `remove <id>`

2. Display **progress bars**, speeds, peer count.
3. Support **multiple torrents simultaneously**.

---

## **Phase 3 – Database Integration**

1. Setup SQLite (or BadgerDB).
2. Tables/Collections:

   - `torrents` → hash, name, size, status, progress, added_date.
   - `stats` → total uploaded, downloaded, ratio.
   - `preferences` → download_path, bandwidth_limits.

3. Implement:

   - **History storage** (completed torrents list).
   - **Resume state** (resume partial downloads).
   - **Stats tracking** (data usage).

---

## **Phase 4 – Web Dashboard (Frontend + APIs)**

1. **Backend APIs (Go):**

   - `/torrents` → list all torrents + status.
   - `/add` → add torrent by file/magnet.
   - `/pause/:id` / `/resume/:id` → control torrents.
   - `/stats` → overall usage.
   - WebSocket → live updates for progress/speeds.

2. **Frontend (React/Next.js):**

   - Torrent list (progress, peers, speed).
   - Add torrent (file/magnet).
   - History page.
   - Stats page with charts.
   - Pause/Resume buttons.

---

## **Phase 5 – Enhancements (Optional, Bonus)**

- Bandwidth limiter.
- File selection within torrent.
- Peer list view.
- Analytics graphs.
- Notifications when download finishes.
