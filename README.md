# Pemesanan Seblak Teteh (Queue Simulation - Golang)

Program ini adalah simulasi sederhana sistem **antrian pemesanan makanan** menggunakan bahasa **Golang**.

Setiap pesanan memiliki waktu tunggu (`wait`) yang berbeda, dan program akan memproses pesanan satu per satu sesuai urutan antrian.

---

## Fitur Program

- Menampilkan daftar pesanan yang diproses berdasarkan antrian
- Menggunakan `channel` untuk mengirim data pesanan
- Menggunakan `goroutine` untuk menjalankan pengiriman data secara asynchronous
- Menggunakan `time.Sleep()` untuk simulasi waktu tunggu pesanan
- Menghitung total waktu proses semua pesanan menggunakan `time.Since()`

---

## 🛠️ Teknologi yang Digunakan

- **Golang**
- Package bawaan Go:
  - `fmt`
  - `time`

---


