# Alur Data Kilat 🚀

**Sistem Monitoring Transaksi Real-time Berbasis Mikroservis & Event-Driven Architecture**

Project ini mendemonstrasikan implementasi sistem backend yang sangat reliabel dan cepat menggunakan **Go (Golang)**, **MySQL**, **RabbitMQ**, dan **WebSocket** dengan pola **Transactional Outbox Pattern**.

## 🌟 Fitur Utama
- **Reliabilitas Tinggi**: Menggunakan *Transactional Outbox Pattern* untuk menjamin konsistensi data antara database dan broker pesan.
- **Sinkronisasi Real-time**: Update data instan ke dashboard menggunakan WebSocket.
- **Arsitektur Mikroservis**: Pemisahan tanggung jawab antara API, Worker pengolah pesan, dan Gateway notifikasi.
- **UI Premium**: Tampilan dashboard modern menggunakan **Vue 3**, **Vite**, **Shadcn UI**, dan **Tailwind CSS**.

## 🏗️ Arsitektur Sistem
Aplikasi ini terdiri dari beberapa komponen yang saling bekerja sama:
1.  **API Service**: Menerima input data dan menyimpannya ke MySQL (Tabel Utama + Tabel Outbox).
2.  **Outbox Worker**: Mengambil data dari tabel Outbox dan mengirimkannya ke RabbitMQ secara asinkron.
3.  **RabbitMQ**: Sebagai *Message Broker* yang menjamin pengiriman pesan antar layanan.
4.  **WS Gateway**: Menunggu pesan dari RabbitMQ dan menyiarkannya ke frontend melalui WebSocket.
5.  **Frontend (Vue 3)**: Menampilkan data secara real-time tanpa perlu refresh halaman.

## 🛠️ Teknologi yang Digunakan
- **Backend**: Go (Golang)
- **Frontend**: Vue 3, Vite, Shadcn UI, Lucide Icons
- **Database**: MySQL 8.0
- **Message Broker**: RabbitMQ
- **Infrastructure**: Docker & Docker Compose

## 🚀 Panduan Instalasi

### Prasyarat
- Docker & Docker Compose
- Go (versi 1.21+)
- Node.js & npm

### 1. Kloning Project
```bash
git clone <url-repository-anda>
cd test-rabbitmq
```

### 2. Jalankan Infrastruktur (Docker)
Langkah ini akan menyalakan container MySQL dan RabbitMQ.
```bash
docker-compose up -d
```

### 3. Setup Backend
Masuk ke direktori backend, instal dependensi, dan siapkan environment.
```bash
cd backend
go mod tidy
```
Pastikan file `.env` sudah sesuai dengan kredensial database Anda.

### 4. Setup Frontend
Masuk ke direktori utama (root), instal dependensi Vue.
```bash
npm install
```

## 🏃 Cara Menjalankan

### Menjalankan Backend (Buka 3-4 Terminal Terpisah)
Buka terminal di dalam folder `backend`:
- **Terminal 1 (API):** `go run cmd/api-service/main.go`
- **Terminal 2 (Worker):** `go run cmd/outbox-worker/main.go`
- **Terminal 3 (WebSocket):** `go run cmd/ws-gateway/main.go`

### Menjalankan Frontend
Buka terminal di root project:
```bash
npm run dev
```

## 📸 Dokumentasi
- **API Port**: `8085`
- **WebSocket Port**: `8086`
- **RabbitMQ Dashboard**: `http://localhost:15672` (guest/guest)
- **Frontend**: `http://localhost:5173`
