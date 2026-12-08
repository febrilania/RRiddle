# Resonance Riddle

Game kuis trivia multiplayer: 5 pemain menjawab 10 soal pengetahuan umum
(Bahasa Indonesia), skor dihitung dari ketepatan dan kecepatan, lalu juara
ditampilkan di podium. Kalau dalam 15 detik pemain lain tidak datang, kursi yang
kosong diisi bot.

- **App**: Expo (React Native) SDK 58, jalan di Android, iOS, dan web.
- **Server**: Go dengan gRPC lewat [connect-go](https://connectrpc.com). Server
  melayani gRPC, gRPC-Web, dan protokol Connect (HTTP + JSON) di satu port. App
  memakai Connect JSON (cukup `fetch`), sedangkan klien gRPC biasa (grpcurl,
  service Go lain) juga bisa langsung terhubung.
- **Kontrak API**: [proto/riddle/v1/game.proto](proto/riddle/v1/game.proto).

```
proto/                 definisi gRPC (sumber kebenaran)
server/                server Go
  cmd/server/          main: HTTP/1.1 + h2c, CORS, reflection, /healthz
  internal/game/       aturan game: lobby, bot, soal, skor (+ test)
  gen/                 kode Go hasil generate (jangan diedit)
src/                   app Expo
  gen/                 kode TS hasil generate (jangan diedit)
  screens/             Profile, Home, AvatarShop, BuyDiamond, FindOpp, Quiz, Result
  api.ts               klien GameService
```

## Menjalankan

Butuh Node 20+ dan Go 1.24+.

```bash
npm install
npm run server        # server di :8080
npm start             # Expo: tekan w untuk web, atau scan QR dengan Expo Go
```

Di HP (Expo Go), app otomatis memanggil server di IP komputer yang menjalankan
`expo start`, port 8080. HP dan komputer harus satu Wi-Fi, dan firewall harus
mengizinkan port 8080. Untuk server lain, set `EXPO_PUBLIC_SERVER_URL`, misalnya
`EXPO_PUBLIC_SERVER_URL=https://riddle.example.com npm start`.

Variabel environment server:

| Variabel       | Default | Arti                                          |
| -------------- | ------- | --------------------------------------------- |
| `PORT`         | `8080`  | port HTTP                                     |
| `LOBBY_WAIT`   | `15s`   | lama menunggu pemain sebelum bot mengisi      |
| `CORS_ORIGINS` | `*`     | origin web yang diizinkan, dipisah koma       |

Mencoba dengan grpcurl (reflection aktif):

```bash
grpcurl -plaintext -d '{"profile":{"player_id":"p1","name":"Budi"}}' localhost:8080 riddle.v1.GameService/JoinQueue
```

## Alur game

1. **JoinQueue** memasukkan pemain ke lobby. Lobby langsung mulai kalau sudah 5
   pemain. Kalau belum penuh, setelah `LOBBY_WAIT` kursi kosong diisi bot.
2. Hitung mundur 3 detik, lalu 10 soal, masing-masing 15 detik. Jawaban benar
   bernilai 100 poin + bonus kecepatan sampai 100. Skor soal yang sedang berjalan
   disembunyikan sampai jawaban benar ditampilkan (3 detik).
3. Hadiah diamond berdasarkan peringkat: 50 / 30 / 20 / 10.

App memanggil **GetState** tiap 400 ms. **WatchState** adalah versi streaming
untuk klien gRPC yang mendukungnya.

### Kategori soal

Ada tiga paket soal: **Umum**, **IT**, dan **Sepakbola** (dunia). Pemain memilih kategori di beranda, dan tiap kategori punya antrean matchmaking sendiri. Soal ada di `server/internal/game/questions.go` (Umum) dan `questions_packs.go` (IT, Sepakbola). Tulis jawaban yang benar sebagai pilihan pertama; urutan pilihan diacak tiap match.

### Room privat

- Tekan **Room Privat** lalu **Buat Room** untuk mendapat kode 5 huruf, dan bagikan kodenya ke teman.
- Teman masuk lewat **Gabung pakai kode**.
- Host (👑) menekan **MULAI** kalau sudah ada minimal 2 pemain. Batasnya 20 pemain (`RoomMaxPlayers`).
- Room privat tidak memakai bot.
- Setelah match selesai, **Kembali ke Room** membawa pemain ke room yang sama untuk main lagi.

## Deploy server (Render) dan build APK

**Server:** di [Render](https://render.com) pilih **New → Blueprint**, lalu pilih repo ini. `render.yaml` membangun `server/Dockerfile` di paket gratis. Server gratis akan tidur setelah 15 menit tanpa pengunjung, dan permintaan pertama sesudahnya butuh sekitar 1 menit untuk membangunkannya.

**APK:** pasang alamat server Render di `eas.json` (`EXPO_PUBLIC_SERVER_URL`), lalu jalankan:

```
npx eas-cli login
npx eas-cli build -p android --profile preview
```

Setelah build selesai, EAS memberi link untuk mengunduh `.apk`. Alamat server juga bisa diganti dari app lewat **Profil → Pengaturan server**, tanpa build ulang.

### Server dari PC sendiri (Cloudflare Tunnel)

Tanpa hosting, server bisa dijalankan di PC lalu dibuka ke internet:

```
npm run server
cloudflared tunnel --url http://localhost:8080
```

`cloudflared` mencetak alamat `https://....trycloudflare.com`. Alamat ini berubah tiap kali tunnel dijalankan ulang, jadi tempel alamat barunya di app lewat **Profil → Pengaturan server**. PC harus tetap menyala selama dipakai main.

## Mengubah API

Edit `proto/riddle/v1/game.proto`, lalu:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install connectrpc.com/connect/cmd/protoc-gen-connect-go@latest
npm run gen           # buf generate -> server/gen dan src/gen
```

## Test

```bash
cd server && go test ./...
npm run typecheck
```

## Belum dikerjakan

- **Penyimpanan**: state game hanya di memori server. Profil, diamond, dan
  avatar milik pemain disimpan di perangkat (AsyncStorage). Untuk produksi,
  pindahkan ke database dan tambahkan autentikasi.
- **Pembayaran**: Top Up Diamond masih mode demo, diamond langsung ditambahkan.
- **Server lebih dari satu instance**: lobby dan match hanya ada di satu proses.
