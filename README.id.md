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
  <strong>Pengujian HTTP dengan simulasi perilaku</strong><br>
  Beri pengunjung rutinitas, preferensi, dan ingatan. Amati bagaimana keputusan mereka membentuk lalu lintas API Anda.
</p>
<p align="center">
  <a href="https://github.com/1001api/Entropy/actions/workflows/test.yml"><img alt="Entropy CI" src="https://github.com/1001api/Entropy/actions/workflows/test.yml/badge.svg?branch=main"></a>
  <a href="go.mod"><img alt="Go 1.27.1" src="https://img.shields.io/badge/Go-1.27.1-007D9C"></a>
  <a href="examples"><img alt="Scenarios in YAML" src="https://img.shields.io/badge/Scenarios-YAML-0D9488"></a>
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/License-MIT-0D9488"></a>
</p>

[Agen AI](#agen-ai) · [Mulai cepat](#mulai-cepat) · [Fitur](#fitur) · [Model matematika](#model-matematika) · [Perilaku](#mengatur-perilaku-pengunjung) · [Kalibrasi](#kalibrasi-luring) · [Contoh](#contoh) · [Dokumentasi](#dokumentasi) · [Teknologi](#teknologi)

![Perjalanan penumpang dari penelusuran rute hingga pengecekan kendaraan dalam lima langkah](.github/images/journeys.png)

## Mengapa Entropy?

Jika Anda sudah tahu beban yang ingin diuji, alat seperti [k6](https://grafana.com/docs/k6/latest/using-k6/scenarios/executors/) memberi Anda kendali yang presisi. Misalnya, naikkan jumlah pengguna virtual secara bertahap hingga 500 pengguna bersamaan atau mulai 100 iterasi per detik, lalu periksa apakah latensi API memenuhi target.

Bagaimana jika Anda tahu jumlah pengguna dan jam mereka biasanya masuk, tetapi belum tahu jumlah permintaan per detik pada jam sibuk?

**Dengan Entropy, Anda menentukan populasi lalu mengukur beban yang dihasilkan.** Dalam [skenario transportasi](examples/transjakarta/entropy.yaml), 45% dari 1.000 penumpang adalah pekerja kantoran yang lebih sering mengecek layanan pada jam sibuk. Pelajar punya jadwal sendiri. Ketika rutinitas mereka beririsan, Anda bisa melihat kapan beban memuncak, seberapa tinggi puncaknya, dan endpoint mana yang paling sibuk.

## Fitur

| Fitur | Kegunaan |
| --- | --- |
| Populasi dan rutinitas | Tentukan jumlah pengunjung, proporsi setiap persona, serta waktu bangun, berkunjung, dan kembali. |
| Pemilihan tindakan | Tetapkan bobot relatif, prasyarat, dan waktu tunggu sebelum tindakan bisa diulang. Sifat, tujuan, dan pilihan sebelumnya ikut menentukan langkah berikutnya. |
| Alur HTTP | Masuk, gunakan nilai dari respons sebelumnya, rangkai permintaan, atau ambil beberapa sumber daya secara paralel. |
| Ingatan pengunjung | Simpan data selama satu sesi atau lintas kunjungan. Lanjutkan simulasi dengan riwayat populasi yang tersimpan. |
| [Perilaku](#mengatur-perilaku-pengunjung) | Atur jeda, pembelajaran, pemulihan, kebiasaan, dan popularitas. Gunakan nilai respons untuk menunda keputusan. |
| [Kalibrasi luring](#kalibrasi-luring) | Estimasikan jeda dan peluang keluar dari ringkasan anonim, lalu uji dengan data periode lain. |
| Pratinjau luring | Periksa YAML dan berkas data dengan `entropy validate`. Lihat bobot dan masukan awal dengan `entropy dry-run`. |
| Kendali simulasi | Percepat waktu untuk mengamati satu hari. Mulai dan hentikan simulasi dari dasbor atau tentukan durasi lewat CLI. |
| Perjalanan pengunjung | Telusuri pilihan dan riwayat sesi. Gunakan corong konversi untuk menemukan tahap saat pengunjung keluar. |
| Kinerja dan hasil | Pantau metrik khusus seperti pencarian kendaraan yang berhasil. Bandingkan laju permintaan dan persentil latensi antarsimulasi. |

## Agen AI

Agen pemrograman dapat memeriksa rute dan pengujian proyek Anda untuk menyusun skenario awal. Tinjau persona, rutinitas, dan tindakannya sebelum mengirim permintaan. Buka proyek API di agen Anda, lalu berikan instruksi berikut.

> Ikuti panduan Entropy di https://github.com/1001api/Entropy/blob/main/skills/entropy/SKILL.md. Periksa rute dan pengujian saya, siapkan Entropy, lalu buat `entropy.yaml` dengan persona pengunjung yang realistis. Validasi secara luring, tampilkan pilihan awal, dan jelaskan asumsi yang digunakan. Berhenti sebelum mengirim permintaan.

Untuk penggunaan berulang, pasang [skill](skills/entropy/SKILL.md) di proyek API dengan [Skills CLI](https://github.com/vercel-labs/skills).

```sh
npx skills add 1001api/Entropy --skill entropy
```

Skill ini menyertakan petunjuk penyiapan dan contoh skenario. Kompilasi program Entropy secara terpisah.

## Mulai cepat

Coba simulasi TransJakarta dengan 1.000 penumpang dan API lokal. Siapkan [Go 1.27.1](go.mod) dan dua terminal di direktori utama repositori. Dasbor sudah tertanam dalam berkas biner Go.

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
> Gunakan lingkungan uji yang bisa dibuang dan akun khusus pengujian. Entropy mengirim permintaan HTTP sungguhan, termasuk operasi tulis, tanpa batas laju permintaan. Berkas dunia lokal dan cadangannya bisa memuat kredensial yang terbaca langsung. Menghapus dunia tidak membatalkan perubahan pada sistem tujuan.

**3. Ikuti perjalanan penumpang.** Buka [127.0.0.1:8080](http://127.0.0.1:8080), pastikan tujuannya `127.0.0.1:18080`, lalu pilih **Start**. Pilih **60×** agar satu detik mewakili satu menit simulasi. Perhatikan permintaan di terminal pertama. Buka **Perilaku → Perjalanan pengunjung** untuk melihat tindakan yang sering dilakukan bersama.

Pilih **Stop**, lalu tekan Ctrl+C di kedua terminal. Menutup peramban membiarkan server tetap berjalan. Opsi `--ephemeral` menghapus dunia lokal demo saat dasbor berhenti. Hilangkan opsi itu jika ingin mempertahankan pengunjung.

Proyek baru menggunakan `entropy.yaml` dan menyimpan dunia di `.entropy/`. Untuk melanjutkan dunia yang ada, gunakan berkas asli lewat `--config` dan pertahankan nilai `database.path`.

## Menjelajahi demo TransJakarta

[Skenario](examples/transjakarta/entropy.yaml) memakai titik awal dan akhir [14 koridor BRT bernomor TransJakarta](https://www.transjakarta.co.id/rute) serta sebagian halte transit. [Server contoh](internal/transit/) membuat seluruh perjalanan secara lokal. Urutan halte, frekuensi layanan, gangguan, preferensi, dan tarif hanya ilustrasi. Demo ini tidak memakai data langsung, pembayaran sungguhan, atau akun operator.

**Ikuti seorang penumpang.** Di Perilaku → Perjalanan pengunjung, penumpang baru bisa membaca kondisi layanan atau menelusuri rute. Penumpang lama bisa membuka rute favorit atau koridor terakhir. Koridor menentukan asal dan pilihan tujuan. Setelah pukul 15.00 WIB, sistem menyarankan arah sebaliknya. Beberapa tujuan memerlukan transit. Penumpang bisa keluar kapan saja, termasuk sebelum masuk atau membayar.

| Aspek | Cara kerja |
| --- | --- |
| Preferensi rute | Empat persona memiliki rutinitas berbeda. Urutan ID rute, minat, imbalan yang dipelajari, dan favorit memengaruhi kunjungan berikutnya. |
| Perbandingan halte | Detail halte dan kedatangan diminta secara paralel. Waktu tunggu minimal delapan menit bisa memicu dua pemeriksaan tambahan di halte berbeda. |
| Perencanaan | Perencana mencari waktu tiba paling awal dengan alokasi lima menit untuk pindah bus. Permintaan kedua memakai hasil pertama untuk membaca halte tujuan. Amati `planned_trips` dan `transfers`. |
| Dompet dan tiket | Tindakan terlindungi memicu pendaftaran, proses masuk, atau pembaruan token. Saldo awal Rp5.000. Tarif 22 Juni Rp1 sepanjang hari. Pada hari lain tarifnya Rp2.000 pukul 05.00–07.00 dan Rp3.500 di luar jam itu. Penumpang bisa mengisi Rp20.000 atau mencoba lagi setelah pembayaran ditolak. Bandingkan `tickets`, `fares_idr`, `declined_taps`, dan `topups`. |
| Setelah naik | Durasi tiket menambah jeda hingga dua jam sesuai sisa waktu kunjungan. Penumpang bisa melihat riwayat, memberi nilai, dan merencanakan perjalanan pulang dari tujuan terakhir pada kunjungan berikutnya. Pantau `return_plans`, `stars`, dan `reviews`. |
| Gangguan | Di satu koridor, keberangkatan pada 15 menit pertama tiap jam terlambat 12 menit. Pada menit pertama, data kendaraan mengembalikan HTTP 503 dengan `Retry-After`. Periksa `alerts_opened`, `arrival_checks`, dan `wait_minutes`. Saldo kurang menghasilkan penolakan bisnis HTTP 422. |

API memakai waktu aktual Jakarta. Bus berangkat setiap 5 menit pada jam sibuk hari kerja, 10 menit di luar jam sibuk, 12 menit pada akhir pekan, dan 20 menit pada malam hari. Percepatan Entropy hanya mempercepat keputusan penumpang. Gunakan 1× agar waktu tetap selaras.

**Picu peristiwa.** Saat simulasi berjalan, buka **Pemantauan → Peristiwa dunia** dan picu **Service alert**. Durasi bawaannya satu jam simulasi. Bagi penumpang yang terdampak, bobot pengecekan status naik hingga 4× dalam lima menit dan kembali normal selama sepuluh menit terakhir. **Pause** membekukan peristiwa sementara dunia terus berjalan. **Resume** mempertahankan kelompok dan sisa waktu. **Stop** membatalkan kunjungan awal yang masih tertunda. Perubahan ini menunggu permintaan aktif selesai dan menjadwalkan ulang populasi yang sama, sehingga lalu lintas bisa terhenti sebentar.

**Amati jadwal.** Konser GBK mendatangkan penumpang ke Senayan dan memicu gelombang pulang terpisah. Pertandingan JIS, wisata Ancol, dan malam tahun baru juga memicu rencana perjalanan. Transit malam, hujan, Hari Bebas Kendaraan Bermotor, banjir, dan demonstrasi fiktif memengaruhi frekuensi pengecekan layanan dan perbandingan halte. Amati isi ulang pada tanggal 25. Periode perjalanan menjelang buka puasa, 8 Februari–9 Maret 2027, perlu disesuaikan setiap tahun. API tetap memakai jadwalnya sendiri dan hanya mengenakan tarif Rp1 pada 22 Juni WIB meskipun perayaan dipicu pada tanggal lain.

**Coba peristiwa acak.** Gunakan [rain.yaml](examples/transjakarta/rain.yaml) dengan server yang sama untuk skenario kecil yang hanya membaca data. Setiap hari kerja pukul 16.30 WIB dalam simulasi, peluang hujan deras hingga 18.00 adalah 30%. Sekitar 60% pekerja kantoran dan pelajar merespons. Masing-masing berkesempatan sekali untuk datang lebih awal dalam 20 menit pertama. Bobot pemeriksaan status menjadi 3× selama hujan. Secara terpisah, peluang pengumuman rute setiap hari adalah 40%, dengan waktu mulai acak dan durasi 25–55 menit dalam rentang 06.00–09.00.

Di **Ringkasan**, bandingkan perkiraan dampak dan kelompok sasaran di atas bagian kinerja dengan permintaan aktual. Atur `chance: 1` pada salinan skenario agar hujan selalu terjadi sesuai jadwal. Lihat [aturan peristiwa](skills/entropy/references/behavior.md#world-events).

**Periksa API lokal.** Coba [koridor](http://127.0.0.1:18080/routes), [peta kendaraan](http://127.0.0.1:18080/routes/1/vehicles), [kedatangan di Monas](http://127.0.0.1:18080/stops/monas/arrivals), [rencana transit](http://127.0.0.1:18080/plan?from=blok-m&to=jis), dan [peringatan layanan](http://127.0.0.1:18080/service). Batasi API ini ke loopback.

Server menyimpan akun sintetis di `.entropy/transit` dalam direktori kerjanya. Setiap akun menyimpan favorit, saldo, sepuluh tiket terakhir, dan enam belas bukti pembayaran terbaru agar permintaan ulang tetap idempoten. Mode `--ephemeral` tidak menghapus berkas ini.

## Cara kerja

Setiap pengunjung memiliki jadwal, sifat, dan ingatan. Antrean peristiwa mencatat waktu tindakan berikutnya. Dari 1.000 penumpang, mungkin hanya beberapa yang aktif tengah malam dan ratusan saat jam sibuk pagi.

```mermaid
flowchart LR
    A{Tetap di sini?} -->|Ya| E[Pilih tindakan yang memenuhi syarat]
    E --> B[Panggil API]
    B --> C[Perbarui keadaan pengunjung]
    C -->|Setelah jeda| A
    A -->|Tidak| D{Berhenti permanen?}
    D -->|Tidak| F[Jadwalkan kunjungan berikutnya]
    D -->|Ya| G[Hentikan penjadwalan]
```

### Perjalanan seorang penumpang melalui API

Dua tindakan dalam [skenario transportasi](examples/transjakarta/entropy.yaml) berikut terhubung melalui ID rute. Urutan di YAML tidak menentukan urutan eksekusi.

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

1. **Periksa syarat.** Sesi baru belum memiliki ID rute. Aturan `requires` menyingkirkan `choose_route` meski bobotnya 8. Tindakan `network` berbobot 2 masih tersedia.
2. **Simpan respons.** Jika `network` terpilih, Entropy mengirim `GET /routes`. Aturan `capture` menyimpan ID hasilnya di `session.routes`.
3. **Pilih lagi.** Jika penumpang bertahan, `choose_route` kini bisa terpilih. `.preferred` memilih ID berdasarkan peringkat dan minat, lalu Entropy mengirim permintaan seperti `GET /routes/6`.

Saat penumpang keluar, data sesi dihapus. Nilai di `memory` bertahan seperti artikel terakhir pada [skenario membaca](examples/reading/entropy.yaml). Keputusan tiap orang menentukan frekuensi dan waktu permintaan yang bersamaan. Entropy mengirim HTTP langsung tanpa merender halaman atau menjalankan JavaScript peramban.

## Model matematika

Entropy memakai **simulasi berbasis agen**. Antrean menentukan kapan pengunjung bertindak. Rumus berikut memakai [pengaturan bawaan](#mengatur-perilaku-pengunjung).

### 1. Tentukan pilihan yang tersedia

Jadwal dan batas kunjungan bisa memaksa pengunjung menunggu atau keluar. Rangkaian tindakan dan autentikasi yang tertunda bisa langsung menentukan permintaan berikutnya. Dalam pemilihan berbobot, $A$ berisi tindakan yang memenuhi syarat. Tindakan di luar $A$ bernilai nol karena prasyarat, masa tunggu, batas pengulangan, atau pemblokiran.

### 2. Hitung skor tindakan dan peluang keluar

Untuk tindakan $i$ dalam $A$, gabungkan bobot YAML $w_i$, faktor kepribadian $p_i$, dan pengali $m_i$. Kelelahan $f$ menurunkan semua skor.

```math
s_i = \frac{w_i p_i m_i}{1 + f} e^{Q_{c(i)}}
```

Setiap sifat yang belum ditentukan diambil secara independen dari Beta(2, 2) dengan rata-rata 0,5 dan varians 0,05. Nilai persona berlaku persis seperti yang ditetapkan. Pengunjung tersimpan mempertahankan sifatnya.

Secara bawaan $p_i = 0.5 + t$ dengan $t$ sesuai kategori, misalnya rasa ingin tahu untuk penjelajahan. Jika koefisien afinitas $c_{ik}$ ditentukan, gunakan sifat $t_k$ berikut.

```math
p_i = \max\left(0,\ 1 + \sum_k c_{ik}(t_k - 0.5)\right)
```

Pengali $m_i$ mencakup kebaruan, pengulangan, status pendaftaran, dan aturan skenario yang cocok. Tindakan yang menjadi tujuan mendapat skor tiga kali lipat.

Ekspektasi imbalan $Q$ tiap kategori bermula dari nol. Untuk skor dasar positif $W$, utilitasnya $\ln W + Q$. Pada suhu 1 hasilnya $W e^Q$. Faktor tujuan masuk sekali melalui $W$. Pengali yang sama tidak mengubah perbandingan dalam satu kategori.

Rasio peluang keluar tidak bergantung pada jumlah atau bobot tindakan. Frustrasi $r$ dan kelelahan $f$ menaikkannya. Keterlibatan $e$ dan perhatian $a$ menurunkannya. Perhatian bawaan 1. Jika nol, rutinitas menghentikan kunjungan sebelum pengundian.

```math
s_{\text{leave}} = \frac{(0.05 + r + f)(1.5 - e)}{a}
```

### 3. Ubah skor menjadi probabilitas

Jika semua skor nol, pengunjung keluar. Jika ada skor positif, pengundian pertama menentukan apakah pengunjung bertahan, lalu pengundian kedua memilih tindakan secara proporsional.

```math
P(\text{stay}) = \frac{1}{1+s_{\text{leave}}},
\qquad P(i) = P(\text{stay})\frac{s_i}{\sum_{j \in A}s_j}
```

Dengan skor `network` 2 dan `choose_route` 8, peluang memilih rute jika bertahan adalah 80%. Jika peluang bertahan 90%, peluang keseluruhannya 72%. Menggandakan kedua bobot tidak mengubah hasil.

### 4. Perbarui keadaan dari respons

Nilai respons bisa membuka tindakan atau mengubah aturan yang berlaku. Setelah $m$ menit simulasi sejak keputusan terakhir, kelelahan dikalikan $2^{-m/15}$ dan frustrasi $2^{-m/5}$. Pemulihan berlangsung lintas kunjungan dan berhenti saat simulasi dijeda.

Setiap tindakan logis yang selesai memperbarui kategori sekali, termasuk rangkaian dan halaman paralel. Keberhasilan memberi $r=+1$. Kegagalan dan penolakan menurut skenario memberi $r=-1$, termasuk HTTP 200 yang ditolak. Autentikasi dan percobaan autentikasi ulang yang tertunda tidak mengubah imbalan.

```math
Q' = Q + 0.3(r - Q)
```

Nilai $Q$ tetap antara −1 dan 1 serta bertahan lintas kunjungan dan pemuatan ulang. Dunia lama mulai dari nilai netral. `entropy reconcile` setelah pengaturan ulang backend menghapus nilai ini.

Tindakan selesai menambah kelelahan 0,03. Untuk kesabaran $p$, ambang respons lambat adalah $\tau=1+5p$ detik. Durasi aktual permintaan terakhir $d$ dalam detik menambah frustrasi bahkan di bawah ambang. Kegagalan menambah penalti.

```math
\Delta r = 0.2\ln(1+d/\tau) + \begin{cases}
0.6 - 0.4p & \text{on failure}, \\
0 & \text{on success}.
\end{cases}
```

Jeda berpikir mengikuti distribusi lognormal dengan median 3 detik dan simpangan baku log 0,7. Kalikan dengan (1,5 − impulsivitas) dan (2 − perhatian), lalu batasi jeda dasar menjadi 0,25–60 detik simulasi. Tindakan lambat atau gagal menambah 10 detik dikalikan frustrasi terbaru. Tindakan juga bisa menambah jeda dari angka dalam respons.

**Apakah ini rantai Markov?** Pengunjung yang baru melakukan tindakan sama bisa memiliki peluang berbeda. Keadaan dalam model Markov harus mencakup riwayat yang relevan, nilai tersimpan, sifat, kelelahan, frustrasi, dan waktu. Entropy menghitung ulang skor tiap kali memilih.

Lihat [pemilihan dan skor](internal/simulation/choose.go), [penanganan respons](internal/simulation/http.go), dan [penjadwalan](internal/jobs/job.go).

### 5. Pilih berdasarkan minat dan popularitas

Jika daftar diurutkan menurut popularitas, gunakan `/products/${session.ids.preferred}` atau `$dataset.products.preferred.id`. Peringkat dimulai dari 1 dengan bobot $(\mathrm{rank}+1)^{-1.15}$. Sekelompok kategori tetap yang ditentukan oleh benih acak pengunjung mendapat bobot 4×. Pemilihan memakai `category`, lalu `id`, nilai skalar, atau posisi sesuai ketersediaan. Gunakan `.random` untuk peluang seragam. Setiap kemunculan diundi sendiri.

### 6. Jadwalkan kunjungan ulang

Usulan waktu kembali mengikuti Weibull dengan parameter bentuk 0,8 dan skala `(5 - 4 × engagement) / (1 + habit)` jam. Tiap kunjungan selesai menutup 20% selisih menuju kebiasaan penuh. Kebiasaan berkurang separuh setiap tujuh hari simulasi. Usulan di tengah waktu terjaga dua kali lebih mungkin diterima daripada di tepi. Tidur menunda kunjungan ke seperempat awal waktu terjaga berikutnya dengan variasi hingga sepuluh menit. Nilai `return_interval` eksplisit memakai variasi seragam 50–150% sebelum penyesuaian tidur dan rutinitas. Interval rutinitas diutamakan.

`churn: 0.02` memberi peluang dasar 2% untuk berhenti permanen setelah kunjungan. Nilai bawaan nol. Frustrasi menaikkan peluang, sedangkan kebiasaan dan kepuasan positif menurunkannya. Kepuasan bergerak 10% menuju +1 atau −1 tiap kali menerima imbalan kategori. Pengunjung yang berhenti tetap tercatat tanpa jadwal setelah mulai ulang hingga rekonsiliasi atau pengaturan ulang.

## Mengatur perilaku pengunjung

Mulailah dengan nilai bawaan. Gabungkan kunci yang diperlukan ke bagian `simulation` yang ada. Contoh ini menggandakan median jeda dan mengurangi laju pembelajaran menjadi separuh.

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
| `leave_odds` | `0.05` | Rasio awal nonnegatif. Untuk pengunjung netral, 0,05 / 1,05 ≈ 4,8% peluang keluar. |
| `fatigue_half_life` | `15m` | Waktu simulasi hingga kelelahan berkurang separuh. |
| `frustration_half_life` | `5m` | Waktu simulasi hingga frustrasi berkurang separuh. |
| `learning_rate` | `0.3` | Bagian selisih menuju imbalan kategori terbaru yang ditutup tiap tindakan selesai. |
| `habit_rate` | `0.2` | Bagian selisih menuju kebiasaan penuh yang ditutup tiap akhir kunjungan. |
| `habit_half_life` | `168h` | Waktu simulasi hingga kebiasaan berkurang separuh. |
| `zipf_exponent` | `1.15` | Nilai lebih tinggi memusatkan `.preferred` di awal daftar. Rentang 1,01–5. |

Waktu paruh harus positif. Laju pembelajaran dan kebiasaan berkisar 0–1. Nol menghentikan pembaruan tanpa menghapus nilai tersimpan. Kebiasaan tetap meluruh.

### Atur satu tindakan

Letakkan `think_time` sejajar dengan `method` dan `path`. Median dan sebaran bisa diubah sendiri-sendiri. Untuk menambah jeda dari respons, sertakan `from`, `multiplier`, dan `cap` sekaligus.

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

Untuk respons `{"data":{"duration_seconds":100}}`, impulsivitas 0,5 dan perhatian 1 menghasilkan jeda dasar 2 detik. Respons menambah 100 × 0,8 = 80 detik. Pada kecepatan 10×, penumpang menunggu **8,2 detik waktu nyata** jika respons cepat dan berhasil, sisa waktu cukup, dan tidak ada `Retry-After`. Pengunjung lain tetap bisa bertindak.

- Pengali harus positif dalam detik simulasi per unit. Batas berlaku hanya untuk tambahan, harus positif, dan maksimal 24h.
- Hanya respons akhir yang berhasil bisa menambah waktu. Kolom yang hilang, bukan angka, atau tidak positif diabaikan. Lihat [dampak respons lambat dan kegagalan](#4-perbarui-keadaan-dari-respons).
- Atur waktu pada induk rangkaian atau pengulangan. Grup paralel bisa mengganti jeda dasar tetapi tidak punya satu respons akhir untuk `from`.

**Memigrasikan skenario membaca?** Metrik kini hanya mencatat pengamatan. Ganti jeda implisit `words` dengan `think_time: {from: $.words, multiplier: 0.192, cap: 30m}` seperti pada [contoh membaca](examples/reading/entropy.yaml).

### Kalibrasi luring

Gunakan pengamatan anonim dari dua periode terpisah untuk pelatihan dan validasi. Jika tidak ada data sebanding, gunakan nilai bawaan atau asumsi eksplisit. Simpan contoh berikut sebagai `../stats.yaml`.

```yaml
training:   {p50: 5s, p95: 12s, leave_rate: 0.10}
validation: {p50: 5.1s, p95: 13s, leave_rate: 0.11}
```

- **Durasi jeda** dihitung dari akhir respons hingga keputusan berikutnya. Gunakan impulsivitas 0,5 dan perhatian 1. Kecualikan pengaturan khusus tindakan, tambahan waktu, dan jeda yang terpotong batas kunjungan. Kedua periode harus memenuhi `250ms < p50 <= p95 < 1m`.
- **Tingkat keluar** bersifat opsional. Bagi jumlah keluar sukarela dengan jumlah keputusan yang memenuhi syarat, tanpa keluar paksa. Gunakan keterlibatan 0,5, perhatian 1, serta kelelahan dan frustrasi nol. Berikan pecahan `[0, 1)` untuk kedua periode atau hilangkan keduanya.

Jalankan dari direktori utama repositori.

```sh
./entropy calibrate --config examples/shop/entropy.yaml --stats ../stats.yaml
```

Entropy mengestimasi `think_median` dan `think_spread` dari kuantil pelatihan dan mengubah tingkat keluar menjadi `leave_odds` bila tersedia. Semakin kecil galat validasi, semakin baik.

| Galat validasi | Bawaan toko | Hasil kalibrasi |
| --- | ---: | ---: |
| Rata-rata galat log absolut p50 dan p95 | 0,4228 | 0,0499 |
| Galat absolut probabilitas keluar | 6,24 poin persentase | 1,00 poin persentase |

Jika hasil membaik, kedua parameter waktu ditampilkan bersama. Rekomendasi peluang keluar terpisah. Gabungkan ke `simulation.behavior` lalu jalankan `./entropy validate --config entropy.yaml`. Pengaturan tindakan tetap diutamakan.

Kalibrasi hanya membaca berkas lokal tanpa mengirim permintaan, membuka dunia, atau menulis ulang YAML. Uji pembelajaran, retensi, popularitas, dan konversi secara terpisah.

## Dasbor

**Ringkasan** menampilkan pengunjung aktif, jadwal keputusan, dan kecepatan respons API.

![Jadwal keputusan, volume permintaan, dan persentil latensi](.github/images/overview.png)

**Bandingkan simulasi** memperlihatkan apakah laju permintaan dan latensi P95 berubah bersamaan. Tangkapan layar memakai waktu dipercepat dan port lokal lain untuk API contoh.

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

Entropy berupa satu berkas biner Go dengan dasbor tertanam dan penyimpanan lokal. Simulasi dapat berjalan tanpa proses Node.js atau server basis data terpisah.

| Bagian | Teknologi | Fungsi |
| --- | --- | --- |
| CLI dan HTTP | Go 1.27.1, `flag`, `net/http`, `encoding/json` | Membaca perintah, mengirim permintaan, dan melayani API dasbor. |
| Simulasi | Goroutine, kanal, `container/heap`, `x/sync/errgroup` | Membuat pengunjung secara konkuren dan menjadwalkan keputusan. |
| Skenario | YAML, `go.yaml.in/yaml/v3` | Membaca dan menyunting persona, rutinitas, tindakan, serta aturan respons. |
| Penyimpanan | Pebble v2 | Menyimpan keadaan, operasi tulis tertunda, dan riwayat peristiwa. |
| Dasbor | JavaScript, JSX, React 19, React DOM | Menampilkan kendali, editor konfigurasi, laporan, dan panduan. |
| Visualisasi | Recharts, D3 Time, SVG | Menggambar metrik dan perjalanan interaktif serta mengelompokkan peristiwa. |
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
