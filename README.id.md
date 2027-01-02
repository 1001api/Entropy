<p align="center">
  <img src=".github/images/entropy.svg" width="72" alt="">
</p>
<h1 align="center">Entropy</h1>
<p align="center">
  <a href="README.md">English (US)</a> ·
  <a href="README.id.md">Bahasa Indonesia</a> ·
  <a href="README.zh-CN.md">简体中文</a>
</p>
<p align="center">
  <strong>Uji API HTTP dengan menyimulasikan perilaku pengunjung</strong><br>
  Atur rutinitas dan preferensi pengunjung, lalu amati bagaimana pengalaman mereka memengaruhi kunjungan berikutnya dan beban API Anda.
</p>
<p align="center">
  <a href="https://github.com/1001api/Entropy/actions/workflows/test.yml"><img alt="Entropy CI" src="https://github.com/1001api/Entropy/actions/workflows/test.yml/badge.svg?branch=main"></a>
  <a href="go.mod"><img alt="Go 1.27.1" src="https://img.shields.io/badge/Go-1.27.1-007D9C"></a>
  <a href="examples"><img alt="Skenario dalam YAML" src="https://img.shields.io/badge/Scenarios-YAML-0D9488"></a>
  <a href="LICENSE"><img alt="Lisensi MIT" src="https://img.shields.io/badge/License-MIT-0D9488"></a>
</p>

[Agen AI](#agen-ai) · [Mulai cepat](#mulai-cepat) · [Fitur](#fitur) · [Model matematika](#model-matematika) · [Perilaku](#mengatur-perilaku-pengunjung) · [Kalibrasi](#kalibrasi-luring) · [Contoh](#contoh) · [Dokumentasi](#dokumentasi) · [Teknologi](#teknologi)

![Perjalanan penumpang dari penelusuran rute hingga pengecekan kendaraan dalam lima langkah](.github/images/journeys.png)

## Mengapa Entropy?

Kalau target beban sudah jelas, Anda bisa mengaturnya secara presisi dengan alat seperti [k6](https://grafana.com/docs/k6/latest/using-k6/scenarios/executors/). Misalnya, naikkan jumlah pengguna virtual secara bertahap hingga 500 pengguna aktif secara bersamaan, atau mulai 100 iterasi per detik. Lalu ukur apakah latensi API masih memenuhi target.

Bagaimana jika Anda tahu berapa orang yang memakai layanan dan kapan mereka biasanya masuk, tetapi belum tahu berapa banyak permintaan yang akan masuk tiap detik pada jam sibuk?

**Di Entropy, Anda menentukan siapa saja pengunjungnya, lalu mengukur beban yang mereka hasilkan.** Dalam [skenario TransJakarta](examples/transjakarta/entropy.yaml), 45% dari 1.000 penumpang adalah pekerja kantoran. Mereka lebih sering mengecek layanan pada jam berangkat dan pulang kerja. Pelajar punya jadwal sendiri. Saat jam perjalanan kedua kelompok ini bertepatan, Anda bisa melihat kapan lalu lintas mencapai puncaknya, berapa besar bebannya, dan endpoint mana yang paling sibuk.

## Fitur

| Fitur | Kegunaan |
| --- | --- |
| Populasi dan rutinitas | Tentukan jumlah pengunjung, proporsi tiap persona, jam bangun, serta jadwal kunjungan pertama dan berikutnya. |
| Pemilihan aksi | Atur bobot, syarat, dan jeda minimum sebelum aksi bisa diulang. Sifat, tujuan, dan pilihan sebelumnya ikut menentukan langkah pengunjung berikutnya. |
| Alur permintaan HTTP | Simulasikan proses masuk, gunakan kembali data dari respons, jalankan permintaan secara berurutan, atau ambil beberapa data sekaligus secara paralel. |
| Ingatan pengunjung | Simpan data selama satu sesi atau lintas kunjungan. Lanjutkan simulasi dengan riwayat populasi yang tersimpan. |
| [Perilaku](#mengatur-perilaku-pengunjung) | Atur lama jeda, kecepatan belajar dan pemulihan, pembentukan kebiasaan, serta pengaruh popularitas. Lama jeda juga bisa mengikuti nilai dalam respons API. |
| [Kalibrasi luring](#kalibrasi-luring) | Perkirakan lama jeda dan, jika datanya tersedia, peluang mengakhiri kunjungan. Gunakan ringkasan data anonim, lalu uji hasilnya dengan data dari periode lain. |
| Pratinjau luring | Periksa YAML dan berkas data dengan `entropy validate`. Lihat bobot dan masukan awal dengan `entropy dry-run`. |
| Kendali simulasi | Percepat waktu untuk mengamati satu hari. Mulai dan hentikan simulasi dari dasbor atau tentukan durasi lewat CLI. |
| Alur kunjungan | Telusuri pilihan pengunjung dan riwayat sesinya. Lihat di langkah mana mereka berhenti lewat **Funnel konversi**. |
| Kinerja dan hasil | Pantau metrik khusus seperti pencarian kendaraan yang berhasil. Bandingkan laju permintaan dan persentil latensi antarsimulasi. |

## Agen AI

Asisten pemrograman AI bisa menyusun draf skenario dengan membaca rute API dan kode pengujian proyek Anda. Sebelum menjalankan simulasi, periksa apakah persona, rutinitas, dan aksinya sesuai dengan cara orang memakai layanan Anda. Buka proyek API di asisten tersebut, lalu gunakan instruksi berikut.

> Ikuti panduan Entropy di https://github.com/1001api/Entropy/blob/main/skills/entropy/SKILL.md. Pelajari rute API dan kode pengujian proyek ini, siapkan Entropy, lalu buat `entropy.yaml` dengan persona yang mencerminkan perilaku pengguna. Validasi skenario secara luring. Tunjukkan pilihan aksi yang tersedia bagi pengunjung baru dan jelaskan asumsi yang Anda gunakan. Berhenti sebelum mengirim permintaan ke API.

Untuk penggunaan berulang, pasang [skill](skills/entropy/SKILL.md) di proyek API dengan [Skills CLI](https://github.com/vercel-labs/skills).

```sh
npx skills add 1001api/Entropy --skill entropy
```

Skill ini berisi panduan penyiapan dan contoh skenario. Anda tetap perlu mengompilasi Entropy secara terpisah.

## Mulai cepat

Gunakan API lokal untuk menyimulasikan 1.000 penumpang TransJakarta. Siapkan [Go 1.27.1](go.mod), lalu buka dua terminal di direktori utama repositori. Dasbor sudah disertakan dalam program Go, jadi Anda bisa langsung menjalankannya.

**1. Jalankan API contoh** di terminal pertama. Biarkan berjalan di port 18080.

```sh
go run ./examples/transjakarta
```

**2. Kompilasi Entropy dan buka dasbor** di terminal kedua.

```sh
go build -o entropy ./cmd/entropy
./entropy run --config examples/transjakarta/entropy.yaml --ephemeral
```

> [!WARNING]
> Gunakan akun uji dan lingkungan pengujian yang datanya boleh dihapus. Entropy benar-benar mengirim permintaan HTTP, termasuk permintaan yang mengubah data, tanpa membatasi jumlah permintaan per detik. Berkas dunia simulasi dan cadangannya bisa memuat kredensial dalam bentuk teks biasa. Menghapus dunia simulasi tidak membatalkan perubahan yang sudah terjadi di sistem tujuan.

**3. Amati aktivitas penumpang.** Buka [127.0.0.1:8080](http://127.0.0.1:8080) dan pastikan alamat API tujuan adalah `127.0.0.1:18080`. Pilih **Mulai**, lalu atur kecepatan ke **60×** agar satu menit simulasi berlalu dalam satu detik. Perhatikan permintaan yang masuk di terminal pertama. Di dasbor, buka **Perilaku → Alur kunjungan** untuk melihat aksi apa saja yang sering dilakukan penumpang dalam satu sesi.

Setelah selesai, pilih **Hentikan**, lalu tekan Ctrl+C di masing-masing terminal. Server tetap berjalan meski Anda menutup tab dasbor. Dengan `--ephemeral`, Entropy menghapus data simulasi lokal saat server dasbor berhenti. Hilangkan opsi ini jika Anda ingin memakai kembali pengunjung yang sama pada simulasi berikutnya.

Secara bawaan, proyek baru memakai konfigurasi `entropy.yaml` dan menyimpan data pengunjung beserta riwayatnya di `.entropy/`. Kumpulan data ini disebut **dunia simulasi**. Untuk melanjutkan simulasi dengan data yang sama, gunakan `--config` dengan berkas konfigurasi semula dan biarkan nilai `database.path` tetap sama.

## Menjelajahi demo TransJakarta

[Skenario ini](examples/transjakarta/entropy.yaml) menggunakan halte awal dan akhir di [14 koridor BRT TransJakarta](https://www.transjakarta.co.id/rute) serta sejumlah halte transit. [Server contoh](internal/transit/) menyimulasikan seluruh perjalanan secara lokal. Urutan halte, jadwal, gangguan layanan, preferensi penumpang, dan tarif hanya untuk ilustrasi. Demo ini tidak terhubung ke data waktu nyata, sistem pembayaran, atau akun resmi TransJakarta.

**Ikuti satu penumpang.** Buka **Perilaku → Alur kunjungan**. Penumpang baru bisa mengecek kondisi layanan atau mencari rute. Saat kembali, penumpang bisa membuka rute favorit atau melihat lagi koridor yang terakhir dipilih. Pilihan koridor menentukan halte asal dan pilihan halte tujuan. Setelah pukul 15.00 WIB, sistem menyarankan rute untuk arah pulang. Beberapa perjalanan memerlukan transit. Penumpang bisa mengakhiri kunjungan di langkah mana pun, bahkan sebelum masuk ke akun atau membayar.

| Aspek | Cara kerja |
| --- | --- |
| Preferensi rute | Keempat persona punya rutinitas masing-masing. Peringkat rute, minat penumpang, hasil dari aksi sebelumnya, dan daftar favorit ikut menentukan pilihan pada kunjungan berikutnya. |
| Perbandingan halte | Aplikasi meminta detail halte dan perkiraan waktu kedatangan bus secara paralel. Jika penumpang harus menunggu setidaknya delapan menit, ia bisa mengecek waktu kedatangan di dua halte lain. |
| Perencanaan perjalanan | Sistem mencari perjalanan yang tiba paling awal berdasarkan jadwal bus, dengan waktu transit lima menit. Entropy memakai hasil permintaan pertama untuk mengambil detail halte tujuan pada permintaan kedua. Pantau `planned_trips` dan `transfers`. |
| Saldo dan tiket | Aksi yang memerlukan autentikasi bisa memicu pendaftaran, proses masuk, atau pembaruan token. Saldo awal tiap penumpang Rp5.000. Pada 22 Juni, tarifnya Rp1 sepanjang hari. Pada hari lain, tarifnya Rp2.000 pukul 05.00–07.00 dan Rp3.500 di luar jam tersebut. Penumpang bisa mengisi saldo sebesar Rp20.000 atau mencoba lagi setelah pembayaran ditolak. Bandingkan `tickets`, `fares_idr`, `declined_taps`, dan `topups`. |
| Setelah naik bus | Waktu perjalanan yang tertera pada tiket menambah jeda hingga dua jam, selama sisa waktu kunjungan mencukupi. Pada kunjungan berikutnya, penumpang bisa melihat riwayat perjalanan, memberi penilaian, atau merencanakan perjalanan pulang dari halte tujuan terakhir. Pantau `return_plans` dan bandingkan `stars` dengan `reviews`. |
| Keterlambatan dan gangguan | Di salah satu koridor, bus yang dijadwalkan berangkat dalam 15 menit pertama setiap jam terlambat 12 menit. Pada menit pertama setiap jam, endpoint posisi bus mengembalikan HTTP 503 dengan header `Retry-After`. Periksa `alerts_opened`, `arrival_checks`, dan `wait_minutes`. Jika saldo kurang, transaksi ditolak dengan HTTP 422 sesuai aturan pembayaran. |

Jadwal bus di API mengikuti waktu sebenarnya di Jakarta. Bus berangkat setiap 5 menit pada jam sibuk hari kerja, 10 menit di luar jam sibuk, 12 menit pada akhir pekan, dan 20 menit pada malam hari. Menaikkan kecepatan simulasi mempercepat keputusan penumpang. Jadwal bus tetap sama. Gunakan **1×** agar waktu simulasi selaras dengan waktu di API.

**Picu peristiwa.** Saat simulasi berjalan, buka **Pemantauan → Peristiwa dunia**, lalu pilih **Picu** pada **Service alert**. Secara bawaan, peristiwa ini berlangsung satu jam simulasi. Dalam lima menit pertama, bobot aksi mengecek status layanan naik hingga empat kali lipat bagi penumpang yang terdampak. Bobotnya berangsur kembali ke nilai semula selama sepuluh menit terakhir.

Pilih **Jeda** untuk menjeda peristiwa saja. Simulasi tetap berjalan. **Lanjutkan** meneruskan peristiwa dengan kelompok penumpang dan sisa waktu yang sama. **Hentikan** membatalkan kunjungan lebih awal yang masih tertunda akibat peristiwa ini. Saat Anda mengubah peristiwa, Entropy menunggu permintaan yang sedang diproses selesai, lalu menjadwalkan ulang pengunjung yang sama. Akibatnya, lalu lintas bisa terhenti sebentar.

**Amati peristiwa terjadwal.** Saat ada konser di GBK, penumpang berdatangan ke Senayan. Seusai konser, muncul gelombang penumpang yang pulang. Pertandingan di JIS, liburan ke Ancol, dan perayaan malam tahun baru juga memicu rencana perjalanan. Transit malam hari, hujan, Hari Bebas Kendaraan Bermotor, banjir, dan simulasi unjuk rasa di berbagai wilayah Jakarta memengaruhi seberapa sering penumpang mengecek layanan dan membandingkan halte. Perhatikan juga aktivitas isi ulang saldo setiap tanggal 25. Contoh perjalanan menjelang buka puasa memakai rentang 8 Februari–9 Maret 2027. Sesuaikan tanggalnya setiap tahun.

Peristiwa mengubah perilaku penumpang. API contoh tetap mengikuti jadwalnya sendiri. Tarif Rp1 hanya berlaku pada 22 Juni menurut waktu sebenarnya di Jakarta, sekalipun Anda memicu perayaan ulang tahun Jakarta pada tanggal lain.

**Coba peristiwa acak.** Gunakan [rain.yaml](examples/transjakarta/rain.yaml) dengan server lokal yang sama untuk mencoba skenario yang lebih kecil dan hanya membaca data. Setiap hari kerja pukul 16.30 WIB dalam simulasi, ada peluang 30% hujan deras turun hingga pukul 18.00. Sekitar 60% pekerja kantoran dan pelajar diperkirakan terdampak. Dalam 20 menit pertama, masing-masing punya satu kesempatan untuk berkunjung lebih awal. Selama hujan, bobot aksi mengecek status layanan bagi mereka menjadi tiga kali lipat.

Terlepas dari cuaca, setiap hari ada peluang 40% muncul pengumuman rute. Waktu mulainya dipilih secara acak. Pengumuman berlangsung 25–55 menit dan seluruh durasinya berada dalam rentang 06.00–09.00 WIB.

Di **Ringkasan**, lihat peristiwa yang sedang berlangsung, siapa saja yang terdampak, dan perkiraan dampaknya di atas bagian **Kinerja**. Bandingkan dengan permintaan yang benar-benar masuk. Agar hujan selalu turun sesuai jadwal, buat salinan skenario dan atur `chance: 1`. Lihat [aturan peristiwa](skills/entropy/references/behavior.md#world-events).

**Periksa API lokal.** Coba [koridor](http://127.0.0.1:18080/routes), [peta kendaraan](http://127.0.0.1:18080/routes/1/vehicles), [kedatangan di Monas](http://127.0.0.1:18080/stops/monas/arrivals), [rencana transit](http://127.0.0.1:18080/plan?from=blok-m&to=jis), dan [peringatan layanan](http://127.0.0.1:18080/service). Pastikan API ini hanya menerima koneksi dari komputer lokal melalui alamat loopback.

Server menyimpan akun simulasi di `.entropy/transit` dalam direktori kerjanya. Setiap akun menyimpan daftar favorit, saldo, sepuluh tiket terakhir, dan enam belas bukti pembayaran terakhir. Dengan begitu, mengirim ulang permintaan pembayaran yang sama tidak menimbulkan tagihan ganda. Opsi `--ephemeral` tidak menghapus berkas akun ini.

## Cara kerja

Setiap pengunjung punya jadwal, sifat, dan ingatan sendiri. Entropy menyimpan waktu keputusan berikutnya dalam antrean peristiwa. Dari 1.000 penumpang, mungkin hanya segelintir yang aktif pada tengah malam. Saat jam sibuk pagi hari, jumlahnya bisa mencapai ratusan.

```mermaid
flowchart LR
    A{Lanjutkan kunjungan?} -->|Ya| E[Pilih aksi yang tersedia]
    E --> B[Panggil API]
    B --> C[Perbarui kondisi pengunjung]
    C -->|Setelah jeda| A
    A -->|Tidak| D{Berhenti berkunjung selamanya?}
    D -->|Tidak| F[Jadwalkan kunjungan berikutnya]
    D -->|Ya| G[Hentikan penjadwalan]
```

### Cara penumpang memilih rute lewat API

Dalam [skenario TransJakarta](examples/transjakarta/entropy.yaml), kedua aksi berikut saling berkaitan lewat ID rute. Urutan penulisan di YAML tidak menentukan aksi mana yang dijalankan lebih dulu.

```yaml
network:
  method: GET
  path: /routes
  category: discovery
  weight: 2
  capture:
    session.routes: "$.routes[*].id"
choose_route:
  method: GET
  path: /routes/${session.routes.preferred}
  category: discovery
  weight: 8
  requires: {session.routes: {exists: true}, session.destination: {exists: false}}
```

1. **Periksa syaratnya.** Saat sesi dimulai, belum ada ID rute. Karena itu, `requires` membuat `choose_route` belum bisa dipilih meski bobotnya 8. Aksi `network` dengan bobot 2 sudah tersedia.
2. **Simpan ID rute.** Jika `network` terpilih, Entropy mengirim `GET /routes`. Aturan `capture` mengambil ID rute dari respons dan menyimpannya di `session.routes`.
3. **Pilih aksi berikutnya.** Jika penumpang melanjutkan kunjungan, `choose_route` kini bisa dipilih. Saat aksi itu terpilih, `.preferred` memilih salah satu ID rute berdasarkan peringkat dan minat penumpang. Entropy lalu mengirim permintaan seperti `GET /routes/6`.

Saat kunjungan berakhir, Entropy menghapus data sesi. Data di `memory` tetap tersedia pada kunjungan berikutnya, seperti artikel terakhir yang dibaca dalam [skenario membaca](examples/reading/entropy.yaml). Keputusan tiap pengunjung menentukan seberapa sering API dipanggil dan kapan beberapa permintaan berlangsung bersamaan. Entropy mengirim permintaan HTTP langsung tanpa merender halaman atau menjalankan JavaScript di browser.

## Model matematika

Entropy menggunakan **simulasi berbasis agen**. Antrean peristiwa menentukan kapan pengunjung perlu mengambil keputusan. Saat bebas memilih, pengunjung memutuskan dulu apakah akan melanjutkan kunjungan. Jika lanjut, barulah ia memilih aksi. Rumus di bawah ini menggunakan [pengaturan bawaan](#mengatur-perilaku-pengunjung).

### 1. Tentukan pilihan yang tersedia

Jadwal dan batas waktu kunjungan bisa membuat pengunjung harus menunggu atau mengakhiri sesi. Jika ada rangkaian aksi yang sedang berjalan atau autentikasi yang belum selesai, permintaan berikutnya bisa langsung ditentukan.

Saat pengunjung bebas memilih, $A$ adalah himpunan aksi yang memenuhi syarat. Aksi di luar $A$ mendapat skor nol. Misalnya, ID rute belum tersedia, jeda minimum belum lewat, batas pengulangan sudah tercapai, atau aksinya diblokir.

### 2. Hitung skor aksi dan rasio peluang keluar

Untuk setiap aksi $i$ dalam $A$, Entropy menggabungkan bobot $w_i$ dari YAML, faktor kepribadian $p_i$, dan pengali $m_i$. Kelelahan $f$ menurunkan skor semua aksi.

```math
s_i = \frac{w_i p_i m_i}{1 + f} e^{Q_{c(i)}}
```

Saat membuat pengunjung baru, Entropy mengacak nilai setiap sifat yang belum ditentukan secara terpisah mengikuti distribusi Beta(2, 2) dengan rata-rata 0,5 dan varians 0,05. Jika nilainya sudah ditentukan dalam persona, Entropy langsung memakainya. Pengunjung yang sudah tersimpan tetap memiliki sifat semula.

Secara bawaan, $p_i = 0.5 + t$. Nilai $t$ bergantung pada kategori aksi. Misalnya, aksi penjelajahan memakai sifat rasa ingin tahu. Jika Anda menentukan koefisien afinitas $c_{ik}$, Entropy menghitung $p_i$ dari nilai sifat $t_k$ dengan rumus berikut.

```math
p_i = \max\left(0,\ 1 + \sum_k c_{ik}(t_k - 0.5)\right)
```

Pengali $m_i$ memperhitungkan apakah aksi itu baru atau berulang, apakah pengunjung sudah terdaftar, dan aturan skenario mana yang berlaku. Jika aksi sesuai dengan tujuan pengunjung, skornya menjadi tiga kali lipat.

Untuk tiap kategori aksi, Entropy menyimpan perkiraan imbalan $Q$ yang awalnya nol. Jika skor dasar $W$ positif, nilai utilitasnya adalah $\ln W + Q$. Pada suhu 1, skor setelah penyesuaian menjadi $W e^Q$. Faktor tujuan sudah diperhitungkan dalam $W$ dan hanya diterapkan sekali. Karena semua aksi dalam satu kategori mendapat pengali yang sama, perbandingan skor di antara aksi tersebut tetap sama.

Entropy menghitung **rasio peluang keluar terhadap peluang bertahan** secara terpisah dari jumlah dan bobot aksi. Frustrasi $r$ dan kelelahan $f$ menaikkan rasio ini. Keterlibatan $e$ dan perhatian $a$ menurunkannya. Nilai bawaan perhatian adalah 1. Jika nilainya nol, aturan rutinitas mengakhiri kunjungan sebelum pengunjung memilih aksi.

```math
s_{\text{leave}} = \frac{(0.05 + r + f)(1.5 - e)}{a}
```

### 3. Ubah skor menjadi probabilitas

Jika semua skor aksi nol, kunjungan berakhir. Jika ada skor positif, Entropy memilih secara acak dalam dua tahap. Pertama, tentukan apakah pengunjung bertahan. Jika bertahan, pilih satu aksi dengan peluang yang sebanding dengan skornya.

```math
P(\text{stay}) = \frac{1}{1+s_{\text{leave}}},
\qquad P(i) = P(\text{stay})\frac{s_i}{\sum_{j \in A}s_j}
```

Misalnya, skor akhir `network` adalah 2 dan `choose_route` adalah 8. Di antara penumpang yang melanjutkan kunjungan, peluang memilih rute adalah 8 / (2 + 8) = 80%. Jika peluang melanjutkan kunjungan 90%, peluang memilih rute secara keseluruhan adalah 90% × 80% = 72%. Menggandakan kedua bobot sekaligus tidak mengubah peluang ini.

### 4. Perbarui kondisi pengunjung berdasarkan respons

Nilai yang disimpan dari respons bisa membuat aksi baru tersedia atau mengubah aturan yang berlaku. Setelah $m$ menit simulasi sejak keputusan terakhir, tingkat kelelahan dikalikan $2^{-m/15}$ dan frustrasi dikalikan $2^{-m/5}$. Pengunjung terus pulih di antara kunjungan. Pemulihan berhenti sementara saat simulasi dijeda.

Setiap aksi yang selesai memperbarui perkiraan imbalan kategorinya satu kali. Satu rangkaian permintaan atau satu halaman dengan beberapa permintaan paralel tetap dihitung sebagai satu aksi. Dalam rumus pembelajaran berikut, $r$ menyatakan imbalan. Aksi yang berhasil memberi $r=+1$. Aksi yang gagal atau ditolak menurut aturan skenario memberi $r=-1$, meskipun API mengembalikan HTTP 200. Permintaan autentikasi dan upaya autentikasi ulang yang masih tertunda tidak memengaruhi imbalan.

```math
Q' = Q + 0.3(r - Q)
```

Nilai $Q$ selalu berada di antara −1 dan 1. Entropy menyimpannya untuk kunjungan berikutnya, termasuk saat dunia simulasi dimuat ulang. Dunia lama yang belum menyimpan nilai ini dimulai dengan $Q=0$. Setelah backend direset, menjalankan `entropy reconcile` akan menghapus hasil pembelajaran ini.

Setiap aksi yang selesai menambah kelelahan sebesar 0,03. Jika tingkat kesabaran pengunjung adalah $p$, respons dianggap lambat setelah $\tau=1+5p$ detik. Dalam rumus berikut, $r$ kembali menyatakan frustrasi. Waktu yang dihabiskan untuk permintaan terakhir, $d$ detik dalam waktu nyata, menambah frustrasi meski respons masih di bawah ambang. Jika aksi gagal, frustrasi bertambah lagi.

```math
\Delta r = 0.2\ln(1+d/\tau) + \begin{cases}
0.6 - 0.4p & \text{on failure}, \\
0 & \text{on success}.
\end{cases}
```

Setelah aksi selesai, pengunjung mengambil jeda sebelum memutuskan langkah berikutnya. Entropy menentukan lama jeda secara acak mengikuti distribusi lognormal dengan median 3 detik dan simpangan baku logaritmik 0,7. Hasilnya dikalikan dengan (1,5 − impulsivitas) dan (2 − perhatian), lalu dibatasi antara 0,25 dan 60 detik simulasi. Jika aksi lambat atau gagal, jeda bertambah sebesar 10 detik × tingkat frustrasi terbaru. Nilai numerik dalam respons juga bisa menambah jeda hingga batas yang Anda tentukan.

**Apakah ini rantai Markov?** Dua pengunjung yang baru melakukan aksi yang sama bisa punya peluang berbeda untuk memilih aksi berikutnya. Untuk memodelkannya sebagai rantai Markov, keadaan pengunjung perlu mencakup riwayat yang relevan, data tersimpan, sifat, kelelahan, frustrasi, dan waktu. Entropy menghitung ulang skor setiap kali pengunjung memilih aksi.

Lihat [pemilihan dan skor](internal/simulation/choose.go), [penanganan respons](internal/simulation/http.go), dan [penjadwalan](internal/jobs/job.go).

### 5. Pilih item berdasarkan minat dan popularitas

Jika daftar sudah diurutkan dari yang paling populer, gunakan `/products/${session.ids.preferred}` atau `$dataset.products.preferred.id` dalam permintaan. Peringkat dimulai dari 1. Makin rendah posisi suatu item dalam daftar, makin kecil bobotnya, mengikuti rumus $(\mathrm{rank}+1)^{-1.15}$.

Setiap pengunjung punya kelompok kategori favorit yang tetap, ditentukan oleh nilai awal pengacakan (*seed*) yang tersimpan. Bobot item dalam kategori tersebut menjadi empat kali lipat. Entropy menggunakan `category` jika tersedia. Jika tidak, Entropy mencoba `id`, nilai skalar, lalu posisi dalam daftar. Gunakan `.random` agar setiap item punya peluang yang sama. Setiap kemunculan ekspresi menghasilkan pilihan acak tersendiri.

### 6. Jadwalkan kunjungan ulang

Secara bawaan, Entropy menentukan perkiraan jeda sebelum kunjungan berikutnya dengan distribusi Weibull. Parameter bentuknya 0,8 dan parameter skalanya `(5 - 4 × engagement) / (1 + habit)` jam. Setiap kunjungan yang selesai menambah nilai kebiasaan sebesar 20% dari selisih antara nilai saat ini dan nilai maksimum. Nilai kebiasaan berkurang separuh setiap tujuh hari simulasi.

Jika waktu yang diusulkan jatuh di tengah rentang antara jam bangun dan jam tidur, peluangnya untuk dipilih dua kali lebih besar daripada di awal atau akhir rentang itu. Jika pengunjung sedang tidur, kunjungan ditunda hingga seperempat awal masa terjaga berikutnya, dengan tambahan waktu acak hingga sepuluh menit.

Jika Anda mengatur `return_interval`, Entropy memilih jeda secara acak dan merata antara 50% dan 150% dari nilai tersebut, lalu menyesuaikannya dengan jam tidur dan rutinitas. Interval yang ditentukan dalam rutinitas lebih diutamakan.

Atur `churn: 0.02` pada persona jika Anda ingin peluang dasar pengunjung **tidak pernah kembali** sebesar 2% setelah setiap kunjungan. Nilai bawaannya nol. Frustrasi membuat pengunjung lebih mungkin berhenti, sedangkan kebiasaan dan tingkat kepuasan yang positif membuatnya lebih mungkin kembali. Setiap kali kategori aksi mendapat imbalan, nilai kepuasan bergerak 10% dari selisihnya menuju +1 atau −1.

Pengunjung yang berhenti tetap muncul di **Daftar pengunjung**, tetapi tidak lagi mendapat jadwal kunjungan, bahkan setelah simulasi dimulai ulang. Status ini bertahan sampai Anda menjalankan `entropy reconcile` atau mengatur ulang dunia simulasi.

## Mengatur perilaku pengunjung

Coba dulu pengaturan bawaan. Untuk mengubahnya, tambahkan hanya parameter yang diperlukan ke bagian `simulation` yang sudah ada. Contoh berikut menggandakan median jeda dan menurunkan laju pembelajaran menjadi separuhnya.

```yaml
simulation:
  behavior:
    think_median: 6s
    learning_rate: 0.15
```

| Kunci dalam `simulation.behavior` | Bawaan | Pengaruh |
| --- | --- | --- |
| `think_median` | `3s` | Median jeda dasar sebelum penyesuaian sifat dan rutinitas, 250ms hingga 1m. |
| `think_spread` | `0.7` | Simpangan baku log 0–5. Nol menghilangkan variasi acak jeda dasar. |
| `leave_odds` | `0.05` | Rasio dasar peluang keluar terhadap peluang bertahan. Nilainya tidak boleh negatif. Dalam kondisi netral, peluang keluar adalah 0,05 / 1,05 ≈ 4,8%. |
| `fatigue_half_life` | `15m` | Waktu simulasi hingga kelelahan berkurang separuh. |
| `frustration_half_life` | `5m` | Waktu simulasi hingga frustrasi berkurang separuh. |
| `learning_rate` | `0.3` | Setiap aksi selesai, perkiraan imbalan mendekati imbalan terbaru sebesar proporsi ini dari selisih keduanya. |
| `habit_rate` | `0.2` | Setiap kunjungan selesai, nilai kebiasaan bertambah sebesar proporsi ini dari selisih menuju nilai maksimum. |
| `habit_half_life` | `168h` | Waktu simulasi hingga kebiasaan berkurang separuh. |
| `zipf_exponent` | `1.15` | Nilai lebih tinggi memusatkan `.preferred` di awal daftar. Rentang 1,01–5. |

Semua waktu paruh harus lebih besar dari nol. Laju pembelajaran dan pembentukan kebiasaan bisa diatur dari 0 sampai 1. Nilai 0 menghentikan pembaruan tanpa menghapus hasil sebelumnya. Nilai kebiasaan tetap berkurang seiring waktu.

### Mengatur jeda untuk satu aksi

Letakkan `think_time` sejajar dengan `method` dan `path`. Anda bisa mengubah median atau sebaran jeda secara terpisah. Untuk menghitung tambahan waktu dari respons, isi ketiga parameter `from`, `multiplier`, dan `cap`.

```yaml
inspect:
  method: GET
  path: /preview
  think_time:
    median: 2s
    spread: 0
    from: $.data.duration_seconds
    multiplier: 0.8
    cap: 10m
```

Misalnya, API mengembalikan `{"data":{"duration_seconds":100}}`. Untuk pengunjung dengan impulsivitas 0,5 dan perhatian 1, jeda dasarnya 2 detik. Nilai dalam respons menambah 100 × 0,8 = 80 detik. Totalnya 82 detik simulasi, atau **8,2 detik waktu nyata** pada kecepatan 10×. Perhitungan ini mengasumsikan respons cepat dan berhasil, sisa waktu kunjungan cukup, dan tidak ada header `Retry-After`. Pengunjung lain tetap bisa beraktivitas selama jeda ini.

- `multiplier` menentukan berapa detik simulasi yang ditambahkan untuk setiap satuan nilai dalam respons. Nilainya harus positif. Batas `cap` hanya berlaku untuk waktu tambahan dan harus lebih besar dari nol, maksimal 24h.
- Waktu hanya bertambah jika permintaan terakhir berhasil. Entropy mengabaikan kolom yang tidak ada, tidak berisi angka, atau bernilai nol maupun negatif. Lihat [dampak respons lambat dan kegagalan](#4-perbarui-kondisi-pengunjung-berdasarkan-respons).
- Untuk rangkaian atau pengulangan, atur jeda pada aksi induk. Anda bisa mengubah jeda dasar untuk sekelompok permintaan paralel. Karena grup ini tidak memiliki satu respons akhir, `from` tidak bisa digunakan.

**Memperbarui skenario membaca?** Metrik kini hanya mencatat hasil pengamatan. Jika sebelumnya jumlah `words` otomatis menentukan lama jeda, tambahkan `think_time: {from: $.words, multiplier: 0.192, cap: 30m}` pada aksi. [Contoh membaca](examples/reading/entropy.yaml) memperlihatkan cara mencatat metrik dan mengatur jeda secara terpisah.

### Kalibrasi luring

Gunakan ringkasan data anonim dari dua periode berbeda. Pakai periode pertama untuk melatih model dan periode kedua untuk menguji hasilnya. Jika tidak ada data yang sebanding, gunakan nilai bawaan atau nyatakan asumsi Anda dengan jelas. Untuk mencoba kalibrasi, simpan contoh berikut sebagai `../stats.yaml`.

```yaml
training:   {p50: 5s, p95: 12s, leave_rate: 0.10}
validation: {p50: 5.1s, p95: 13s, leave_rate: 0.11}
```

- **Lama jeda** diukur sejak respons selesai diterima hingga keputusan berikutnya. Gunakan data dengan impulsivitas 0,5 dan perhatian 1. Abaikan jeda yang diatur khusus untuk satu aksi, diperpanjang karena respons, atau terpotong karena kunjungan berakhir. Kedua periode harus memenuhi `250ms < p50 <= p95 < 1m`.
- **Proporsi keputusan untuk keluar** bersifat opsional. Untuk menghitung `leave_rate`, bagi jumlah keputusan untuk keluar secara sukarela dengan jumlah keputusan saat pengunjung bebas memilih. Jangan sertakan keputusan yang memaksa pengunjung keluar. Gunakan data dengan keterlibatan 0,5, perhatian 1, serta kelelahan dan frustrasi nol. Isi kedua periode dengan nilai dalam rentang `[0, 1)` atau hilangkan parameter ini dari keduanya.

Dari direktori utama repositori, jalankan kalibrasi untuk skenario toko.

```sh
./entropy calibrate --config examples/shop/entropy.yaml --stats ../stats.yaml
```

Entropy memperkirakan `think_median` dan `think_spread` dari persentil pada data pelatihan. Jika tersedia, proporsi keputusan untuk keluar dikonversi menjadi `leave_odds`. Entropy lalu membandingkan hasil kalibrasi dengan pengaturan bawaan menggunakan data validasi. Semakin kecil galatnya, semakin baik.

| Galat validasi | Bawaan toko | Hasil kalibrasi |
| --- | ---: | ---: |
| Rata-rata galat log absolut p50 dan p95 | 0,4228 | 0,0499 |
| Galat absolut probabilitas keluar | 6,24 poin persentase | 1,00 poin persentase |

Jika galat waktu berkurang, perintah ini menampilkan kedua parameter jeda sekaligus. Entropy menilai `leave_odds` secara terpisah. Masukkan parameter yang direkomendasikan ke bagian `simulation.behavior` yang sudah ada, lalu jalankan `./entropy validate --config entropy.yaml`. Pengaturan khusus pada tiap aksi tetap diutamakan.

Kalibrasi hanya membaca berkas lokal. Perintah ini tidak mengirim permintaan, membuka dunia simulasi, atau mengubah YAML. Hasilnya hanya mengukur ketepatan perkiraan jeda dan peluang keluar pada kondisi netral. Uji pembelajaran, retensi, popularitas, dan konversi secara terpisah.

## Dasbor

**Ringkasan** menampilkan pengunjung aktif, jadwal keputusan, dan kecepatan respons API.

![Jadwal keputusan, volume permintaan, dan persentil latensi](.github/images/overview.png)

Di **Bandingkan simulasi**, lihat apakah perubahan jumlah permintaan per detik terjadi bersamaan dengan perubahan latensi P95. Pada tangkapan layar ini, waktu simulasi dipercepat dan API contoh memakai port lokal yang berbeda.

![Perbandingan dua simulasi transportasi](.github/images/compare.png)

## Contoh

| Skenario | Yang bisa diamati |
| --- | --- |
| [TransJakarta](examples/transjakarta/entropy.yaml) | Pekerja, pelajar, dan penumpang malam |
| [Toko](examples/shop/entropy.yaml) | Peringkat produk, autentikasi, dan pembayaran |
| [Membaca](examples/reading/entropy.yaml) | Jeda berdasarkan respons dan ingatan lintas kunjungan |
| [Laporan](examples/report/entropy.yaml) | Pemuatan panel secara paralel |
| [Rangkaian](examples/sequence/entropy.yaml) | Rangkaian dan pengulangan permintaan |
| [Rutinitas harian](examples/time/entropy.yaml) | Pengaruh jadwal terhadap aktivitas |

## Dokumentasi

Buka **Bantuan → Dokumentasi** untuk panduan, rumus keputusan, serta referensi YAML, API, dan CLI. Gunakan `./entropy dry-run --config examples/shop/entropy.yaml` untuk pratinjau luring.

## Teknologi

Entropy dikemas dalam satu berkas biner Go yang sudah menyertakan dasbor. Data simulasi disimpan di disk lokal. Untuk menjalankan simulasi, Anda tidak perlu menjalankan Node.js atau server basis data terpisah.

| Bagian | Teknologi | Fungsi |
| --- | --- | --- |
| CLI dan HTTP | Go 1.27.1, `flag`, `net/http`, `encoding/json` | Membaca perintah, mengirim permintaan, dan melayani API dasbor. |
| Simulasi | Goroutine, channel, `container/heap`, `x/sync/errgroup` | Membuat banyak pengunjung secara bersamaan dan menjadwalkan keputusan mereka. |
| Skenario | YAML, `go.yaml.in/yaml/v3` | Membaca dan menyunting persona, rutinitas, aksi, serta aturan respons. |
| Penyimpanan | Pebble v2 | Menyimpan keadaan, operasi tulis tertunda, dan riwayat peristiwa. |
| Dasbor | JavaScript, JSX, React 19, React DOM | Menampilkan kendali, editor konfigurasi, laporan, dan panduan. |
| Visualisasi | Recharts, D3 Time, SVG | Menampilkan grafik metrik dan alur kunjungan interaktif serta mengelompokkan peristiwa berdasarkan waktu. |
| Desain | Tailwind CSS 4, Lucide React, Bricolage Grotesque | Menata antarmuka dengan kelas CSS, ikon, dan fon dari Google Fonts. |
| Kompilasi | Node.js 24, npm, esbuild, Tailwind CLI, Go embed | Mengemas JavaScript, mengompilasi CSS, dan menyematkan dasbor. |
| Pengujian dan CI | GitHub Actions, Node.js, Go testing, race detector, `go vet` | Memeriksa aset dan skenario serta menguji konkurensi dan pemulihan setelah kegagalan. |

Lihat [go.mod](go.mod), [package.json](internal/dashboard/web/package.json), dan [Entropy CI](.github/workflows/test.yml).

## Pengembangan

Setelah menyunting dasbor, buat ulang aset sebelum mengompilasi Go.

```sh
cd internal/dashboard/web
npm ci
npm test
npm run build
cd ../../..
```

Hentikan dasbor yang memakai port 8080 sebelum menjalankan pengujian integrasi.

```sh
go test ./...
go build -o entropy ./cmd/entropy
```

## Lisensi

Entropy dirilis dengan [Lisensi MIT](LICENSE).
