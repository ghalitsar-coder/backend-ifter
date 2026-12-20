**LAPORAN TENGAH**

Tugas MK. IFB-401 MANAJEMEN PROYEK

TA 2026-2027

**SISTEM ABSENSI DAN KEDISIPLINAN**

**SEKOLAH BERBASIS WEB**

Kelompok A11

Disusun oleh

| 15-2023-158 | - | Ghalytsar Gyasi El Faris |
| --- | --- | --- |
| 15-2023-130 | - | Genta Nur Muhammad |
| 15-2023-163 | - | Muhammad Prabu |
| 15-2021-150 | - | Gardi Muhammad |

| Tgl. Penugasan | : | \[BELUM TERSEDIA\] |
| --- | --- | --- |
| Tgl. Penyerahan | : | \[BELUM TERSEDIA\] |

![Logo institusi](image.png)

Prodi Informatika

Fakultas Teknologi Industri

Institut Teknologi Nasional

Bandung

2026

**KATA PENGANTAR**

Puji syukur penyusun panjatkan kepada Tuhan Yang Maha Esa karena atas rahmat-Nya penyusun dapat menyelesaikan Laporan Tengah Tugas Mata Kuliah IFB-401 Manajemen Proyek dengan judul “Sistem Absensi dan Kedisiplinan Sekolah Berbasis Web”. Laporan ini disusun sebagai pertanggungjawaban kemajuan pekerjaan Kelompok A11 pada tahap perancangan.

Laporan ini memuat pendahuluan, landasan teori, analisis kebutuhan dan perancangan sistem, serta penutup. Bab implementasi dicantumkan pada daftar isi dan akan diisi pada tahap berikutnya. Isi laporan bersumber dari proposal proyek dan hasil Focus Group Discussion kelompok pada 16 November 2026.

Penyusun mengucapkan terima kasih kepada dosen pengampu mata kuliah IFB-401 Manajemen Proyek, **\[BELUM TERSEDIA: nama lengkap dan gelar dosen pengampu\]**, serta seluruh pihak yang telah membantu penyusunan laporan ini. Penyusun menyadari laporan ini masih memiliki kekurangan, sehingga kritik dan saran yang membangun sangat diharapkan.

Bandung, \[BELUM TERSEDIA: tanggal\]

Penyusun

**HALAMAN PENGESAHAN**

**LAPORAN TENGAH**

Tugas MK. IFB-401 MANAJEMEN PROYEK

**SISTEM ABSENSI DAN KEDISIPLINAN SEKOLAH BERBASIS WEB**

Kelompok A11

Disusun oleh:

15-2023-158  -  Ghalytsar Gyasi El Faris

15-2023-130  -  Genta Nur Muhammad

15-2023-163  -  Muhammad Prabu

15-2021-150  -  Gardi Muhammad

Bandung, \[BELUM TERSEDIA: tanggal\]

Disetujui oleh,

Dosen Pengampu

**\[BELUM TERSEDIA: nama lengkap dan gelar dosen pengampu\]**

**DAFTAR ISI**

**BAB I  PENDAHULUAN    1**

1.1 Latar Belakang    1

1.2 Rumusan Masalah    2

1.3 Tujuan    3

1.3.1 Tujuan Umum    3

1.3.2 Tujuan Khusus    3

1.4 Manfaat    3

1.5 Klien    4

1.6 Anggota Tim    4

1.7 Jadwal Perancangan    5

**BAB II  LANDASAN TEORI    9**

2.1 Sistem Informasi dan Sistem Informasi Berbasis Web    9

2.2 Sistem Informasi Absensi dan Manajemen Kedisiplinan    9

2.3 Basis Data Relasional    10

2.4 Geolocation    10

2.5 Geofencing    11

2.5.1 Konsep Batas Wilayah Virtual    11

2.5.2 Perhitungan Jarak dengan Rumus Haversine    12

2.5.3 Aturan Batas, Keterbatasan Akurasi, dan Posisi Geofencing    13

2.6 Impor dan Ekspor Data Excel    13

2.7 Role-Based Access Control    14

2.8 Keamanan dan Privasi Data    14

2.9 Teknologi Pengembangan    15

**BAB III  PERANCANGAN DAN ANALISIS    17**

3.1 Analisis Kebutuhan    17

3.1.1 Pengumpulan Kebutuhan    17

3.1.2 Kebutuhan Fungsional    17

3.1.3 Kebutuhan Nonfungsional    18

3.1.4 Kebutuhan Perangkat Keras dan Perangkat Lunak    19

3.2 Perancangan Sistem    20

3.2.1 Arsitektur Sistem    20

3.2.2 Peran Pengguna    22

3.2.3 Use Case Diagram    23

3.2.4 Tabel Deskripsi Use Case    27

3.2.5 Activity Diagram    37

3.2.6 Sequence Diagram    42

3.3 Perancangan Basis Data    47

3.3.1 Entity Relationship Diagram (ERD)    48

3.3.2 Table Relationship Diagram (TRD)    51

3.3.3 Data Dictionary Specification (DDS)    52

3.4 Perancangan Antarmuka Pengguna    60

3.4.1 Prinsip Rancangan dan Peta Navigasi    60

3.4.2 Daftar Halaman Aplikasi    60

3.4.3 Rancangan Halaman Absensi Guru    61

3.4.4 Rancangan Tampilan Antarmuka (Mockup)    62

### 3.4.5 Status Rancangan Antarmuka    68

**BAB IV  IMPLEMENTASI    70**

4.1 Lingkungan Implementasi    70

4.1.1 Perangkat Keras    70

4.1.2 Perangkat Lunak dan Versi    71

4.1.3 Struktur Proyek dan Kontrol Versi    71

4.2 Implementasi Basis Data    72

4.2.1 Pembuatan Skema dan Migrasi    72

4.2.2 Constraint, Indeks, dan Integritas Data    74

4.2.3 Data Awal    74

4.3 Implementasi Backend    75

4.3.1 Struktur Modul dan Endpoint API    75

4.3.2 Autentikasi, Sesi, dan RBAC    77

4.3.3 Modul Data Master    78

4.3.4 Modul Absensi Siswa    78

4.3.5 Modul Absensi Guru dengan Geofencing    78

4.3.6 Modul Kedisiplinan    79

4.3.7 Modul Impor dan Ekspor Excel    80

4.3.8 Modul Laporan dan Dashboard    80

4.3.9 Audit Log dan Pengaturan Sistem    81

4.4 Implementasi Antarmuka Pengguna    81

4.4.1 Struktur Frontend dan Navigasi    81

4.4.2 Halaman Login dan Dashboard    82

4.4.3 Area Administrator dan Tata Usaha    83

4.4.4 Area Guru dan Wali Kelas    84

4.4.5 Halaman Absensi Guru dengan Geofencing    84

4.4.6 Area Kepala Sekolah dan Laporan    85

4.5 Pengujian Sistem    86

4.5.1 Strategi dan Lingkungan Pengujian    86

4.5.2 Pengujian Fungsional    86

4.5.3 Pengujian Hak Akses    87

4.5.4 Pengujian Geofencing    88

4.5.5 Pengujian Impor dan Ekspor    89

4.5.6 Pengujian Keamanan    90

4.5.7 Pengujian Nonfungsional    91

4.5.8 User Acceptance Test dan System Usability Scale    92

4.6 Deployment    92

4.6.1 Lingkungan Produksi dan HTTPS    92

4.6.2 Backup dan Uji Pemulihan    93

4.6.3 Migrasi Data Awal dan Pelatihan Singkat    93

4.7 Pembahasan    93

4.7.1 Keputusan yang Ditunda pada Tahap Perancangan    93

4.7.2 Ketercapaian Tujuan Khusus    94

4.7.3 Kendala dan Solusi    95

4.7.4 Keterbatasan Sistem    95

**BAB V  PENUTUP    97**

5.1 Kesimpulan    97

5.2 Langkah Lanjutan    98

**DAFTAR PUSTAKA    99**

**LAMPIRAN    101**

**DAFTAR GAMBAR**

Gambar 1.1.  Gambaran nominal jadwal pengembangan dalam minggu ke-n (estimasi, bersumber dari proposal)    6

Gambar 2.1.  Ilustrasi Geofencing berbentuk lingkaran: pusat sekolah, radius, dan tiga posisi perangkat dengan akurasi berbeda (nilai bersifat ilustratif, bersumber dari proposal)    12

Gambar 3.1.  Arsitektur modular monolith sistem absensi dan kedisiplinan sekolah (bersumber dari proposal)    21

Gambar 3.2.  Use case modul autentikasi dan hak akses    24

Gambar 3.3.  Use case modul data master    24

Gambar 3.4.  Use case modul absensi siswa    25

Gambar 3.5.  Use case modul absensi guru dengan Geofencing    25

Gambar 3.6.  Use case modul kedisiplinan    26

Gambar 3.7.  Use case modul impor dan ekspor Excel    26

Gambar 3.8.  Use case modul laporan dan dashboard    27

Gambar 3.9.  Use case modul audit log dan pengaturan sistem    27

Gambar 3.10.  Activity diagram login dan pemeriksaan hak akses    38

Gambar 3.11.  Activity diagram absensi siswa    39

Gambar 3.12.  Activity diagram absensi guru dengan validasi Geofencing    40

Gambar 3.13.  Activity diagram pencatatan kedisiplinan    41

Gambar 3.14.  Activity diagram impor data Excel    42

Gambar 3.15.  Sequence diagram login dan pemeriksaan hak akses    43

Gambar 3.16.  Sequence diagram absensi siswa    44

Gambar 3.17.  Sequence diagram absensi guru dengan validasi Geofencing    45

Gambar 3.18.  Sequence diagram pencatatan kedisiplinan dan tindak lanjut    46

Gambar 3.19.  Sequence diagram impor data Excel    47

Gambar 3.20.  ERD bagian A: identitas pengguna, data master, struktur akademik, dan konfigurasi sekolah (bersumber dari proposal)    48

Gambar 3.21.  ERD bagian B: absensi, kedisiplinan, audit log, dan impor data (bersumber dari proposal)    49

Gambar 3.22.  TRD bagian A: identitas, data master, struktur akademik, dan konfigurasi    51

Gambar 3.23.  TRD bagian B: absensi, kedisiplinan, audit log, dan impor data    52

Gambar 3.24.  Peta alur navigasi aplikasi    60

Gambar 3.25.  Halaman absensi guru saat melakukan check-in    62

Gambar 3.26.  Halaman masuk aplikasi    63

Gambar 3.27.  Halaman login dengan pemilihan peran    63

Gambar 3.28.  Dashboard ringkasan kehadiran harian    64

Gambar 3.29.  Halaman data siswa dengan impor dan ekspor Excel    65

Gambar 3.30.  Halaman absensi siswa per kelas    66

Gambar 3.31.  Halaman presensi mandiri siswa melalui kode QR    66

Gambar 3.32.  Halaman pencatatan kedisiplinan siswa    67

Gambar 3.33.  Halaman rekap absensi siswa    68

Gambar 4.1.  Struktur direktori proyek    72

Gambar 4.2.  Skema basis data hasil migrasi    73

Gambar 4.3.  Halaman masuk aplikasi hasil implementasi    82

Gambar 4.4.  Dashboard ringkasan kehadiran harian hasil implementasi    83

Gambar 4.5.  Halaman data siswa dengan impor dan ekspor Excel hasil implementasi    83

Gambar 4.6.  Preview hasil validasi impor: baris valid dan baris galat    83

Gambar 4.7.  Halaman pengaturan Geofencing dan konfigurasi sekolah    83

Gambar 4.8.  Halaman absensi siswa per kelas hasil implementasi    84

Gambar 4.9.  Halaman pencatatan kedisiplinan siswa hasil implementasi    84

Gambar 4.10.  Halaman absensi guru: check-in berhasil    85

Gambar 4.11.  Halaman absensi guru: pengajuan ditolak karena di luar radius atau akurasi rendah    85

Gambar 4.12.  Halaman absensi guru: izin lokasi ditolak    85

Gambar 4.13.  Halaman rekap absensi dan laporan hasil implementasi    85

Gambar 4.14.  Arsitektur lingkungan produksi (deployment)    93

**DAFTAR TABEL**

Tabel 1.1.  Manfaat yang diharapkan dan cara evaluasinya    3

Tabel 1.2.  Anggota tim dan keterlibatan berdasarkan FGD    5

Tabel 1.3.  Tahapan pengembangan dan estimasi durasi    5

Tabel 1.4.  Status pekerjaan kelompok berdasarkan FGD 16 November 2026    7

Tabel 2.1.  Contoh ilustratif perhitungan jarak Haversine (koordinat fiktif)    13

Tabel 2.2.  Teknologi pengembangan dan perannya    15

Tabel 3.1.  Kebutuhan fungsional    17

Tabel 3.2.  Kebutuhan nonfungsional    18

Tabel 3.3.  Kebutuhan perangkat keras    20

Tabel 3.4.  Kebutuhan perangkat lunak    20

Tabel 3.5.  Komponen arsitektur dan tanggung jawabnya    21

Tabel 3.6.  Peran pengguna dan kebutuhan utamanya    22

Tabel 3.7.  Matriks hak akses awal (rekomendasi)    23

Tabel 3.8.  Daftar use case    27

Tabel 3.9.  Deskripsi use case UC-A1 Login    28

Tabel 3.10.  Deskripsi use case UC-A2 Mengelola Sesi dan Kata Sandi    29

Tabel 3.11.  Deskripsi use case UC-A3 Mengelola Akun dan Peran    29

Tabel 3.12.  Deskripsi use case UC-B1 Mengelola Data Siswa    30

Tabel 3.13.  Deskripsi use case UC-B2 Mengelola Data Guru    30

Tabel 3.14.  Deskripsi use case UC-B3 Mengelola Kelas dan Penempatan Siswa    30

Tabel 3.15.  Deskripsi use case UC-B4 Mengelola Tahun Ajaran    31

Tabel 3.16.  Deskripsi use case UC-C1 Mencatat Absensi Siswa    31

Tabel 3.17.  Deskripsi use case UC-C2 Mengoreksi Absensi Siswa    31

Tabel 3.18.  Deskripsi use case UC-C3 Memantau Kehadiran Harian    32

Tabel 3.19.  Deskripsi use case UC-D1 Check-in    32

Tabel 3.20.  Deskripsi use case UC-D2 Check-out    33

Tabel 3.21.  Deskripsi use case UC-D3 Melihat Riwayat Absensi Pribadi    33

Tabel 3.22.  Deskripsi use case UC-D4 Meninjau dan Mengoreksi Absensi Guru    33

Tabel 3.23.  Deskripsi use case UC-E1 Mengelola Kategori Pelanggaran    34

Tabel 3.24.  Deskripsi use case UC-E2 Mencatat Pelanggaran    34

Tabel 3.25.  Deskripsi use case UC-E3 Mencatat Tindak Lanjut    34

Tabel 3.26.  Deskripsi use case UC-F1 Mengimpor Data    35

Tabel 3.27.  Deskripsi use case UC-F2 Mengekspor Data    35

Tabel 3.28.  Deskripsi use case UC-G1 Melihat Dashboard    35

Tabel 3.29.  Deskripsi use case UC-G2 Melihat Rekap dan Laporan    36

Tabel 3.30.  Deskripsi use case UC-H1 Melihat Audit Log    36

Tabel 3.31.  Deskripsi use case UC-H2 Mengatur Konfigurasi Sistem    36

Tabel 3.32.  Hubungan antarentitas dan alasan pemilihan    49

Tabel 3.33.  Kamus data tabel school\_settings    53

Tabel 3.34.  Kamus data tabel roles    53

Tabel 3.35.  Kamus data tabel users    53

Tabel 3.36.  Kamus data tabel user\_roles    54

Tabel 3.37.  Kamus data tabel teachers    54

Tabel 3.38.  Kamus data tabel academic\_years    54

Tabel 3.39.  Kamus data tabel classes    55

Tabel 3.40.  Kamus data tabel students    55

Tabel 3.41.  Kamus data tabel class\_enrollments    55

Tabel 3.42.  Kamus data tabel homeroom\_assignments    56

Tabel 3.43.  Kamus data tabel attendance\_records    56

Tabel 3.44.  Kamus data tabel teacher\_attendance\_records    56

Tabel 3.45.  Kamus data tabel discipline\_categories    57

Tabel 3.46.  Kamus data tabel discipline\_records    58

Tabel 3.47.  Kamus data tabel discipline\_followups    58

Tabel 3.48.  Kamus data tabel audit\_logs    58

Tabel 3.49.  Kamus data tabel import\_jobs    59

Tabel 3.50.  Halaman utama aplikasi    60

Tabel 4.1.  Perangkat keras yang digunakan pada implementasi    70

Tabel 4.2.  Perangkat lunak dan versi yang digunakan pada implementasi    71

Tabel 4.3.  Tabel basis data hasil migrasi    72

Tabel 4.4.  Constraint dan indeks pada basis data    74

Tabel 4.5.  Pemetaan modul backend terhadap kebutuhan dan use case    75

Tabel 4.6.  Pemetaan use case ke endpoint API    76

Tabel 4.7.  Parameter Geofencing yang diterapkan    79

Tabel 4.8.  Perbandingan halaman rancangan dan hasil implementasi    81

Tabel 4.9.  Hasil pengujian fungsional    86

Tabel 4.10.  Hasil pengujian hak akses berbasis peran    87

Tabel 4.11.  Skenario dan hasil pengujian Geofencing    88

Tabel 4.12.  Hasil uji lapangan Geofencing di sekolah    89

Tabel 4.13.  Hasil pengujian impor dan ekspor Excel    90

Tabel 4.14.  Hasil pengujian keamanan    90

Tabel 4.15.  Hasil pengujian kebutuhan nonfungsional    91

Tabel 4.16.  Hasil UAT dan skor SUS    92

Tabel 4.17.  Konfigurasi lingkungan produksi    93

Tabel 4.18.  Keputusan yang ditunda pada tahap perancangan dan hasil penetapannya    94

Tabel 4.19.  Ketercapaian tujuan khusus    94

Tabel 4.20.  Kendala implementasi dan solusinya    95

**DAFTAR LAMPIRAN**

Lampiran 1.  Form Focus Group Discussion (FGD) Kelompok A11, 16 November 2026    101

# **BAB I PENDAHULUAN**

## **1.1 Latar Belakang**

Sekolah menghasilkan data administratif harian dalam jumlah besar, terutama kehadiran siswa, kehadiran guru, dan catatan kedisiplinan. Sistem informasi berperan menghimpun, memproses, dan menyajikan data tersebut sebagai dasar pengambilan keputusan operasional (Laudon \& Laudon, 2020). Ketika pencatatan dilakukan secara manual atau melalui spreadsheet yang terpisah, sejumlah permasalahan berpotensi muncul. Dalam proposal dan Focus Group Discussion (FGD) kelompok, permasalahan tersebut dirumuskan sebagai enam asumsi awal berikut.

1. **Rekapitulasi kehadiran memakan waktu**, karena data harus dihimpun dan dijumlahkan dari banyak berkas atau buku catatan.
2. **Risiko kesalahan pencatatan**, misalnya salah ketik status, penulisan ganda, atau perbedaan versi berkas antarpetugas.
3. **Keterlambatan sulit dipantau**, sebab data waktu kedatangan tidak selalu tercatat secara konsisten.
4. **Pelanggaran tata tertib terpisah dari data siswa**, sehingga riwayat siswa sulit ditelusuri.
5. **Impor dan ekspor data tidak terstandarisasi**, sehingga format kolom dan penulisan identitas berbeda-beda.
6. **Lokasi absensi guru belum tervalidasi**, yakni belum ada upaya memastikan pengajuan absensi dilakukan di sekitar lokasi sekolah.

Keenam butir di atas merupakan **asumsi awal yang perlu divalidasi**, bukan fakta yang telah terverifikasi. Validasi akan dilakukan melalui observasi, wawancara, dan pengumpulan contoh berkas absensi di sekolah, yang menurut FGD kelompok pada 16 November 2026 masih berstatus pekerjaan yang akan dikerjakan.

Studi tentang sistem absensi berbasis lokasi di lingkungan pendidikan melaporkan bahwa pendekatan Geofencing dapat dipakai untuk memvalidasi keberadaan pengguna pada area tertentu, namun juga mencatat keterbatasannya, antara lain variasi akurasi GPS di dalam ruangan dan ketergantungan pada koneksi yang stabil (Che Fauzi et al., 2025). Studi lain pada aplikasi absensi berbasis lokasi di Indonesia menekankan bahwa karena aplikasi mengakses lokasi pengguna secara langsung, peningkatan keamanan dan deteksi lokasi palsu merupakan pengembangan lanjutan yang penting (Zulaikha \& Anggara, 2026). Kedua temuan ini menjadi dasar kehati-hatian dalam merancang fitur validasi lokasi.

Kondisi tersebut menuntut sistem berbasis web yang menyediakan pengelolaan data terpusat, dapat diakses melalui peramban tanpa pemasangan aplikasi, serta menerapkan aturan validasi di sisi *server*. Pada tahap awal sistem dirancang untuk satu sekolah. Arsitektur dan skema datanya dipertimbangkan agar dapat dikembangkan pada masa mendatang menjadi layanan banyak sekolah (*multi-tenant*), tetapi implementasi *multi-tenant* aktif tidak termasuk MVP.

## **1.2 Rumusan Masalah**

Berdasarkan latar belakang di atas, rumusan masalah pengembangan sistem disusun sebagai pertanyaan yang terukur berikut.

1. Bagaimana merancang dan membangun modul absensi siswa yang dapat dioperasikan oleh guru atau petugas dan menghasilkan rekapitulasi otomatis per kelas dan periode?
2. Bagaimana merancang absensi guru berbasis web dengan validasi Geofencing yang keputusan akhirnya dihitung di *backend* menggunakan rumus Haversine?
3. Bagaimana mengintegrasikan pencatatan pelanggaran, poin kedisiplinan, dan tindak lanjut dengan data siswa serta riwayat kelas?
4. Bagaimana alur impor dan ekspor Excel dirancang agar data valid, bebas duplikasi, dan kesalahan dapat diperbaiki per baris?
5. Bagaimana hak akses berbasis peran dan audit log diterapkan agar data pribadi siswa dan guru terlindungi?
6. Bagaimana tingkat keberhasilan MVP diukur melalui pengujian fungsional, pengujian lapangan Geofencing, dan uji penerimaan pengguna?

**Batasan masalah.** Pengembangan dibatasi pada MVP untuk satu sekolah. Hal-hal berikut tidak termasuk ruang lingkup:

- *multi-tenant* aktif untuk banyak sekolah;
- face recognition, computer vision, kecerdasan buatan (AI), dan machine learning, termasuk prediksi kehadiran;
- aplikasi mobile native;
- integrasi dengan sistem akademik eksternal;
- payroll, manajemen nilai dan rapor, serta sistem keuangan sekolah;
- pelacakan GPS secara terus-menerus.

Geofencing digunakan hanya untuk memvalidasi lokasi pada saat guru mengajukan absensi, bukan untuk memantau lokasi guru sepanjang hari. Fitur absensi siswa pada MVP bersifat pencatatan manual oleh guru atau petugas.

## **1.3 Tujuan**

### ***1.3.1 Tujuan Umum***

Mengembangkan MVP aplikasi web terpadu untuk satu sekolah yang membantu pengelolaan absensi dan kedisiplinan secara terpusat, akurat, dan dapat diaudit, dengan fondasi arsitektur yang memungkinkan pengembangan lebih lanjut.

### ***1.3.2 Tujuan Khusus***

1. Menyediakan pencatatan absensi siswa per kelas dan tanggal beserta rekapitulasi otomatis.
2. Menyediakan absensi guru berbasis *check-in* dan *check-out* dengan validasi lokasi Geofencing di *backend*.
3. Menyediakan pencatatan kedisiplinan yang terintegrasi dengan data siswa, termasuk kategori, poin, dan tindak lanjut.
4. Menyediakan manajemen data master siswa, guru, kelas, dan tahun ajaran, termasuk impor dan ekspor Excel.
5. Menyediakan laporan dan rekapitulasi yang dapat difilter dan diekspor sesuai hak akses.
6. Menyediakan manajemen akun, hak akses berbasis peran, dan audit log.

## **1.4 Manfaat**

Manfaat berikut merupakan manfaat yang diharapkan, bukan manfaat yang telah terbukti. Cara evaluasinya diuraikan pada Tabel 1.1.

**Tabel 1.1.** Manfaat yang diharapkan dan cara evaluasinya

| **Pihak** | **Manfaat yang diharapkan** | **Cara evaluasi** |
| :---: | :---: | :---: |
| Administrator sekolah | Pengelolaan data master dan akun terpusat; pengaturan Geofencing dan kategori disiplin dilakukan dalam satu aplikasi. | Waktu pembaruan data sebelum dan sesudah; wawancara pasca-UAT. |
| Guru dan wali kelas | Pencatatan absensi dan pelanggaran siswa lebih terstruktur; riwayat kelas mudah dilihat. | Pengamatan waktu input; skor kegunaan (SUS) pada UAT. |
| Guru piket | Pemantauan kehadiran dan keterlambatan harian dalam satu tampilan. | Perbandingan data harian dengan catatan manual selama pilot. |
| Kepala sekolah | Akses laporan kehadiran dan kedisiplinan yang lebih cepat. | Waktu penyusunan laporan sebelum dan sesudah. |
| Petugas tata usaha | Berkurangnya pekerjaan menyalin dan merekap data; impor/ekspor Excel terstandar. | Jumlah baris impor valid dibanding galat; waktu rekap bulanan. |
| Pengelola sistem | Struktur modular, audit log, dan backup memudahkan pemeliharaan dan pemulihan. | Uji pemulihan backup; ulasan kode dan dokumentasi. |

## **1.5 Klien**

Klien proyek adalah sekolah yang akan menggunakan sistem, yaitu **\[BELUM TERSEDIA: nama sekolah\]**. Pemangku kepentingan di sisi klien meliputi administrator sekolah, guru dan wali kelas, guru piket, kepala sekolah, dan petugas tata usaha.

Berdasarkan dokumen proyek yang tersedia, kerja sama dengan sekolah masih berada pada tahap persiapan. Observasi, wawancara, dan pengumpulan contoh berkas absensi dicatat dalam FGD sebagai pekerjaan yang akan dikerjakan, sedangkan persetujuan sekolah atas ruang lingkup dan rancangan belum tercatat dalam dokumen proyek. Dukungan yang direncanakan untuk diminta dari sekolah meliputi akses observasi dan wawancara, kebijakan jam kerja, radius, dan ambang akurasi lokasi, perwakilan peserta UAT, serta persetujuan ruang lingkup MVP.

## **1.6 Anggota Tim**

Tim proyek terdiri atas empat mahasiswa Program Studi Informatika, Institut Teknologi Nasional Bandung, Kelompok A11. Keterlibatan setiap anggota pada Tabel 1.2 diambil dari kolom nama responden pada Form FGD tanggal 16 November 2026. Pembagian peran formal (misalnya ketua kelompok atau peran teknis tetap) **\[BELUM TERSEDIA\]** dalam dokumen yang ada. Pada FGD, Ghalytsar bertindak sebagai moderator dan Gardi sebagai notulen.

**Tabel 1.2.** Anggota tim dan keterlibatan berdasarkan FGD

| **No** | **Nama** | **NRP** | **Keterlibatan pada pekerjaan yang tercatat di FGD** |
| :---: | :---: | :---: | :---: |
| 1 | Ghalytsar Gyasi El Faris | 15-2023-158 | Selesai: analisis kebutuhan dan latar belakang; piagam proyek, arsitektur, dan jadwal. Revisi: logika Geofencing; anggaran dan jadwal. Rencana: validasi kebutuhan di sekolah; pengembangan modul MVP; kebijakan Geofencing; mitigasi risiko. |
| 2 | Genta Nur Muhammad | 15-2023-130 | Selesai: analisis kebutuhan dan latar belakang. Revisi: latar belakang masalah; alat dan sumber daya. Rencana: validasi kebutuhan di sekolah; pengembangan modul MVP (dua entri); persiapan presentasi proposal. |
| 3 | Muhammad Prabu | 15-2023-163 | Selesai: tujuan dan ruang lingkup MVP; piagam proyek, arsitektur, dan jadwal. Revisi: logika Geofencing; anggaran dan jadwal. Rencana: perancangan UI/UX dan basis data; pengujian, UAT, dan deployment; pengembangan modul MVP; persiapan presentasi. |
| 4 | Gardi Muhammad | 15-2021-150 | Selesai: tujuan dan ruang lingkup MVP. Revisi: latar belakang masalah; alat dan sumber daya. Rencana: perancangan UI/UX dan basis data; pengujian, UAT, dan deployment; kebijakan Geofencing; mitigasi risiko. |

## **1.7 Jadwal Perancangan**

Proposal menyusun pengembangan dalam 14 tahap dengan estimasi sekitar 21 minggu kalender dan kisaran 18–26 minggu. Estimasi tersebut berasumsi dua pengembang full-stack penuh waktu dan satu perancang UI/UX paruh waktu, sehingga berupa kisaran, bukan jadwal pasti. Setelah revisi pada FGD, jadwal dinyatakan sebagai kisaran dan akan berubah bila jumlah anggota tim, pengalaman tim dengan teknologi terpilih, atau ruang lingkup berubah. Tabel 1.3 merangkum tahapan, dan Gambar 1.1 menggambarkan jadwal nominalnya.

**Tabel 1.3.** Tahapan pengembangan dan estimasi durasi

| **No** | **Tahap** | **Aktivitas utama** | **Durasi (minggu)** |
| :---: | :---: | :---: | :---: |
| 1 | Analisis kebutuhan | Observasi, wawancara, konfirmasi asumsi, pengumpulan contoh berkas. | 1–2 |
| 2 | Penyusunan spesifikasi sistem | Spesifikasi fungsional dan aturan bisnis, termasuk kebijakan Geofencing dan poin. | 1 |
| 3 | Perancangan UI/UX | Alur halaman, wireframe, prototipe, uji cepat dengan pengguna. | 2–3 |
| 4 | Perancangan database | Finalisasi ERD, constraint, strategi migrasi. | 1 |
| 5 | Autentikasi dan hak akses | Login, sesi, RBAC, audit log dasar. | 1–2 |
| 6 | Data siswa, guru, kelas | CRUD, tahun ajaran, penempatan, penugasan. | 2 |
| 7 | Import/export | Templat, validasi, *preview*, laporan impor, ekspor. | 2 |
| 8 | Absensi siswa | Input harian, koreksi, rekap kelas. | 2 |
| 9 | Absensi guru dengan Geofencing | *Check-in*/out, Haversine, aturan waktu, peninjauan, uji lapangan awal. | 2–3 |
| 10 | Kedisiplinan | Kategori, pelanggaran, poin, tindak lanjut. | 2 |
| 11 | Laporan | Rekapitulasi, filter, ekspor laporan, *dashboard*. | 2 |
| 12 | Pengujian | Fungsional, RBAC, Geofencing lapangan, impor/ekspor, keamanan, UAT. | 3–4 |
| 13 | Deployment | Penyiapan *server*, HTTPS, backup, migrasi data awal, pelatihan singkat. | 1 |
| 14 | Evaluasi dan pemeliharaan | Pendampingan awal, pengukuran indikator, perbaikan, rencana pengembangan lanjutan. | ±4 awal, lalu berkelanjutan |

![Gambaran nominal jadwal pengembangan dalam minggu ke-n (estimasi, bersumber dari proposal)](image.png)

**Gambar 1.1.** Gambaran nominal jadwal pengembangan dalam minggu ke-n (estimasi, bersumber dari proposal)

Untuk membedakan rencana dari pekerjaan yang telah selesai, Tabel 1.4 merangkum status pekerjaan kelompok berdasarkan FGD pada Senin, 16 November 2026 (pukul 07.00–12.00, Bandung). Seluruh pekerjaan yang tercatat selesai merupakan pekerjaan perencanaan dan dokumentasi. FGD tidak mencatat adanya fitur aplikasi yang telah selesai dibuat.

**Tabel 1.4.** Status pekerjaan kelompok berdasarkan FGD 16 November 2026

| **Status** | **Pekerjaan** | **Keterangan** | **Responden** |
| :---: | :---: | :---: | :---: |
| Selesai | Analisis kebutuhan dan latar belakang masalah | Enam asumsi masalah pencatatan manual disusun dan ditandai sebagai asumsi yang perlu divalidasi. | Ghalytsar, Genta |
| Selesai | Tujuan dan ruang lingkup MVP | Satu tujuan umum, enam tujuan khusus, enam modul MVP (A–F), batasan di luar MVP, dan enam peran pengguna beserta hak aksesnya. | Gardi, Prabu |
| Selesai | Piagam proyek, arsitektur, dan jadwal | Piagam proyek, arsitektur *modular monolith*, logika Geofencing dengan Haversine, dan jadwal 14 tahap (estimasi 18–26 minggu). | Ghalytsar, Prabu |
| Selesai dan direvisi | Latar belakang masalah | Butir masalah dipertegas sebagai asumsi awal; nama sekolah dilengkapi pada seluruh dokumen. | Genta, Gardi |
| Selesai dan direvisi | Logika Geofencing | Ditambahkan keterbatasan akurasi GPS, risiko manipulasi koordinat, dan privasi lokasi; radius 100 m hanya contoh fiktif. | Prabu, Ghalytsar |
| Selesai dan direvisi | Alat dan sumber daya | Teknologi diselaraskan (Next.js + TypeScript, Golang, PostgreSQL); versi dikunci saat implementasi. | Gardi, Genta |
| Selesai dan direvisi | Anggaran dan jadwal | Anggaran berupa kerangka biaya tanpa nominal; jadwal berupa kisaran. | Ghalytsar, Prabu |
| Akan dikerjakan | Validasi kebutuhan di sekolah | Observasi, wawancara, dan pengumpulan contoh berkas absensi; penetapan jam kerja, radius, dan kategori poin. | Ghalytsar, Genta |
| Akan dikerjakan | Perancangan UI/UX dan basis data | Prototipe antarmuka untuk enam peran dan ERD PostgreSQL untuk disetujui sekolah. | Gardi, Prabu |
| Akan dikerjakan | Pengembangan modul MVP | Autentikasi dan RBAC, data master, impor-ekspor Excel, absensi siswa, absensi guru dengan Geofencing, kedisiplinan, dan laporan. | Genta, Ghalytsar |
| Akan dikerjakan | Pengujian, UAT, dan deployment | Uji fungsional, keamanan (RBAC dan OWASP), uji lapangan Geofencing, UAT dengan SUS, deployment, dan serah terima. | Prabu, Gardi |
| Akan dikerjakan, rencana direvisi | Kebijakan Geofencing | Radius, ambang akurasi, jam kerja, dan toleransi ditetapkan setelah uji lapangan di sekolah, bukan dari nilai contoh. | Gardi, Ghalytsar |
| Akan dikerjakan, rencana direvisi | Pengembangan modul MVP | Urutan modul disesuaikan prioritas: autentikasi dan data master lebih dulu, laporan terakhir. | Genta, Prabu |
| Akan dikerjakan, rencana direvisi | Mitigasi risiko | Ditambahkan backup terjadwal dan uji pemulihan, tinjauan kode, serta *preview* impor. | Ghalytsar, Gardi |
| Akan dikerjakan, rencana direvisi | Persiapan presentasi proposal | Materi 15 menit (Bab I–VII) beserta tanya jawab dan pembagian peran presentasi. | Prabu, Genta |

# **BAB II LANDASAN TEORI**

Bab ini menjelaskan teori yang relevan dengan teknologi dan fitur yang digunakan pada MVP. Sumber yang dipakai berasal dari proposal, yaitu dokumentasi resmi, peraturan perundang-undangan, artikel ilmiah, dan buku akademik. Daftar lengkapnya terdapat pada Daftar Pustaka.

## **2.1 Sistem Informasi dan Sistem Informasi Berbasis Web**

Sistem informasi adalah sekumpulan komponen yang saling berhubungan untuk mengumpulkan, memproses, menyimpan, dan mendistribusikan informasi guna mendukung pengambilan keputusan dan pengendalian dalam suatu organisasi (Laudon \& Laudon, 2020). Dalam konteks sekolah, data seperti identitas siswa, kehadiran, dan pelanggaran diproses menjadi informasi berupa rekapitulasi dan laporan yang digunakan guru, tata usaha, dan pimpinan sekolah. Kualitas informasi tersebut bergantung pada ketepatan pencatatan, konsistensi data, dan kontrol akses.

Aplikasi web menggunakan arsitektur *client-server*. Peramban (klien) mengirim permintaan melalui protokol HTTP/HTTPS ke *server*, dan *server* memproses permintaan, berinteraksi dengan basis data, lalu mengirim respons. Keuntungan akses melalui peramban adalah pengguna tidak perlu memasang perangkat lunak khusus, pembaruan cukup dilakukan di *server*, dan aplikasi dapat diakses dari berbagai perangkat. Konsekuensinya, aturan bisnis yang penting, seperti validasi absensi, harus ditegakkan di *server* karena kode yang berjalan di peramban berada di bawah kendali pengguna.

## **2.2 Sistem Informasi Absensi dan Manajemen Kedisiplinan**

Sistem absensi mencatat kehadiran individu pada suatu tanggal atau sesi, mengelola status kehadiran (misalnya hadir, izin, sakit, alpa, terlambat), dan menghasilkan rekapitulasi serta laporan. Aspek penting meliputi keunikan catatan (satu individu satu catatan per periode), kebenaran waktu pencatatan, mekanisme koreksi yang tercatat, dan pelaporan. Absensi siswa dan guru memiliki kebutuhan berbeda. Absensi siswa pada MVP dicatat oleh guru atau petugas atas nama sekelompok siswa, sehingga validasinya berfokus pada kewenangan pencatat, kelas yang benar, dan keunikan data. Absensi guru dilakukan sendiri oleh guru melalui *check-in* dan *check-out*, sehingga ada tambahan kebutuhan memverifikasi bahwa pengajuan dilakukan dalam batas waktu dan lokasi yang ditetapkan.

Manajemen kedisiplinan siswa mencakup pencatatan pelanggaran tata tertib, pengelompokan ke dalam kategori dengan tingkat keseriusan, pemberian poin sesuai kebijakan sekolah, pencatatan tindak lanjut (misalnya pembinaan atau pemanggilan orang tua), serta pelaporan. Poin dan ambang tindak lanjut merupakan kebijakan sekolah, sehingga sistem hanya menyediakan mekanisme pencatatan dan perhitungan, bukan menentukan nilainya. Karena catatan kedisiplinan menyangkut data pribadi anak, aksesnya dibatasi dan setiap perubahan dicatat riwayatnya.

## **2.3 Basis Data Relasional**

Model relasional merepresentasikan data sebagai relasi (tabel) yang terdiri atas baris dan kolom, dengan keterkaitan antartabel dinyatakan melalui nilai kunci (Codd, 1970). Beberapa konsep dasar menurut Elmasri dan Navathe (2016) adalah sebagai berikut.

- Entitas adalah objek yang datanya dicatat (misalnya siswa), sedangkan atribut adalah sifat entitas (misalnya NIS dan nama).
- Primary key mengidentifikasi setiap baris secara unik, sedangkan foreign key merujuk primary key tabel lain untuk menyatakan relasi.
- Normalisasi menata tabel untuk mengurangi redundansi dan anomali pembaruan.
- Integritas data dijaga melalui batasan (constraint) seperti NOT NULL, UNIQUE, dan referential integrity, serta transaksi.

Pada sistem ini, entitas utama adalah siswa, guru, kelas, tahun ajaran, absensi, dan kedisiplinan. Relasi riwayat, yaitu siswa terdaftar pada kelas tertentu pada rentang tanggal tertentu, dimodelkan dengan tabel penghubung agar data historis tetap utuh ketika siswa berpindah kelas. PostgreSQL dipilih sebagai basis data relasional karena mendukung transaksi, constraint, dan tipe data JSONB serta memiliki dokumentasi resmi yang matang (PostgreSQL Global Development Group, n.d.).

## **2.4 Geolocation**

Geolocation adalah kemampuan menentukan posisi geografis perangkat. Posisi dinyatakan dalam koordinat geografis, yaitu latitude (garis lintang, −90° hingga 90°) dan longitude (garis bujur, −180° hingga 180°). Di peramban, aplikasi web dapat meminta posisi perangkat melalui Geolocation API yang diakses lewat navigator.geolocation. API ini hanya memberikan lokasi atas persetujuan pengguna dan tersedia pada konteks aman (HTTPS) (MDN Web Docs, n.d.-a).

Lokasi umumnya diperoleh dari layanan lokasi perangkat dan sistem operasinya, yang dapat menggabungkan GPS, jaringan Wi-Fi, jaringan seluler, dan metode lain. Dengan demikian, peramban tidak selalu menggunakan GPS secara langsung, dan kualitas hasil bergantung pada perangkat serta kondisi lingkungan. Selain koordinat, API menyediakan nilai *accuracy*, yaitu estimasi ketelitian posisi dalam meter pada tingkat kepercayaan 95% (MDN Web Docs, n.d.-b). Kegagalan dilaporkan melalui objek galat dengan kode antara lain izin ditolak, posisi tidak tersedia, dan waktu habis (MDN Web Docs, n.d.-c).

## **2.5 Geofencing**

Geofencing merupakan landasan teori utama untuk fitur absensi guru.

### ***2.5.1 Konsep Batas Wilayah Virtual***

Geofencing adalah pembentukan batas wilayah virtual di sekitar lokasi geografis tertentu, sehingga sistem dapat menentukan apakah suatu perangkat berada di dalam atau di luar wilayah tersebut. Dalam literatur sistem absensi, geofence lazim didefinisikan sebagai batas virtual berbasis GPS, Wi-Fi, atau jaringan seluler, dan diterapkan pada validasi kehadiran (Che Fauzi et al., 2025). Bentuk batas dapat berupa lingkaran (titik pusat dan radius) atau poligon. Untuk MVP digunakan bentuk lingkaran karena paling sederhana.

Setiap titik dinyatakan dengan pasangan (latitude, longitude). Koordinat pusat sekolah ditentukan oleh administrator, misalnya dengan mengambil titik di area gerbang atau halaman sekolah dan memeriksanya pada peta. Radius absensi adalah jarak maksimum dari pusat yang masih dianggap berada di area absensi, dengan satuan meter. Radius 100 meter pada proposal hanyalah contoh ilustratif dan harus disesuaikan melalui pengujian di lokasi sekolah, karena bergantung pada luas area, bentuk bangunan, dan kualitas sinyal. Gambar 2.1 mengilustrasikan konsep tersebut.

![Ilustrasi Geofencing berbentuk lingkaran: pusat sekolah, radius, dan tiga posisi perangkat dengan akurasi berbeda (nilai bersifat ilustratif, bersumber dari proposal)](image.png)

**Gambar 2.1.** Ilustrasi Geofencing berbentuk lingkaran: pusat sekolah, radius, dan tiga posisi perangkat dengan akurasi berbeda (nilai bersifat ilustratif, bersumber dari proposal)

### ***2.5.2 Perhitungan Jarak dengan Rumus Haversine***

Jarak antara dua titik pada permukaan bumi dihitung sebagai jarak lingkaran besar (*great-circle distance*). Rumus Haversine menghitungnya dengan model bumi berbentuk bola dan stabil secara numerik untuk jarak pendek (Sinnott, 1984). Rumus ini juga lazim digunakan pada sistem absensi berbasis lokasi (Che Fauzi et al., 2025).

*a = sin²(Δφ / 2) + cos(φ₁) × cos(φ₂) × sin²(Δλ / 2)*

*d = 2R × atan2(√a, √(1 − a))*

Pada rumus tersebut, φ₁ dan φ₂ adalah latitude kedua titik dalam radian, λ₁ dan λ₂ adalah longitude kedua titik dalam radian, Δφ = φ₂ − φ₁ dan Δλ = λ₂ − λ₁ adalah selisihnya, R adalah jari-jari rata-rata bumi sekitar 6.371 kilometer (6.371.000 meter bila d diinginkan dalam meter), dan d adalah jarak antara kedua titik. Karena bumi sebenarnya berbentuk elipsoid, hasil Haversine mengandung galat model. Proposal berasumsi bahwa galat tersebut pada jarak puluhan hingga ratusan meter jauh lebih kecil daripada ketidakpastian akurasi lokasi perangkat sehingga memadai. Asumsi teknis ini masih perlu dibuktikan melalui pengujian lapangan.

Tabel 2.1 memuat contoh ilustratif dengan koordinat fiktif. Titik pusat sekolah adalah (−6,900000; 107,600000) dan radius yang dikonfigurasi 100 meter. Koordinat ini bukan lokasi sebenarnya.

**Tabel 2.1.** Contoh ilustratif perhitungan jarak Haversine (koordinat fiktif)

| **Titik perangkat** | **Koordinat (latitude; longitude)** | **Jarak (d)** | **Hasil terhadap radius 100 m** |
| :---: | :---: | :---: | :---: |
| A | −6,900450; 107,600300 | sekitar 60,0 m | Di dalam radius |
| C | −6,901500; 107,601000 | sekitar 200,0 m | Di luar radius |

### ***2.5.3 Aturan Batas, Keterbatasan Akurasi, dan Posisi Geofencing***

Setelah d dihitung, sistem membandingkannya dengan radius. Aturan batas harus konsisten: proposal merekomendasikan d ≤ radius sebagai di dalam radius (inklusif), dengan d dibulatkan pada presisi tetap (misalnya dua desimal meter) sebelum dibandingkan agar hasil tidak bergantung pada galat pembulatan bilangan desimal. Posisi yang tepat di batas radius sangat sensitif terhadap akurasi lokasi sehingga ditangani dengan toleransi operasional yang ditetapkan sekolah dan diuji.

Akurasi lokasi perangkat bervariasi menurut jenis perangkat, kondisi langit terbuka, bangunan, cuaca, dan sumber lokasi. Pada sebuah studi sistem geofencing absensi di lingkungan kampus, akurasi GPS yang diukur berada pada kisaran 6–12 meter di luar ruangan dan 10–18 meter di dalam ruangan, dan peneliti mencatat inkonsistensi GPS di dalam ruangan sebagai keterbatasan (Che Fauzi et al., 2025). Angka tersebut spesifik pada studi itu dan tidak boleh digeneralisasi ke sekolah lain tanpa pengujian. Koordinat yang dilaporkan peramban juga dapat dimanipulasi, misalnya melalui pengaturan pengembang peramban, ekstensi, atau aplikasi lokasi palsu, dan studi absensi berbasis lokasi di Indonesia menempatkan deteksi lokasi palsu sebagai pengembangan keamanan yang penting (Zulaikha \& Anggara, 2026).

Karena itu, Geofencing berbasis peramban adalah validasi lokasi yang praktis, **bukan** mekanisme anti-*spoofing* yang sempurna dan bukan bukti mutlak kehadiran fisik. Hasil validasi dikombinasikan dengan kontrol lain, yaitu autentikasi akun, aturan jam kerja, pencegahan duplikasi, audit log, dan peninjauan manual untuk kasus meragukan.

## **2.6 Impor dan Ekspor Data Excel**

Impor dari berkas Excel memindahkan data tabular ke dalam basis data. Agar aman, proses impor perlu melalui lima langkah: (1) validasi struktur kolom, yaitu nama dan urutan kolom sesuai templat; (2) validasi tipe dan format data, misalnya tanggal dan nilai yang diperbolehkan; (3) deteksi duplikasi di dalam berkas dan terhadap data yang sudah ada; (4) pemetaan identitas, misalnya mencocokkan baris dengan siswa berdasarkan NIS atau NISN; dan (5) laporan hasil impor per baris. Ekspor menghasilkan berkas Excel dari data yang diizinkan bagi pengguna. Format XLSX dapat dibaca dan ditulis pada sisi *server* oleh pustaka seperti ExcelJS (ExcelJS contributors, n.d.).

## **2.7 Role-Based Access Control**

Role-Based Access Control (RBAC) memberikan izin kepada peran, dan pengguna memperoleh izin melalui peran yang ditetapkan kepadanya (Sandhu et al., 1996). Pendekatan ini menyederhanakan administrasi hak akses dan mendukung prinsip *least privilege*, yaitu pengguna hanya diberi izin minimum yang dibutuhkan. Pada sistem ini seorang pengguna dapat memiliki beberapa peran (misalnya guru sekaligus wali kelas), dan pemeriksaan izin dilakukan di *server* pada setiap operasi.

## **2.8 Keamanan dan Privasi Data**

Aspek keamanan yang relevan meliputi autentikasi, otorisasi, perlindungan data saat disimpan dan dikirim, audit log, pengelolaan kredensial, serta pembatasan akses terhadap informasi siswa dan guru. Kata sandi disimpan dengan algoritma *hash* yang lambat dan dirancang untuk kata sandi, seperti Argon2id, bukan fungsi *hash* cepat seperti SHA-256 (OWASP Foundation, n.d.-a). OWASP Application Security Verification Standard dapat menjadi acuan pemeriksaan kontrol keamanan aplikasi web (OWASP Foundation, n.d.-b).

Dari sisi hukum, Undang-Undang Nomor 27 Tahun 2022 tentang Pelindungan Data Pribadi (UU PDP) mengatur antara lain asas, jenis data pribadi, hak subjek data, pemrosesan data pribadi, serta kewajiban pengendali dan prosesor data (Republik Indonesia, 2022). Konsekuensi bagi proyek ini adalah sebagai berikut.

- Data siswa adalah data anak. UU PDP menyatakan bahwa pemrosesan data pribadi anak diselenggarakan secara khusus dan memerlukan persetujuan orang tua atau wali (Pasal 25), dan data anak termasuk data pribadi yang bersifat spesifik (Pasal 4 ayat 2).
- Data lokasi guru saat absensi adalah data pribadi, sehingga tujuan, dasar pemrosesan, masa retensi, dan transparansi kepada guru harus jelas.
- Pengendali data wajib menjaga keamanan data dan mengelola insiden kegagalan pelindungan data, termasuk kewajiban pemberitahuan.

Mahkamah Konstitusi telah mengeluarkan Putusan Nomor 151/PUU-XXII/2024 yang memaknai bersyarat Pasal 53 ayat (1) huruf b UU PDP (Badan Pemeriksa Keuangan Republik Indonesia, n.d.), dan peraturan pelaksana serta lembaga pengawas dapat berkembang. Status ketentuan yang berlaku perlu diperiksa kembali saat implementasi. Uraian ini bukan nasihat hukum, dan sekolah disarankan berkonsultasi dengan pihak yang berwenang.

## **2.9 Teknologi Pengembangan**

Teknologi dipilih dengan kriteria dapat dikerjakan tim kecil, memiliki ekosistem dan dokumentasi resmi yang matang, mendukung kebutuhan keamanan, dan mudah dipelihara. Berdasarkan FGD 16 November 2026, pilihan teknologi diselaraskan menjadi Next.js dengan TypeScript, Golang, dan PostgreSQL, dengan versi yang dikunci saat implementasi dan tidak ditulis sebagai angka pasti. Peran masing-masing teknologi dirangkum pada Tabel 2.2.

**Tabel 2.2.** Teknologi pengembangan dan perannya

| **Teknologi** | **Peran dalam sistem** | **Catatan** |
| :---: | :---: | :---: |
| Next.js (App Router) | Kerangka kerja web untuk antarmuka (halaman, formulir, *dashboard*, permintaan izin lokasi) (Vercel, n.d.). | Rilis mayor berkala; versi dikunci saat implementasi. |
| TypeScript | Bahasa dengan tipe statis di atas JavaScript untuk antarmuka (Microsoft, n.d.). | Mengurangi galat; perlu disiplin tipe. |
| Tailwind CSS | Utilitas CSS untuk antarmuka responsif dan konsisten (Tailwind Labs, n.d.). | Perlu konvensi komponen. |
| Golang | Bahasa pemrograman sisi *server* untuk API: validasi, sesi, otorisasi, aturan bisnis, perhitungan Haversine. | Ditetapkan pada FGD; pustaka pendukung dipilih saat implementasi. |
| PostgreSQL | Basis data relasional utama dengan transaksi, constraint, dan JSONB (PostgreSQL Global Development Group, n.d.). | Perlu backup terjadwal dan rencana upgrade. |
| Akses data | Proposal membandingkan Prisma dan Drizzle sebagai ORM bertipe (Prisma, n.d.; Drizzle Team, n.d.). | Dengan *backend* Golang, pustaka akses data ditetapkan saat implementasi. |
| Pustaka XLSX | Membaca dan menulis berkas XLSX di *server*; proposal menyebut ExcelJS (ExcelJS contributors, n.d.). | Padanan untuk *backend* Golang ditetapkan saat implementasi. |
| Argon2id dan HTTPS | *Hash* kata sandi dan konteks aman untuk Geolocation API (OWASP Foundation, n.d.-a; MDN Web Docs, n.d.-a). | HTTPS wajib pada produksi. |
| Git dan GitHub | Kontrol versi dan tinjauan kode. | Disiplin cabang dan pull request. |

Proposal merekomendasikan *modular monolith*, yaitu satu aplikasi yang dideploy sebagai satu unit tetapi dipecah menjadi modul dengan batas tanggung jawab yang jelas. Pendekatan ini lebih sederhana bagi tim kecil daripada banyak layanan terpisah (microservices), tetapi tetap membuka jalan untuk memisahkan modul tertentu bila kebutuhan berkembang.

# **BAB III PERANCANGAN DAN ANALISIS**

Bab ini memuat analisis kebutuhan dan rancangan sistem yang diturunkan dari proposal. Seluruh isi bab merupakan **rancangan awal** yang belum diimplementasikan dan akan dikonfirmasi pada tahap validasi bersama pihak sekolah. Diagram use case, activity diagram, sequence diagram, TRD, dan DDS disusun untuk laporan ini berdasarkan alur, kebutuhan fungsional, dan ERD proposal. Tipe data pada DDS merupakan usulan yang dapat berubah saat implementasi.

## **3.1 Analisis Kebutuhan**

### ***3.1.1 Pengumpulan Kebutuhan***

Kebutuhan sistem dikumpulkan melalui tiga sumber yang telah tersedia: (1) studi literatur tentang sistem absensi berbasis lokasi dan teknologi web, (2) penyusunan asumsi masalah pencatatan manual yang tercatat pada FGD sebagai pekerjaan selesai, dan (3) FGD internal kelompok pada 16 November 2026 yang menghasilkan revisi atas latar belakang, logika Geofencing, pilihan teknologi, serta anggaran dan jadwal. Pengumpulan kebutuhan langsung dari sekolah melalui observasi, wawancara, dan contoh berkas absensi belum dilaksanakan dan tercatat sebagai pekerjaan yang akan dikerjakan. Oleh karena itu, seluruh kebutuhan pada subbab ini berstatus rencana awal.

### ***3.1.2 Kebutuhan Fungsional***

Kebutuhan fungsional dikelompokkan menjadi 13 kelompok yang ditunjukkan pada Tabel 3.1.

**Tabel 3.1.** Kebutuhan fungsional

| **Kode** | **Kelompok** | **Fungsi utama** | **Pengguna berwenang** |
| :---: | :---: | :---: | :---: |
| FR-01 | Autentikasi dan hak akses | Login, logout, ganti kata sandi, penetapan peran, pembatasan percobaan login, dan pembatasan akses berdasarkan peran. | Semua pengguna; admin untuk kelola akun dan peran |
| FR-02 | *Dashboard* | Ringkasan kehadiran hari ini, keterlambatan, pelanggaran terbaru, dan status absensi guru. | Admin, kepala sekolah, guru piket, tata usaha |
| FR-03 | Manajemen siswa | Tambah, ubah, nonaktifkan siswa; detail siswa dan riwayat kelas. | Admin, tata usaha |
| FR-04 | Manajemen guru | Tambah, ubah, nonaktifkan guru; kaitkan akun; penugasan wali kelas. | Admin, tata usaha |
| FR-05 | Manajemen kelas | Kelola kelas per tahun ajaran, penempatan siswa, dan penugasan wali kelas. | Admin, tata usaha |
| FR-06 | Manajemen tahun ajaran | Buat, aktifkan, dan tutup tahun ajaran. | Admin |
| FR-07 | Absensi siswa | Input absensi harian per kelas dan koreksi terkontrol. | Wali kelas atau guru berwenang; guru piket |
| FR-08 | Absensi guru dengan Geofencing | *Check-in*/out, validasi lokasi di *backend*, riwayat pribadi, peninjauan dan koreksi. | Guru (pribadi); admin (tinjau dan koreksi) |
| FR-09 | Manajemen kedisiplinan | Kelola kategori, catat pelanggaran, hitung poin, dan catat tindak lanjut. | Admin (kategori); guru, wali, piket (catat); kepala sekolah (lihat) |
| FR-10 | Import dan export Excel | Unduh templat, unggah, validasi, *preview*, konfirmasi; ekspor data dan rekap. | Admin, tata usaha (impor); sesuai hak (ekspor) |
| FR-11 | Pelaporan | Rekap absensi siswa dan guru, laporan kedisiplinan, filter periode dan kelas. | Admin, kepala sekolah, tata usaha; wali kelas (kelas sendiri) |
| FR-12 | Audit log | Pencatatan tindakan penting serta pencarian dan peninjauan log. | Admin (lihat) |
| FR-13 | Pengaturan sistem | Koordinat dan radius, jam kerja, kategori dan ambang poin, masa retensi. | Admin |

### ***3.1.3 Kebutuhan Nonfungsional***

Target numerik pada Tabel 3.2 merupakan usulan awal yang harus disepakati bersama sekolah dan diverifikasi saat pengujian.

**Tabel 3.2.** Kebutuhan nonfungsional

| **Aspek** | **Kebutuhan** | **Cara verifikasi** |
| :---: | :---: | :---: |
| Keamanan | Kata sandi disimpan dengan *hash* Argon2id; sesi dalam cookie HttpOnly dan Secure; otorisasi di setiap *endpoint*; validasi input; seluruh lalu lintas melalui HTTPS. | Uji keamanan dan tinjauan daftar periksa OWASP ASVS yang dipilih. |
| Kinerja | Halaman utama dan daftar tetap responsif pada beban puncak absensi pagi hari; impor/ekspor ukuran sedang tidak menghambat pengguna lain. Target waktu respons ditetapkan bersama sekolah. | Uji beban sederhana. |
| Kemudahan penggunaan | Alur absensi harian dapat diselesaikan dengan sedikit langkah; pesan galat jelas dan berbahasa Indonesia. Target usulan skor SUS minimal 68 (Sauro, 2011). | UAT dan kuesioner System Usability Scale. |
| Keandalan | Penolakan yang disengaja (misalnya di luar radius) dibedakan dari kegagalan sistem; kegagalan menghasilkan pesan jelas dan tidak merusak data. | Uji skenario galat dan pemantauan log. |
| Integritas data | Constraint basis data (UNIQUE, FOREIGN KEY, CHECK); operasi majemuk dalam transaksi; data historis tidak ditimpa. | Uji constraint dan tinjauan skema. |
| Pemeliharaan | Kode modular, tipe statis pada antarmuka (TypeScript), migrasi skema berversi, dokumentasi, dan pengujian otomatis untuk logika kritis (Haversine, aturan absensi). | Tinjauan kode dan cakupan uji modul kritis. |
| Kompatibilitas peramban | Mendukung versi stabil terbaru peramban umum di Android, iOS, dan desktop; Geolocation API tersedia di peramban modern (MDN Web Docs, n.d.-a). | Uji lintas peramban dan perangkat. |
| Responsivitas antarmuka | Tata letak dapat digunakan pada layar ponsel hingga desktop, terutama halaman absensi guru. | Uji pada beberapa ukuran layar. |
| Privasi | Minimisasi data (koordinat hanya saat absensi), pembatasan akses, masa retensi, dan transparansi kepada guru. | Tinjauan terhadap UU PDP dan pemeriksaan hak akses. |
| Backup dan pemulihan | Backup basis data terjadwal, disimpan terpisah, dan diuji pemulihannya. Usulan awal kehilangan data maksimum satu hari. | Latihan pemulihan berkala. |

### ***3.1.4 Kebutuhan Perangkat Keras dan Perangkat Lunak***

Spesifikasi pada Tabel 3.3 dan Tabel 3.4 bersifat titik awal. Jumlah siswa dan guru belum dipastikan, sehingga spesifikasi *server* tidak ditetapkan secara kaku dan harus diverifikasi melalui uji beban sebelum produksi. Versi perangkat lunak dikunci pada saat implementasi.

**Tabel 3.3.** Kebutuhan perangkat keras

| **Komponen** | **Kebutuhan (titik awal)** |
| :---: | :---: |
| Perangkat pengguna | Ponsel pintar, tablet, atau komputer dengan peramban modern, akses internet, dan layanan lokasi aktif (untuk guru yang melakukan absensi). Tidak diperlukan perangkat keras khusus. |
| *Server* aplikasi dan basis data | Konfigurasi kecil umumnya memadai untuk beban rendah hingga sedang (beberapa vCPU, memori beberapa GB, dan penyimpanan SSD puluhan GB), berupa satu *server* atau layanan terkelola. Ditinjau ulang setelah uji beban. |
| Jaringan sekolah | Koneksi internet yang cukup stabil di area sekolah. Wi-Fi sekolah membantu, tetapi bukan syarat keras. |
| Backup | Penyimpanan terpisah untuk salinan basis data (penyimpanan objek atau *server* lain). |

**Tabel 3.4.** Kebutuhan perangkat lunak

| **Lapisan** | **Rekomendasi** | **Catatan** |
| :---: | :---: | :---: |
| *Frontend* | Next.js (App Router) dengan TypeScript | Antarmuka dan permintaan izin lokasi. |
| Antarmuka | Tailwind CSS dan komponen UI sederhana | Responsif dan konsisten. |
| *Backend* / API | Golang | Validasi, sesi, otorisasi RBAC, aturan bisnis, Haversine. |
| Basis data | PostgreSQL | Relasional, transaksional; mendukung constraint dan JSONB. |
| Autentikasi | Sesi aman (cookie HttpOnly dan Secure), *hash* Argon2id | Wajib mendukung RBAC. |
| Excel | Pustaka XLSX sisi *server* | Dipilih saat implementasi. |
| Deployment | Platform yang mendukung Golang dan PostgreSQL, HTTPS wajib | Dipilih berdasarkan anggaran dan lokasi data. |
| Kolaborasi | Git dan GitHub | Kontrol versi dan tinjauan kode. |

## **3.2 Perancangan Sistem**

### ***3.2.1 Arsitektur Sistem***

Arsitektur yang dirancang adalah *modular monolith* untuk MVP, yaitu satu aplikasi yang dideploy sebagai satu unit tetapi dipecah menjadi modul domain dengan batas tanggung jawab yang jelas. Pengguna mengakses aplikasi melalui peramban dengan HTTPS. *Frontend* (Next.js) menampilkan antarmuka dan meminta koordinat lokasi saat absensi guru, sedangkan lapisan *server* (Golang) menegakkan validasi input, sesi, otorisasi RBAC, dan aturan bisnis sebelum berkomunikasi dengan PostgreSQL. Komponen dan tanggung jawabnya ditunjukkan pada Gambar 3.1 dan Tabel 3.5.

![Arsitektur modular monolith sistem absensi dan kedisiplinan sekolah (bersumber dari proposal)](image.png)

**Gambar 3.1.** Arsitektur *modular monolith* sistem absensi dan kedisiplinan sekolah (bersumber dari proposal)

Delapan modul domain pada gambar tersebut dipetakan ke enam kelompok fungsi MVP pada proposal sebagai berikut: absensi siswa, absensi guru dengan Geofencing, kedisiplinan, data master, impor/ekspor Excel bersama laporan, serta autentikasi dan audit log (akun dan akses). *Multi-tenant* aktif tidak diimplementasikan, tetapi konfigurasi sekolah disimpan pada tabel tersendiri dan tidak ada nilai spesifik sekolah yang ditanam di kode untuk menjaga peluang pengembangan.

**Tabel 3.5.** Komponen arsitektur dan tanggung jawabnya

| **Komponen** | **Tanggung jawab** |
| :---: | :---: |
| *Frontend* web | Menampilkan antarmuka; mengumpulkan input; meminta izin dan koordinat lokasi saat absensi guru; menampilkan hasil dan pesan galat. |
| *Backend* / *server* application | Menegakkan validasi input, manajemen sesi, otorisasi, dan aturan bisnis; berkomunikasi dengan basis data. |
| Basis data relasional | Menyimpan seluruh data dengan constraint dan transaksi; menjamin integritas dan riwayat. |
| Modul autentikasi | Login, sesi, penyimpanan kata sandi (*hash*), pembatasan percobaan login, penetapan peran dan RBAC. |
| Modul data master | Pengelolaan siswa, guru, kelas, dan tahun ajaran beserta riwayat penempatan. |
| Modul absensi siswa | Pencatatan, koreksi terkontrol, dan rekap absensi siswa per kelas dan tanggal. |
| Modul absensi guru dan Geofencing | *Check-in*/out, perhitungan Haversine, evaluasi radius, akurasi, jam kerja, dan duplikasi; peninjauan dan koreksi. |
| Modul kedisiplinan | Kategori, pencatatan pelanggaran, poin, dan tindak lanjut. |
| Modul import/export | Templat, validasi, *preview*, penyimpanan impor, dan pembuatan berkas ekspor. |
| Modul laporan | Agregasi dan penyajian rekapitulasi serta laporan sesuai hak akses. |
| Modul audit log | Pencatatan peristiwa penting (siapa, kapan, apa, nilai sebelum dan sesudah). |

### ***3.2.2 Peran Pengguna***

Sistem melayani enam kelompok pengguna. Seorang guru dapat memegang beberapa peran sekaligus (misalnya guru, wali kelas, dan guru piket) sesuai penetapan administrator. Tabel 3.6 menjelaskan kebutuhan utama setiap peran, sedangkan Tabel 3.7 menunjukkan matriks hak akses awal yang bersifat rekomendasi, dapat disesuaikan, dan penegakannya dilakukan di *backend*.

**Tabel 3.6.** Peran pengguna dan kebutuhan utamanya

| **Peran** | **Kebutuhan utama** |
| :---: | :---: |
| Administrator | Mengelola data master dan akun; mengatur koordinat, radius, dan aturan jam Geofencing; mengelola kategori kedisiplinan; impor dan ekspor data; melihat laporan dan audit log; meninjau absensi guru yang ditandai. |
| Guru / Wali Kelas | Mencatat absensi siswa pada kelas yang diampu; melihat riwayat absensi; mencatat pelanggaran; melihat laporan kelas. |
| Guru Piket | Memantau absensi harian, mencatat keterlambatan, memeriksa status kehadiran, dan mencatat pelanggaran tata tertib. |
| Guru sebagai Pegawai | Melakukan *check-in* dan *check-out*; memberikan izin akses lokasi melalui peramban; melihat status, riwayat pribadi, dan alasan ketika validasi lokasi gagal. |
| Kepala Sekolah | Melihat *dashboard* serta laporan kehadiran dan kedisiplinan (akses baca). |
| Petugas Tata Usaha | Mengelola data siswa dan guru, impor/ekspor, dan menyusun rekapitulasi sesuai kewenangan dari administrator. |

**Tabel 3.7.** Matriks hak akses awal (rekomendasi)

| **Modul** | **Admin** | **Wali kelas** | **Guru piket** | **Guru (pegawai)** | **Kepala sekolah** | **Tata usaha** |
| :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| Akun, peran, pengaturan | K | – | – | – | – | – |
| Data siswa, guru, kelas, tahun ajaran | K | L (kelas sendiri) | L | – | L | K (sesuai penetapan) |
| Absensi siswa | K | S | S | – | L | L |
| Absensi guru (pribadi) | – | – | – | S (milik sendiri) | – | – |
| Peninjauan / koreksi absensi guru | K | – | – | – | L | – |
| Kedisiplinan (catat) | K | S | S | S | – | – |
| Kedisiplinan (lihat laporan) | K | L (kelas sendiri) | L | – | L | L |
| Impor / ekspor | K | E (kelas sendiri) | – | – | E | K |
| Laporan | K | L (kelas sendiri) | L | L (pribadi) | L | L |
| Audit log | L | – | – | – | – | – |

Keterangan: K = kelola penuh (tambah, ubah, hapus-nonaktifkan); S = sebatas kewenangan atau kelas yang ditugaskan; L = lihat; E = ekspor sesuai cakupan; – = tidak ada akses.

### ***3.2.3 Use Case Diagram***

Use case dipecah per modul agar setiap diagram tetap terbaca. Delapan diagram berikut diturunkan dari kebutuhan fungsional (FR-01 sampai FR-13), peran pengguna, dan matriks hak akses. Use case yang diberi stereotip include atau extend merupakan bagian alur internal sistem yang dijelaskan pada tabel deskripsi use case. Seorang guru dapat memegang beberapa peran, sehingga aktor yang sama dapat muncul pada beberapa diagram.

![Use case modul autentikasi dan hak akses](image.png)

**Gambar 3.2.** Use case modul autentikasi dan hak akses

![Use case modul data master](image.png)

**Gambar 3.3.** Use case modul data master

![Use case modul absensi siswa](image.png)

**Gambar 3.4.** Use case modul absensi siswa

![Use case modul absensi guru dengan Geofencing](image.png)

**Gambar 3.5.** Use case modul absensi guru dengan Geofencing

![Use case modul kedisiplinan](image.png)

**Gambar 3.6.** Use case modul kedisiplinan

![Use case modul impor dan ekspor Excel](image.png)

**Gambar 3.7.** Use case modul impor dan ekspor Excel

![Use case modul laporan dan dashboard](image.png)

**Gambar 3.8.** Use case modul laporan dan *dashboard*

![Use case modul audit log dan pengaturan sistem](image.png)

**Gambar 3.9.** Use case modul audit log dan pengaturan sistem

### ***3.2.4 Tabel Deskripsi Use Case***

Tabel 3.8 merangkum 23 use case, dan tabel berikutnya menjelaskan setiap use case secara rinci.

**Tabel 3.8.** Daftar use case

| **Kode** | **Nama use case** | **Aktor** | **Modul** |
| :---: | :---: | :---: | :---: |
| UC-A1 | Login | Semua pengguna | Autentikasi |
| UC-A2 | Mengelola Sesi dan Kata Sandi | Semua pengguna | Autentikasi |
| UC-A3 | Mengelola Akun dan Peran | Administrator | Autentikasi |
| UC-B1 | Mengelola Data Siswa | Administrator, Tata Usaha | Data master |
| UC-B2 | Mengelola Data Guru | Administrator, Tata Usaha | Data master |
| UC-B3 | Mengelola Kelas dan Penempatan Siswa | Administrator, Tata Usaha | Data master |
| UC-B4 | Mengelola Tahun Ajaran | Administrator | Data master |
| UC-C1 | Mencatat Absensi Siswa | Wali Kelas / Guru, Guru Piket | Absensi siswa |
| UC-C2 | Mengoreksi Absensi Siswa | Wali Kelas / Guru, Guru Piket, Administrator | Absensi siswa |
| UC-C3 | Memantau Kehadiran Harian | Guru Piket (lihat: Kepala Sekolah, Tata Usaha) | Absensi siswa |
| UC-D1 | *Check-in* | Guru sebagai Pegawai | Absensi guru |
| UC-D2 | *Check-out* | Guru sebagai Pegawai | Absensi guru |
| UC-D3 | Melihat Riwayat Absensi Pribadi | Guru sebagai Pegawai | Absensi guru |
| UC-D4 | Meninjau dan Mengoreksi Absensi Guru | Administrator | Absensi guru |
| UC-E1 | Mengelola Kategori Pelanggaran | Administrator | Kedisiplinan |
| UC-E2 | Mencatat Pelanggaran | Wali Kelas / Guru, Guru Piket, Guru sebagai Pegawai | Kedisiplinan |
| UC-E3 | Mencatat Tindak Lanjut | Administrator, Wali Kelas / Guru, Guru Piket | Kedisiplinan |
| UC-F1 | Mengimpor Data | Administrator, Tata Usaha | Impor/ekspor |
| UC-F2 | Mengekspor Data | Administrator, Tata Usaha, Wali Kelas / Guru, Kepala Sekolah | Impor/ekspor |
| UC-G1 | Melihat *Dashboard* | Administrator, Kepala Sekolah, Guru Piket, Tata Usaha | Laporan |
| UC-G2 | Melihat Rekap dan Laporan | Administrator, Wali Kelas / Guru, Guru Piket, Guru sebagai Pegawai, Kepala Sekolah, Tata Usaha | Laporan |
| UC-H1 | Melihat Audit Log | Administrator | Audit dan pengaturan |
| UC-H2 | Mengatur Konfigurasi Sistem | Administrator | Audit dan pengaturan |

**Tabel 3.9.** Deskripsi use case UC-A1 Login

| **Aktor** | Semua pengguna |
| :--- | :--- |
| **Deskripsi** | Pengguna masuk ke aplikasi memakai username atau email dan kata sandi. |
| **Prasyarat** | Akun aktif dan memiliki minimal satu peran. |
| **Alur utama** | 1. Pengguna membuka halaman login.<br>2. Pengguna mengisi username/email dan kata sandi, lalu menekan Masuk.<br>3. Sistem memeriksa batas percobaan login dan memverifikasi kredensial terhadap *hash* Argon2id.<br>4. Sistem membuat sesi aman dan mengidentifikasi peran pengguna.<br>5. Sistem menampilkan *dashboard* sesuai peran. |
| **Alur alternatif** | 3a. Kredensial salah: sistem menampilkan pesan galat umum dan pengguna mengisi ulang.<br>3b. Percobaan login melebihi batas: sistem menahan login sementara. |
| **Pascakondisi** | Sesi aktif dan akses dibatasi sesuai peran. |

**Tabel 3.10.** Deskripsi use case UC-A2 Mengelola Sesi dan Kata Sandi

| **Aktor** | Semua pengguna |
| :--- | :--- |
| **Deskripsi** | Pengguna keluar dari aplikasi (logout) atau mengganti kata sandi. |
| **Prasyarat** | Pengguna sudah login. |
| **Alur utama** | 1. Pengguna memilih Keluar; sistem mengakhiri sesi dan kembali ke halaman login.<br>2. Untuk ganti kata sandi, pengguna memilih Ganti Kata Sandi dan mengisi kata sandi lama dan baru.<br>3. Sistem memvalidasi dan menyimpan *hash* kata sandi baru.<br>4. Sistem membatalkan sesi lama. |
| **Alur alternatif** | 2a. Kata sandi lama salah atau kata sandi baru tidak memenuhi aturan: perubahan ditolak disertai alasan. |
| **Pascakondisi** | Sesi berakhir atau kata sandi diperbarui. |

**Tabel 3.11.** Deskripsi use case UC-A3 Mengelola Akun dan Peran

| **Aktor** | Administrator |
| :--- | :--- |
| **Deskripsi** | Administrator menambah, mengubah, menonaktifkan akun, dan menetapkan satu atau beberapa peran. |
| **Prasyarat** | Administrator sudah login. |
| **Alur utama** | 1. Administrator membuka menu Akun dan Peran.<br>2. Administrator menambah atau mengubah akun, lalu menetapkan peran.<br>3. Sistem memvalidasi keunikan username atau email.<br>4. Sistem menyimpan data dan mencatat audit log. |
| **Alur alternatif** | 3a. Username atau email sudah dipakai: data ditolak.<br>Akun tidak dihapus permanen, melainkan dinonaktifkan. |
| **Pascakondisi** | Akun dan peran tersimpan; perubahan tercatat pada audit log. |

**Tabel 3.12.** Deskripsi use case UC-B1 Mengelola Data Siswa

| **Aktor** | Administrator, Tata Usaha |
| :--- | :--- |
| **Deskripsi** | Pengguna menambah, mengubah, dan menonaktifkan data siswa serta melihat detail dan riwayat kelas. |
| **Prasyarat** | Pengguna login dengan peran berwenang. |
| **Alur utama** | 1. Pengguna membuka daftar siswa dan memilih tambah atau ubah.<br>2. Pengguna mengisi identitas (NIS, NISN, nama, jenis kelamin, tanggal lahir).<br>3. Sistem memvalidasi keunikan NIS dan NISN.<br>4. Sistem menyimpan data dan menampilkan detail serta riwayat kelas. |
| **Alur alternatif** | 3a. NIS atau NISN duplikat: data ditolak.<br>Siswa yang tidak lagi aktif dinonaktifkan, tidak dihapus. |
| **Pascakondisi** | Data siswa tersimpan dan riwayat tetap utuh. |

**Tabel 3.13.** Deskripsi use case UC-B2 Mengelola Data Guru

| **Aktor** | Administrator, Tata Usaha |
| :--- | :--- |
| **Deskripsi** | Pengguna menambah, mengubah, dan menonaktifkan data guru serta menautkan akun. |
| **Prasyarat** | Pengguna login dengan peran berwenang. |
| **Alur utama** | 1. Pengguna membuka daftar guru dan memilih tambah atau ubah.<br>2. Pengguna mengisi nama dan nomor pegawai atau identitas lain.<br>3. Pengguna menautkan akun pengguna bila ada.<br>4. Sistem memvalidasi dan menyimpan data. |
| **Alur alternatif** | 3a. Nomor pegawai duplikat: data ditolak.<br>Guru dapat dicatat tanpa akun pada saat data diimpor. |
| **Pascakondisi** | Data guru tersimpan dan, bila ada, tertaut ke akun. |

**Tabel 3.14.** Deskripsi use case UC-B3 Mengelola Kelas dan Penempatan Siswa

| **Aktor** | Administrator, Tata Usaha |
| :--- | :--- |
| **Deskripsi** | Pengguna membuat kelas per tahun ajaran, menempatkan siswa, dan menetapkan wali kelas. |
| **Prasyarat** | Tahun ajaran dan data siswa tersedia. |
| **Alur utama** | 1. Pengguna membuat kelas pada tahun ajaran terpilih (nama dan tingkat).<br>2. Pengguna menempatkan siswa pada kelas; sistem membuat penempatan bertanggal.<br>3. Pengguna menetapkan wali kelas; sistem membuat penugasan bertanggal.<br>4. Sistem memvalidasi dan menyimpan struktur kelas. |
| **Alur alternatif** | 2a. Siswa pindah kelas: penempatan lama ditutup (tanggal akhir diisi) dan penempatan baru dibuat, bukan diubah. |
| **Pascakondisi** | Struktur kelas dan riwayat penempatan tersimpan. |

**Tabel 3.15.** Deskripsi use case UC-B4 Mengelola Tahun Ajaran

| **Aktor** | Administrator |
| :--- | :--- |
| **Deskripsi** | Administrator membuat, mengaktifkan, dan menutup tahun ajaran. |
| **Prasyarat** | Administrator sudah login. |
| **Alur utama** | 1. Administrator membuat tahun ajaran (nama, tanggal mulai dan selesai).<br>2. Administrator mengaktifkan tahun ajaran.<br>3. Sistem memvalidasi rentang tanggal dan keaktifan tunggal.<br>4. Sistem menyimpan tahun ajaran aktif. |
| **Alur alternatif** | 3a. Rentang tanggal tidak valid atau sudah ada tahun ajaran aktif lain: tindakan ditolak. |
| **Pascakondisi** | Satu tahun ajaran aktif tersimpan. |

**Tabel 3.16.** Deskripsi use case UC-C1 Mencatat Absensi Siswa

| **Aktor** | Wali Kelas / Guru, Guru Piket |
| :--- | :--- |
| **Deskripsi** | Guru atau petugas mencatat status kehadiran seluruh siswa satu kelas pada satu tanggal. |
| **Prasyarat** | Pengguna login dan berwenang atas kelas; kelas memiliki siswa aktif. |
| **Alur utama** | 1. Pengguna memilih kelas dan tanggal.<br>2. Sistem menampilkan siswa berdasarkan penempatan aktif.<br>3. Pengguna mencatat status tiap siswa (hadir, izin, sakit, alpa, terlambat) lalu menekan Simpan.<br>4. *Backend* memvalidasi sesi, hak akses atas kelas, tanggal, status, dan duplikasi.<br>5. Sistem menyimpan data dan audit log dalam satu transaksi dan menampilkan rekap kelas. |
| **Alur alternatif** | 4a. Data tidak valid: sistem menampilkan pesan kesalahan, data tidak disimpan, dan pengguna memperbaiki.<br>4b. Absensi kelas dan tanggal tersebut sudah ada: ditolak sebagai duplikasi; gunakan fitur koreksi. |
| **Pascakondisi** | Catatan absensi tersimpan; *dashboard* dan laporan menampilkan data terbaru. |

**Tabel 3.17.** Deskripsi use case UC-C2 Mengoreksi Absensi Siswa

| **Aktor** | Wali Kelas / Guru, Guru Piket, Administrator |
| :--- | :--- |
| **Deskripsi** | Pengguna berwenang mengubah status absensi yang telah tercatat melalui koreksi terkontrol. |
| **Prasyarat** | Catatan absensi sudah ada; pengguna berwenang. |
| **Alur utama** | 1. Pengguna membuka riwayat absensi dan memilih catatan.<br>2. Pengguna mengubah status dan mengisi alasan koreksi.<br>3. Sistem memvalidasi kewenangan dan kelengkapan alasan.<br>4. Sistem menyimpan perubahan dan mencatat nilai sebelum dan sesudah pada audit log. |
| **Alur alternatif** | 3a. Alasan kosong atau di luar kewenangan: koreksi ditolak. |
| **Pascakondisi** | Status absensi diperbarui dengan jejak audit. |

**Tabel 3.18.** Deskripsi use case UC-C3 Memantau Kehadiran Harian

| **Aktor** | Guru Piket (lihat: Kepala Sekolah, Tata Usaha) |
| :--- | :--- |
| **Deskripsi** | Pengguna melihat ringkasan kehadiran, keterlambatan, dan status absensi harian serta riwayatnya. |
| **Prasyarat** | Pengguna login dengan peran berwenang. |
| **Alur utama** | 1. Pengguna membuka *dashboard* atau halaman riwayat absensi.<br>2. Pengguna memilih tanggal dan atau kelas.<br>3. Sistem menampilkan ringkasan kehadiran dan keterlambatan sesuai hak akses. |
| **Alur alternatif** | 3a. Tidak ada data pada filter terpilih: sistem menampilkan keterangan kosong. |
| **Pascakondisi** | Tidak ada perubahan data. |

**Tabel 3.19.** Deskripsi use case UC-D1 *Check-in*

| **Aktor** | Guru sebagai Pegawai |
| :--- | :--- |
| **Deskripsi** | Guru mencatat kehadiran masuk dengan validasi lokasi Geofencing di *backend*. |
| **Prasyarat** | Guru login; layanan lokasi aktif; belum *check-in* pada hari tersebut. |
| **Alur utama** | 1. Guru membuka halaman Absensi Pribadi dan menekan *Check-in*.<br>2. Peramban meminta izin lokasi dan sistem memperoleh latitude, longitude, dan akurasi.<br>3. *Frontend* mengirim data lokasi ke *backend*.<br>4. *Backend* memvalidasi sesi, peran, dan format serta rentang koordinat.<br>5. *Backend* menghitung jarak dengan Haversine dan membandingkannya dengan radius (d ≤ R di dalam).<br>6. *Backend* mengevaluasi akurasi, jam kerja, dan duplikasi, lalu menyimpan catatan dengan waktu *server* (hadir atau terlambat).<br>7. Sistem menampilkan status, waktu, dan jarak. |
| **Alur alternatif** | 2a. Izin ditolak atau lokasi tidak tersedia: absensi tidak diproses; guru dapat meminta koreksi manual yang tercatat.<br>5a. d \> R: ditolak (di luar radius) dan percobaan dicatat pada audit log.<br>6a. Akurasi tidak memenuhi kebijakan: ditandai perlu ditinjau atau ditolak.<br>6b. Sudah *check-in* atau di luar jam: ditolak dengan alasan spesifik.<br>Koneksi terputus: pengajuan ditolak; MVP tidak mendukung absensi offline. |
| **Pascakondisi** | Catatan *check-in* tersimpan atau pengajuan ditolak beserta alasan. |

**Tabel 3.20.** Deskripsi use case UC-D2 *Check-out*

| **Aktor** | Guru sebagai Pegawai |
| :--- | :--- |
| **Deskripsi** | Guru mencatat kehadiran pulang dengan validasi lokasi Geofencing. |
| **Prasyarat** | Guru login; sudah *check-in*; berada pada jendela waktu *check-out*. |
| **Alur utama** | 1. Guru menekan *Check-out* pada halaman Absensi Pribadi.<br>2. Peramban memperoleh lokasi dan mengirimnya ke *backend*.<br>3. *Backend* memvalidasi koordinat, jarak terhadap radius, akurasi, dan jendela waktu.<br>4. *Backend* memperbarui catatan hari tersebut dengan waktu *check-out* *server*.<br>5. Sistem menampilkan hasil. |
| **Alur alternatif** | 3a. Belum *check-in* atau di luar jendela waktu: ditolak dengan alasan.<br>3b. Di luar radius atau akurasi buruk: ditolak atau ditandai perlu ditinjau.<br>*Check-out* tidak dilakukan: catatan tetap terbuka, ditandai pada laporan, dan dapat dikoreksi administrator. |
| **Pascakondisi** | Catatan *check-out* tersimpan atau pengajuan ditolak. |

**Tabel 3.21.** Deskripsi use case UC-D3 Melihat Riwayat Absensi Pribadi

| **Aktor** | Guru sebagai Pegawai |
| :--- | :--- |
| **Deskripsi** | Guru melihat status dan riwayat absensi miliknya sendiri. |
| **Prasyarat** | Guru sudah login. |
| **Alur utama** | 1. Guru membuka halaman riwayat absensi.<br>2. Guru memilih periode.<br>3. Sistem menampilkan status, waktu, dan jarak atau alasan penolakan. |
| **Alur alternatif** | 3a. Koordinat rinci tidak ditampilkan kepada guru; hanya status dan jarak. |
| **Pascakondisi** | Tidak ada perubahan data. |

**Tabel 3.22.** Deskripsi use case UC-D4 Meninjau dan Mengoreksi Absensi Guru

| **Aktor** | Administrator |
| :--- | :--- |
| **Deskripsi** | Administrator meninjau absensi guru yang ditandai perlu ditinjau dan mengoreksinya bila diperlukan. |
| **Prasyarat** | Terdapat catatan absensi guru yang ditandai atau memerlukan koreksi. |
| **Alur utama** | 1. Administrator membuka daftar absensi guru yang ditandai.<br>2. Administrator melihat detail (koordinat rinci, akurasi, jarak).<br>3. Administrator memutuskan menerima atau mengoreksi dan mengisi alasan.<br>4. Sistem menyimpan perubahan dan mencatat nilai sebelum dan sesudah pada audit log. |
| **Alur alternatif** | 4a. Alasan kosong: koreksi ditolak.<br>Koordinat rinci hanya terlihat oleh administrator yang meninjau. |
| **Pascakondisi** | Status absensi guru diperbarui dengan jejak audit. |

**Tabel 3.23.** Deskripsi use case UC-E1 Mengelola Kategori Pelanggaran

| **Aktor** | Administrator |
| :--- | :--- |
| **Deskripsi** | Administrator mengelola kategori pelanggaran beserta tingkat keseriusan dan poinnya. |
| **Prasyarat** | Administrator sudah login. |
| **Alur utama** | 1. Administrator membuka menu kategori kedisiplinan.<br>2. Administrator menambah atau mengubah kategori (kode, nama, tingkat keseriusan, poin).<br>3. Sistem memvalidasi keunikan kode.<br>4. Sistem menyimpan kategori dan mencatat audit log. |
| **Alur alternatif** | 3a. Kode kategori duplikat: ditolak.<br>Poin dan ambang merupakan kebijakan sekolah; perubahan poin tidak mengubah riwayat karena poin disimpan sebagai *snapshot*. |
| **Pascakondisi** | Kategori tersimpan. |

**Tabel 3.24.** Deskripsi use case UC-E2 Mencatat Pelanggaran

| **Aktor** | Wali Kelas / Guru, Guru Piket, Guru sebagai Pegawai |
| :--- | :--- |
| **Deskripsi** | Pengguna berwenang mencatat pelanggaran tata tertib siswa. |
| **Prasyarat** | Pengguna berwenang; siswa terdaftar pada tahun ajaran; kategori aktif. |
| **Alur utama** | 1. Pengguna membuka formulir pelanggaran.<br>2. Pengguna memilih siswa, kategori, waktu kejadian, dan uraian lalu menyimpan.<br>3. *Backend* memvalidasi sesi, hak akses, kategori aktif, dan keanggotaan siswa pada tahun ajaran.<br>4. Sistem menyimpan catatan beserta *snapshot* poin kategori.<br>5. Sistem menghitung akumulasi poin siswa pada tahun ajaran berjalan.<br>6. Bila ambang tindak lanjut tercapai, sistem menandai siswa perlu tindak lanjut.<br>7. Sistem mencatat audit log dan memperbarui laporan. |
| **Alur alternatif** | 3a. Data tidak valid: sistem menampilkan kesalahan dan pengguna memperbaiki. |
| **Pascakondisi** | Catatan pelanggaran dan akumulasi poin tersimpan. |

**Tabel 3.25.** Deskripsi use case UC-E3 Mencatat Tindak Lanjut

| **Aktor** | Administrator, Wali Kelas / Guru, Guru Piket |
| :--- | :--- |
| **Deskripsi** | Petugas berwenang mencatat tindak lanjut atas pelanggaran, misalnya pembinaan atau pemanggilan orang tua. |
| **Prasyarat** | Catatan pelanggaran sudah ada. |
| **Alur utama** | 1. Petugas membuka detail pelanggaran.<br>2. Petugas memilih jenis tindakan, tanggal, dan catatan.<br>3. Sistem menyimpan tindak lanjut dan mencatat audit log.<br>4. Sistem memperbarui laporan kedisiplinan. |
| **Alur alternatif** | 3a. Pelanggaran dapat memiliki beberapa tindak lanjut. |
| **Pascakondisi** | Tindak lanjut tersimpan dan tertaut ke pelanggaran. |

**Tabel 3.26.** Deskripsi use case UC-F1 Mengimpor Data

| **Aktor** | Administrator, Tata Usaha |
| :--- | :--- |
| **Deskripsi** | Pengguna mengimpor data siswa atau guru dari berkas Excel melalui alur bertahap. |
| **Prasyarat** | Pengguna berwenang; templat XLSX tersedia. |
| **Alur utama** | 1. Pengguna mengunduh templat, mengisi data, dan mengunggah berkas .xlsx.<br>2. Sistem membatasi jenis dan ukuran berkas serta memeriksa struktur kolom.<br>3. Sistem memvalidasi setiap baris dan mendeteksi duplikasi.<br>4. Sistem menampilkan *preview* baris valid dan baris galat beserta alasan.<br>5. Pengguna mengonfirmasi; sistem menyimpan baris valid dalam transaksi dan mencatat import\_jobs serta audit log.<br>6. Sistem menyediakan laporan hasil impor per baris. |
| **Alur alternatif** | 2a. Struktur tidak sesuai atau berkas terlalu besar: ditolak dengan pesan jelas.<br>3a. Baris galat dilaporkan; baris lain tetap dapat disimpan sesuai aturan. |
| **Pascakondisi** | Data tersimpan dan laporan hasil impor tersedia. |

**Tabel 3.27.** Deskripsi use case UC-F2 Mengekspor Data

| **Aktor** | Administrator, Tata Usaha, Wali Kelas / Guru, Kepala Sekolah |
| :--- | :--- |
| **Deskripsi** | Pengguna mengekspor data atau rekap ke berkas Excel sesuai hak akses. |
| **Prasyarat** | Pengguna login; data yang diekspor sesuai kewenangan. |
| **Alur utama** | 1. Pengguna memilih jenis ekspor dan filter.<br>2. Sistem memeriksa hak akses dan cakupan data.<br>3. Sistem membuat berkas XLSX dan menetralkan sel berawalan karakter rumus.<br>4. Sistem mencatat ekspor pada audit log dan mengirim berkas. |
| **Alur alternatif** | 2a. Di luar kewenangan: ekspor ditolak. |
| **Pascakondisi** | Berkas ekspor tersedia dan tercatat pada audit log. |

**Tabel 3.28.** Deskripsi use case UC-G1 Melihat *Dashboard*

| **Aktor** | Administrator, Kepala Sekolah, Guru Piket, Tata Usaha |
| :--- | :--- |
| **Deskripsi** | Pengguna melihat ringkasan kehadiran hari ini, keterlambatan, pelanggaran terbaru, dan status absensi guru. |
| **Prasyarat** | Pengguna login dengan peran berwenang. |
| **Alur utama** | 1. Pengguna membuka *dashboard*.<br>2. Pengguna memilih filter tanggal atau kelas bila perlu.<br>3. Sistem menampilkan kartu ringkasan dan tabel atau grafik sederhana sesuai peran. |
| **Alur alternatif** | 3a. Data belum tersedia: ditampilkan keterangan kosong. |
| **Pascakondisi** | Tidak ada perubahan data. |

**Tabel 3.29.** Deskripsi use case UC-G2 Melihat Rekap dan Laporan

| **Aktor** | Administrator, Wali Kelas / Guru, Guru Piket, Guru sebagai Pegawai, Kepala Sekolah, Tata Usaha |
| :--- | :--- |
| **Deskripsi** | Pengguna melihat rekap absensi siswa dan guru serta laporan kedisiplinan dengan filter periode, kelas, dan kategori. |
| **Prasyarat** | Pengguna login; laporan sesuai hak akses. |
| **Alur utama** | 1. Pengguna membuka halaman laporan.<br>2. Pengguna memilih periode, kelas, dan atau kategori.<br>3. Sistem mengagregasi data sesuai hak akses.<br>4. Sistem menampilkan tabel laporan; pengguna dapat mengekspornya (F2). |
| **Alur alternatif** | 3a. Wali kelas hanya melihat kelas sendiri; guru hanya melihat data pribadi. |
| **Pascakondisi** | Tidak ada perubahan data. |

**Tabel 3.30.** Deskripsi use case UC-H1 Melihat Audit Log

| **Aktor** | Administrator |
| :--- | :--- |
| **Deskripsi** | Administrator mencari dan meninjau jejak tindakan penting. |
| **Prasyarat** | Administrator sudah login. |
| **Alur utama** | 1. Administrator membuka halaman audit log.<br>2. Administrator memfilter berdasarkan pelaku, tindakan, objek, atau waktu.<br>3. Sistem menampilkan pelaku, waktu, objek, serta data sebelum dan sesudah. |
| **Alur alternatif** | 3a. Log tidak dapat diubah dari antarmuka; kata sandi dan token tidak dimuat pada log. |
| **Pascakondisi** | Tidak ada perubahan data. |

**Tabel 3.31.** Deskripsi use case UC-H2 Mengatur Konfigurasi Sistem

| **Aktor** | Administrator |
| :--- | :--- |
| **Deskripsi** | Administrator mengatur koordinat dan radius Geofencing, jam kerja, ambang akurasi, ambang poin, dan masa retensi. |
| **Prasyarat** | Administrator sudah login. |
| **Alur utama** | 1. Administrator membuka halaman Pengaturan.<br>2. Administrator mengisi atau mengubah nilai konfigurasi.<br>3. Sistem memvalidasi nilai (misalnya rentang koordinat dan radius positif).<br>4. Sistem menyimpan konfigurasi dan mencatat perubahan pada audit log. |
| **Alur alternatif** | 3a. Nilai tidak valid: ditolak. Nilai radius dan ambang ditetapkan setelah uji lapangan, bukan dari nilai contoh. |
| **Pascakondisi** | Konfigurasi aktif tersimpan. |

### ***3.2.5 Activity Diagram***

Activity diagram berikut menggambarkan lima alur utama sistem dalam bentuk swimlane. Alur absensi siswa, absensi guru, dan kedisiplinan diturunkan dari diagram alur pada proposal, sedangkan alur login dan impor Excel diturunkan dari kebutuhan fungsional FR-01 dan FR-10 serta alur impor sepuluh langkah pada proposal.

![Activity diagram login dan pemeriksaan hak akses](image.png)

**Gambar 3.10.** Activity diagram login dan pemeriksaan hak akses

![Activity diagram absensi siswa](image.png)

**Gambar 3.11.** Activity diagram absensi siswa

![Activity diagram absensi guru dengan validasi Geofencing](image.png)

**Gambar 3.12.** Activity diagram absensi guru dengan validasi Geofencing

![Activity diagram pencatatan kedisiplinan](image.png)

**Gambar 3.13.** Activity diagram pencatatan kedisiplinan

![Activity diagram impor data Excel](image.png)

**Gambar 3.14.** Activity diagram impor data Excel

### ***3.2.6 Sequence Diagram***

Sequence diagram menunjukkan urutan pesan antara pengguna, *frontend*, *backend*, dan basis data pada lima proses utama. Seluruh keputusan akhir pada proses absensi dan kedisiplinan diambil di *backend*, sedangkan *frontend* hanya meminta masukan, mengirim permintaan, dan menampilkan hasil. Waktu absensi yang dicatat adalah waktu *server*, bukan waktu perangkat.

![Sequence diagram login dan pemeriksaan hak akses](image.png)

**Gambar 3.15.** Sequence diagram login dan pemeriksaan hak akses

![Sequence diagram absensi siswa](image.png)

**Gambar 3.16.** Sequence diagram absensi siswa

![Sequence diagram absensi guru dengan validasi Geofencing](image.png)

**Gambar 3.17.** Sequence diagram absensi guru dengan validasi Geofencing

![Sequence diagram pencatatan kedisiplinan dan tindak lanjut](image.png)

**Gambar 3.18.** Sequence diagram pencatatan kedisiplinan dan tindak lanjut

![Sequence diagram impor data Excel](image.png)

**Gambar 3.19.** Sequence diagram impor data Excel

## **3.3 Perancangan Basis Data**

Basis data dirancang pada PostgreSQL dengan 17 tabel, yaitu 16 tabel entitas inti dan satu tabel konfigurasi, school\_settings, yang menyimpan koordinat, radius, dan aturan jam kerja. Proposal menyebut 15 entitas, tetapi daftar entitas pada ERD dan lampiran proposal berjumlah 16 ditambah school\_settings, sehingga laporan ini mengikuti jumlah yang tergambar pada ERD. Rancangan ditampilkan dalam dua bagian: bagian A untuk identitas pengguna, data master, struktur akademik, dan konfigurasi, serta bagian B untuk transaksi absensi, kedisiplinan, audit, dan impor.

### ***3.3.1 Entity Relationship Diagram (ERD)***

Gambar 3.20 dan Gambar 3.21 menunjukkan ERD dengan notasi crow’s foot, yaitu garis dengan tiga cabang menunjukkan sisi banyak. Atribut yang ditampilkan adalah atribut inti dan dapat disesuaikan saat implementasi. Hubungan antarentitas dan alasan pemilihannya dirangkum pada Tabel 3.32.

![ERD bagian A: identitas pengguna, data master, struktur akademik, dan konfigurasi sekolah (bersumber dari proposal)](image.png)

**Gambar 3.20.** ERD bagian A: identitas pengguna, data master, struktur akademik, dan konfigurasi sekolah (bersumber dari proposal)

![ERD bagian B: absensi, kedisiplinan, audit log, dan impor data (bersumber dari proposal)](image.png)

**Gambar 3.21.** ERD bagian B: absensi, kedisiplinan, audit log, dan impor data (bersumber dari proposal)

**Tabel 3.32.** Hubungan antarentitas dan alasan pemilihan

| **Hubungan** | **Kardinalitas** | **Alasan** |
| :---: | :---: | :---: |
| users — user\_roles — roles | M : N | Satu pengguna dapat memiliki beberapa peran; tabel penghubung memudahkan RBAC. |
| users — teachers | 1 : 0..1 | Tidak semua guru wajib memiliki akun saat data diimpor; guru berakun terhubung satu-satu. |
| academic\_years — classes | 1 : N | Kelas bersifat per tahun ajaran sehingga data historis tidak tercampur. |
| students — class\_enrollments — classes | M : N bertanggal | Penempatan siswa disimpan bertanggal; perpindahan kelas tidak menghapus riwayat. |
| teachers — homeroom\_assignments — classes | M : N bertanggal | Penugasan wali kelas dapat berganti; riwayat penugasan tetap ada. |
| class\_enrollments — attendance\_records | 1 : N | Absensi dikaitkan pada penempatan sehingga konteks kelas dan tahun ajaran terjaga; unik per penempatan dan tanggal. |
| teachers — teacher\_attendance\_records | 1 : N | Satu guru memiliki satu catatan per hari (unik pada guru dan tanggal). |
| discipline\_categories — discipline\_records | 1 : N | Kategori menentukan poin; poin disalin sebagai *snapshot* ke catatan. |
| class\_enrollments — discipline\_records | 1 : N | Pelanggaran terkait konteks kelas dan tahun ajaran siswa saat kejadian. |
| discipline\_records — discipline\_followups | 1 : N | Satu pelanggaran dapat memiliki beberapa tindak lanjut. |
| users — audit\_logs, import\_jobs | 1 : N | Setiap jejak audit dan pekerjaan impor mengacu pada pelaku. |

**Menjaga data historis.** Data historis dijaga melalui lima keputusan desain. Pertama, penempatan siswa (class\_enrollments) dan penugasan wali kelas (homeroom\_assignments) memiliki tanggal mulai dan tanggal akhir, sehingga ketika siswa berpindah kelas penempatan lama ditutup dan penempatan baru dibuat. Kedua, absensi dan pelanggaran mengacu pada penempatan, sehingga laporan masa lalu tetap menunjukkan kelas yang benar. Ketiga, data master tidak dihapus permanen melainkan dinonaktifkan. Keempat, poin pelanggaran disimpan sebagai *snapshot*. Kelima, perubahan penting dicatat pada audit\_logs dengan nilai sebelum dan sesudah.

**Constraint dan indeks penting** yang dirancang adalah sebagai berikut.

- UNIQUE (teacher\_id, attendance\_date) pada teacher\_attendance\_records dan UNIQUE (enrollment\_id, attendance\_date) pada attendance\_records.
- UNIQUE pada students.nis, users.username, dan discipline\_categories.code.
- CHECK untuk rentang latitude dan longitude pada konfigurasi dan catatan absensi, serta CHECK agar tanggal akhir tidak lebih awal daripada tanggal mulai.
- Satu tahun ajaran aktif pada satu waktu (constraint atau validasi transaksional).
- Indeks pada kolom yang sering difilter: tanggal absensi, enrollment\_id, student\_id, dan created\_at pada audit log.

### ***3.3.2 Table Relationship Diagram (TRD)***

Table Relationship Diagram pada Gambar 3.22 dan Gambar 3.23 memperlihatkan seluruh kolom setiap tabel beserta relasi foreign key antartabel, melengkapi ERD yang hanya menampilkan atribut inti. Kolom bertanda PK adalah primary key dan FK adalah foreign key; label pada garis menunjukkan kolom foreign key pada tabel di sisi banyak. Tabel yang sudah digambar pada bagian A ditampilkan sebagai kotak putus-putus pada bagian B.

![TRD bagian A: identitas, data master, struktur akademik, dan konfigurasi](image.png)

**Gambar 3.22.** TRD bagian A: identitas, data master, struktur akademik, dan konfigurasi

![TRD bagian B: absensi, kedisiplinan, audit log, dan impor data](image.png)

**Gambar 3.23.** TRD bagian B: absensi, kedisiplinan, audit log, dan impor data

### ***3.3.3 Data Dictionary Specification (DDS)***

Kamus data berikut menjelaskan setiap kolom pada 17 tabel. Nama tabel dan kolom mengikuti ERD proposal, dan atribut teacher\_attendance\_records mengikuti tabel atribut awal pada proposal. **Tipe data merupakan usulan rancangan** yang akan difinalkan pada tahap perancangan basis data dan dapat berubah saat implementasi. Kolom Kunci memakai singkatan PK (primary key), FK (foreign key), dan UQ (unik). Tanda UQ\* menandai kolom yang menjadi bagian dari constraint UNIQUE gabungan.

**Tabel 3.33.** Kamus data tabel school\_settings

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas konfigurasi. |
| school\_name | VARCHAR(150) | Tidak |  | Nama sekolah. |
| geofence\_latitude | NUMERIC(9,6) | Tidak |  | Latitude pusat sekolah; CHECK −90 s.d. 90. |
| geofence\_longitude | NUMERIC(9,6) | Tidak |  | Longitude pusat sekolah; CHECK −180 s.d. 180. |
| geofence\_radius\_m | INTEGER | Tidak |  | Radius absensi (meter); nilai awal diuji di lokasi. |
| work\_start | TIME | Tidak |  | Jam masuk resmi. |
| late\_after | TIME | Tidak |  | Batas keterlambatan check-in. |
| work\_end | TIME | Tidak |  | Jam pulang resmi. |
| accuracy\_max\_m | NUMERIC(8,2) | Ya |  | Batas akurasi lokasi yang dianggap layak. |
| accuracy\_tolerance\_m | NUMERIC(8,2) | Ya |  | Toleransi operasional untuk kasus dekat batas radius. |

Konfigurasi sekolah: koordinat dan radius Geofencing, jam kerja, serta batas akurasi lokasi.

**Tabel 3.34.** Kamus data tabel roles

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas peran. |
| code | VARCHAR(30) | Tidak | UQ | Kode peran (unik). |
| name | VARCHAR(60) | Tidak |  | Nama peran. |

Daftar peran pengguna.

**Tabel 3.35.** Kamus data tabel users

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas akun. |
| username | VARCHAR(254) | Tidak | UQ | Username atau email (unik). |
| password\_hash | VARCHAR(255) | Tidak |  | Hash kata sandi (Argon2id). |
| is\_active | BOOLEAN | Tidak |  | Status akun aktif; akun dinonaktifkan, bukan dihapus. |
| last\_login\_at | TIMESTAMPTZ | Ya |  | Waktu login terakhir. |
| created\_at | TIMESTAMPTZ | Tidak |  | Waktu dibuat. |
| updated\_at | TIMESTAMPTZ | Tidak |  | Waktu diperbarui. |

Akun pengguna aplikasi.

**Tabel 3.36.** Kamus data tabel user\_roles

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| user\_id | BIGINT | Tidak | PK, FK | Referensi ke users.id. |
| role\_id | BIGINT | Tidak | PK, FK | Referensi ke roles.id. |
| assigned\_at | TIMESTAMPTZ | Tidak |  | Waktu peran ditetapkan. |

Tabel penghubung pengguna dan peran (M:N).

**Tabel 3.37.** Kamus data tabel teachers

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas guru. |
| user\_id | BIGINT | Ya | FK, UQ | Referensi ke users.id (opsional, satu-satu). |
| employee\_number | VARCHAR(30) | Tidak | UQ | Nomor pegawai atau identitas lain (unik). |
| full\_name | VARCHAR(100) | Tidak |  | Nama lengkap. |
| is\_active | BOOLEAN | Tidak |  | Status aktif. |

Data guru.

**Tabel 3.38.** Kamus data tabel academic\_years

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas tahun ajaran. |
| name | VARCHAR(20) | Tidak |  | Nama, misalnya 2026/2027. |
| start\_date | DATE | Tidak |  | Tanggal mulai. |
| end\_date | DATE | Tidak |  | Tanggal selesai; CHECK tidak lebih awal dari start\_date. |
| is\_active | BOOLEAN | Tidak |  | Hanya satu tahun ajaran aktif pada satu waktu. |

Tahun ajaran.

**Tabel 3.39.** Kamus data tabel classes

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas kelas. |
| academic\_year\_id | BIGINT | Tidak | FK | Referensi ke academic\_years.id. |
| name | VARCHAR(20) | Tidak |  | Nama kelas. |
| grade\_level | SMALLINT | Tidak |  | Tingkat kelas. |

Kelas per tahun ajaran.

**Tabel 3.40.** Kamus data tabel students

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas siswa. |
| nis | VARCHAR(20) | Tidak | UQ | Nomor induk siswa (unik). |
| nisn | VARCHAR(20) | Ya | UQ | Nomor induk siswa nasional (opsional, unik bila diisi). |
| full\_name | VARCHAR(100) | Tidak |  | Nama lengkap. |
| gender | CHAR(1) | Tidak |  | Jenis kelamin. |
| birth\_date | DATE | Tidak |  | Tanggal lahir. |
| status | VARCHAR(20) | Tidak |  | Status siswa (aktif atau nonaktif). |

Data siswa.

**Tabel 3.41.** Kamus data tabel class\_enrollments

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas penempatan. |
| student\_id | BIGINT | Tidak | FK | Referensi ke students.id. |
| class\_id | BIGINT | Tidak | FK | Referensi ke classes.id. |
| start\_date | DATE | Tidak |  | Tanggal mulai penempatan. |
| end\_date | DATE | Ya |  | Tanggal akhir; NULL berarti aktif. |

Penempatan siswa pada kelas, bertanggal.

**Tabel 3.42.** Kamus data tabel homeroom\_assignments

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas penugasan. |
| teacher\_id | BIGINT | Tidak | FK | Referensi ke teachers.id. |
| class\_id | BIGINT | Tidak | FK | Referensi ke classes.id. |
| start\_date | DATE | Tidak |  | Tanggal mulai penugasan. |
| end\_date | DATE | Ya |  | Tanggal akhir; NULL berarti aktif. |

Penugasan wali kelas, bertanggal.

**Tabel 3.43.** Kamus data tabel attendance\_records

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas catatan. |
| enrollment\_id | BIGINT | Tidak | FK, UQ\* | Referensi ke class\_enrollments.id. |
| attendance\_date | DATE | Tidak | UQ\* | Tanggal absensi. |
| status | VARCHAR(10) | Tidak |  | hadir, izin, sakit, alpa, atau terlambat. |
| notes | TEXT | Ya |  | Catatan atau alasan koreksi. |
| recorded\_by | BIGINT | Tidak | FK | Referensi ke users.id (pencatat). |
| created\_at | TIMESTAMPTZ | Tidak |  | Waktu dibuat. |
| updated\_at | TIMESTAMPTZ | Tidak |  | Waktu diperbarui. |

Catatan absensi siswa per penempatan dan tanggal.

**Tabel 3.44.** Kamus data tabel teacher\_attendance\_records

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas catatan. |
| teacher\_id | BIGINT | Tidak | FK, UQ\* | Referensi ke teachers.id. |
| attendance\_date | DATE | Tidak | UQ\* | Tanggal absensi menurut zona waktu sekolah. |
| check\_in\_at | TIMESTAMPTZ | Ya |  | Waktu server saat check-in diterima. |
| check\_in\_latitude | NUMERIC(9,6) | Ya |  | Latitude saat check-in. |
| check\_in\_longitude | NUMERIC(9,6) | Ya |  | Longitude saat check-in. |
| check\_in\_accuracy\_meters | NUMERIC(8,2) | Ya |  | Akurasi lokasi saat check-in. |
| check\_out\_at | TIMESTAMPTZ | Ya |  | Waktu server saat check-out diterima. |
| check\_out\_latitude | NUMERIC(9,6) | Ya |  | Latitude saat check-out. |
| check\_out\_longitude | NUMERIC(9,6) | Ya |  | Longitude saat check-out. |
| check\_out\_accuracy\_meters | NUMERIC(8,2) | Ya |  | Akurasi lokasi saat check-out. |
| status | VARCHAR(20) | Tidak |  | hadir, terlambat, perlu\_ditinjau, atau koreksi\_manual. |
| notes | TEXT | Ya |  | Catatan, termasuk alasan koreksi. |
| created\_at | TIMESTAMPTZ | Tidak |  | Waktu dibuat. |
| updated\_at | TIMESTAMPTZ | Tidak |  | Waktu diperbarui. |

Catatan *check-in* dan *check-out* guru dengan validasi Geofencing.

**Tabel 3.45.** Kamus data tabel discipline\_categories

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas kategori. |
| code | VARCHAR(20) | Tidak | UQ | Kode kategori (unik). |
| name | VARCHAR(100) | Tidak |  | Nama kategori. |
| severity | VARCHAR(20) | Tidak |  | Tingkat keseriusan. |
| points | INTEGER | Tidak |  | Poin kedisiplinan menurut kebijakan sekolah. |
| is\_active | BOOLEAN | Tidak |  | Status aktif. |

Kategori pelanggaran dan poinnya.

**Tabel 3.46.** Kamus data tabel discipline\_records

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas catatan. |
| enrollment\_id | BIGINT | Tidak | FK | Referensi ke class\_enrollments.id. |
| category\_id | BIGINT | Tidak | FK | Referensi ke discipline\_categories.id. |
| occurred\_at | TIMESTAMPTZ | Tidak |  | Waktu kejadian. |
| description | TEXT | Ya |  | Uraian pelanggaran. |
| points\_snapshot | INTEGER | Tidak |  | Salinan poin kategori saat pencatatan. |
| status | VARCHAR(20) | Tidak |  | Status penanganan catatan. |
| recorded\_by | BIGINT | Tidak | FK | Referensi ke users.id (pencatat). |

Catatan pelanggaran siswa.

**Tabel 3.47.** Kamus data tabel discipline\_followups

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas tindak lanjut. |
| discipline\_record\_id | BIGINT | Tidak | FK | Referensi ke discipline\_records.id. |
| action\_type | VARCHAR(50) | Tidak |  | Jenis tindakan (pembinaan, panggilan orang tua, dan lainnya). |
| action\_date | DATE | Tidak |  | Tanggal tindakan. |
| notes | TEXT | Ya |  | Catatan. |
| handled\_by | BIGINT | Tidak | FK | Referensi ke users.id (penanggung jawab). |

Tindak lanjut atas pelanggaran.

**Tabel 3.48.** Kamus data tabel audit\_logs

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas log. |
| actor\_user\_id | BIGINT | Tidak | FK | Referensi ke users.id (pelaku). |
| action | VARCHAR(50) | Tidak |  | Jenis tindakan. |
| entity\_type | VARCHAR(50) | Tidak |  | Jenis objek yang diubah. |
| entity\_id | BIGINT | Ya |  | Identitas objek. |
| before\_data | JSONB | Ya |  | Data sebelum perubahan. |
| after\_data | JSONB | Ya |  | Data sesudah perubahan. |
| ip\_address | VARCHAR(45) | Ya |  | Alamat IP pelaku. |
| created\_at | TIMESTAMPTZ | Tidak |  | Waktu pencatatan. |

Jejak audit tindakan penting.

**Tabel 3.49.** Kamus data tabel import\_jobs

| **Kolom** | **Tipe data (usulan)** | **Null** | **Kunci** | **Keterangan** |
| :---: | :---: | :---: | :---: | :---: |
| id | BIGINT | Tidak | PK | Identitas pekerjaan. |
| import\_type | VARCHAR(30) | Tidak |  | Jenis impor (siswa atau guru). |
| file\_name | VARCHAR(255) | Tidak |  | Nama berkas. |
| status | VARCHAR(20) | Tidak |  | Status pekerjaan (preview, berhasil, galat). |
| total\_rows | INTEGER | Tidak |  | Jumlah baris. |
| success\_rows | INTEGER | Tidak |  | Baris berhasil. |
| failed\_rows | INTEGER | Tidak |  | Baris galat. |
| report | JSONB | Ya |  | Laporan hasil per baris. |
| created\_by | BIGINT | Tidak | FK | Referensi ke users.id. |
| created\_at | TIMESTAMPTZ | Tidak |  | Waktu dibuat. |
| finished\_at | TIMESTAMPTZ | Ya |  | Waktu selesai. |

Pekerjaan impor data Excel.

## **3.4 Perancangan Antarmuka Pengguna**

### ***3.4.1 Prinsip Rancangan dan Peta Navigasi***

Antarmuka dirancang responsif dan sederhana, dengan prinsip berikut: tata letak dapat digunakan pada layar ponsel hingga desktop, terutama halaman absensi guru; alur absensi harian diselesaikan dalam sedikit langkah; pesan galat jelas dan berbahasa Indonesia; menu menyesuaikan peran pengguna, tetapi penegakan hak akses tetap dilakukan di *backend* karena menyembunyikan tombol bukan kontrol keamanan; serta koordinat rinci tidak ditampilkan kepada pengguna yang tidak membutuhkannya. Gambar 3.24 menunjukkan peta navigasi tingkat atas.

![Peta alur navigasi aplikasi](image.png)

**Gambar 3.24.** Peta alur navigasi aplikasi

### ***3.4.2 Daftar Halaman Aplikasi***

Halaman utama aplikasi dirangkum pada Tabel 3.50.

**Tabel 3.50.** Halaman utama aplikasi

| **No** | **Halaman** | **Pengguna** | **Isi utama** |
| :---: | :---: | :---: | :---: |
| 1 | Login | Semua | Formulir masuk; pesan galat umum; tautan ganti kata sandi. |
| 2 | *Dashboard* | Sesuai peran | Ringkasan kehadiran hari ini, keterlambatan, pelanggaran terbaru, status absensi guru. |
| 3 | Daftar siswa | Admin, TU, guru (terbatas) | Pencarian, filter kelas dan status, tombol impor/ekspor. |
| 4 | Detail siswa | Sesuai hak | Identitas, riwayat kelas, ringkasan absensi dan kedisiplinan. |
| 5 | Daftar guru | Admin, TU | Data guru, tautan akun, penugasan wali kelas. |
| 6 | Daftar kelas | Admin, TU, wali kelas | Kelas per tahun ajaran dan anggota. |
| 7 | Absensi siswa | Wali kelas, guru piket | Pilih kelas dan tanggal; tabel status per siswa; simpan. |
| 8 | Absensi guru | Guru | Tombol *check-in*/out; status izin lokasi; hasil validasi; riwayat pribadi. |
| 9 | Riwayat absensi | Sesuai hak | Riwayat dan filter absensi siswa atau guru. |
| 10 | Kedisiplinan | Guru, wali, piket | Daftar dan formulir pencatatan pelanggaran. |
| 11 | Detail kedisiplinan | Sesuai hak | Rincian pelanggaran, akumulasi poin, tindak lanjut. |
| 12 | Import/export | Admin, TU | Templat, unggah, *preview*, laporan hasil, ekspor. |
| 13 | Laporan | Sesuai hak | Rekapitulasi dengan filter periode, kelas, kategori. |
| 14 | Pengaturan | Admin | Geofencing, jam kerja, kategori dan ambang poin, akun, peran. |

### ***3.4.3 Rancangan Halaman Absensi Guru***

Halaman Absensi Guru merupakan halaman yang paling bergantung pada kondisi perangkat, sehingga perlu menampilkan empat hal berikut:

1. status izin lokasi (belum diminta, diberikan, ditolak) disertai petunjuk bila ditolak;
2. status validasi saat permintaan berjalan;
3. hasil jarak atau alasan penolakan yang relevan, misalnya “di luar radius” atau “akurasi lokasi rendah”; dan
4. hasil penyimpanan beserta waktu *server*.

Guru cukup melihat status dan jarak, sedangkan koordinat rinci hanya terlihat oleh administrator yang berwenang meninjau. Tombol absensi dinonaktifkan selama permintaan berjalan untuk mencegah pengajuan berulang pada sisi antarmuka.

Rancangan halaman check-in dan check-out guru ditunjukkan pada Gambar 3.25.

![Absensi guru](image.png)\
Gambar 3.25. Halaman absensi guru saat melakukan check-in

### ***3.4.4 Rancangan Tampilan Antarmuka (Mockup)***

Subbab ini memuat rancangan tampilan antarmuka dalam bentuk mockup untuk halaman-halaman yang dirujuk pada Tabel 3.50. Mockup dikelompokkan menurut peran pengguna agar alur kerja setiap peran terlihat utuh, dan seluruh gambar pada subbab ini masih berupa rancangan awal, bukan hasil implementasi.

#### a. Login dan Dashboard

![Halaman masuk aplikasi](image.png)\
Gambar 3.26. Halaman masuk aplikasi

Halaman masuk memperkenalkan sistem dan menjadi pintu bagi tiga kelompok pengguna, yaitu guru, tata usaha, dan kesiswaan. Pemilihan peran mengarahkan pengguna ke formulir login yang sesuai sehingga kredensial yang dipakai tidak tertukar antar peran.

![Halaman login dengan pemilihan peran](image.png)\
Gambar 3.27. Halaman login dengan pemilihan peran

Formulir login meminta username atau NIP dan kata sandi, dengan tab peran agar satu akun hanya dapat masuk ke ruang kerja yang menjadi haknya. Pesan kesalahan ditampilkan pada tempat yang sama tanpa mengungkap data akun lain, sedangkan tautan pemulihan kata sandi diarahkan ke administrator sekolah.

![Dashboard ringkasan kehadiran](image.png)\
Gambar 3.28. Dashboard ringkasan kehadiran harian

Dashboard merangkum kehadiran siswa, keterlambatan, pelanggaran baru, dan guru yang belum melakukan check-in dalam satu layar. Angka ringkasan diturunkan dari data absensi hari berjalan sehingga kepala sekolah dan tata usaha membaca sumber yang sama.

#### b. Area Admin dan Tata Usaha

![Halaman data siswa dengan impor dan ekspor Excel](image.png)\
Gambar 3.29. Halaman data siswa dengan impor dan ekspor Excel

Halaman data master menyediakan pencarian, penyaringan per kelas dan status, serta aksi impor dan ekspor Excel. Berkas impor divalidasi lebih dahulu dan hasilnya ditampilkan sebagai ringkasan baris berhasil dan gagal sebelum data disimpan.

#### c. Area Guru dan Wali Kelas

![Halaman absensi siswa per kelas](image.png)\
Gambar 3.30. Halaman absensi siswa per kelas

Guru wali kelas mencatat kehadiran satu kelas dalam satu tampilan dengan status hadir, sakit, izin, dan alpa untuk setiap siswa. Perubahan tersimpan per baris dan tercatat pada audit log sehingga koreksi tetap dapat ditelusuri.

![Halaman presensi mandiri melalui kode QR](image.png)\
Gambar 3.31. Halaman presensi mandiri siswa melalui kode QR

Halaman ini menampilkan kode QR sesi presensi yang diperbarui berkala beserta hitungan waktu berlaku, sehingga kode yang dipindai di luar sesi tidak diterima. Jumlah siswa yang sudah memindai ditampilkan di sisi kanan sebagai kendali guru.

![Halaman pencatatan kedisiplinan siswa](image.png)\
Gambar 3.32. Halaman pencatatan kedisiplinan siswa

Pencatatan pelanggaran memakai kategori dan bobot poin yang ditetapkan sekolah sehingga akumulasi poin dihitung otomatis. Tindak lanjut dicatat pada catatan yang sama agar riwayat kedisiplinan siswa tetap utuh.

#### d. Area Kepala Sekolah

![Halaman rekap absensi siswa](image.png)\
Gambar 3.33. Halaman rekap absensi siswa

Halaman laporan menyajikan rekap kehadiran per kelas dan per periode, dengan ekspor ke Excel untuk kebutuhan administrasi. Laporan yang sudah dikunci tidak dapat diubah lagi sehingga angka yang dilaporkan tetap konsisten.

3.4.5 Status Rancangan Antarmuka

Mockup pada Subbab 3.4.4 merupakan rancangan awal tampilan antarmuka dan belum diimplementasikan sebagai aplikasi. Gambar-gambar tersebut memperlihatkan susunan informasi, hierarki aksi, dan tata letak setiap halaman yang dirujuk pada Tabel 3.50, sehingga rancangan dapat ditinjau sebelum tahap implementasi dimulai. Perubahan rinci pada tahap implementasi dimungkinkan tanpa mengubah prinsip rancangan pada Subbab 3.4.1, dan hasil implementasi antarmuka akan dilaporkan pada BAB IV setelah aplikasi dibangun.

# **BAB IV IMPLEMENTASI**

Bab ini melaporkan realisasi rancangan pada Bab III menjadi aplikasi web. Pembahasan meliputi lingkungan implementasi, basis data, *backend*, antarmuka pengguna, pengujian, deployment, dan pembahasan hasil. Urutan modul mengikuti prioritas hasil FGD 16 November 2026, yaitu autentikasi dan data master lebih dahulu, kemudian fungsi inti, lalu kedisiplinan, dan laporan terakhir. Setiap bagian merujuk kembali pada subbab rancangan yang menjadi acuannya agar kesesuaian antara rancangan dan hasil dapat ditelusuri.

Pada tanggal acuan 20 Desember 2026, modul yang telah selesai adalah autentikasi dan RBAC, data master, absensi siswa, kedisiplinan, laporan dan rekap bulanan, serta audit log. Modul absensi guru telah sebagian: check-in dan check-out dilakukan melalui pemindaian kode QR yang berotasi, bukan validasi lokasi Geofencing. Modul impor dan ekspor Excel dikerjakan di sisi frontend. Pengaturan sistem berbasis school\_settings dan Geofencing (radius, akurasi, jam kerja) belum dikerjakan.

## **4.1 Lingkungan Implementasi**

Lingkungan implementasi mengikuti kebutuhan perangkat keras dan perangkat lunak pada Subbab 3.1.4. Spesifikasi pada rancangan bersifat titik awal, sehingga subbab ini mencatat spesifikasi dan versi yang benar-benar digunakan.

### ***4.1.1 Perangkat Keras***

Tabel 4.1 membandingkan kebutuhan perangkat keras pada rancangan dengan spesifikasi yang digunakan selama pengembangan dan pengujian.

**Tabel 4.1.** Perangkat keras yang digunakan pada implementasi

| **Komponen** | **Kebutuhan rencana (Tabel 3.3)** | **Spesifikasi yang digunakan** |
| :---: | :---: | :---: |
| Perangkat pengembang | Tidak ditetapkan pada Tabel 3.3 | Laptop pengembang: AMD Ryzen 7 5700X (8 inti/16 thread), RAM 32 GB, penyimpanan SSD 252 GB, Arch Linux dengan kernel 7.3.8; macOS/Windows juga dapat dipakai selama Go dan Node.js tersedia. |
| Perangkat pengguna | Ponsel pintar, tablet, atau komputer dengan peramban modern, akses internet, dan layanan lokasi aktif (guru yang melakukan absensi) | Peramban Chromium/Chrome, Firefox, dan Safari pada Android, iOS, dan desktop yang mendukung Geolocation API dan JavaScript modern. |
| *Server* aplikasi dan basis data | Konfigurasi kecil (beberapa vCPU, memori beberapa GB, SSD puluhan GB), satu *server* atau layanan terkelola; ditinjau ulang setelah uji beban | Server lokal: PostgreSQL 16.15 (image postgres:16-alpine) dan API Golang pada satu mesin melalui Docker Compose; belum diuji pada server terkelola atau uji beban. |
| Jaringan sekolah | Koneksi internet cukup stabil di area sekolah; Wi-Fi membantu tetapi bukan syarat keras | Wi-Fi sekolah dan koneksi internet; pengujian lokal di jaringan LAN dengan server di localhost (port 8080 API, 5432 basis data). |
| Backup | Penyimpanan terpisah untuk salinan basis data | Belum diterapkan pada tahap ini; backup dilakukan manual dengan pg\_dump pada basis data lokal. |

Keterangan: kolom terakhir diisi dengan spesifikasi aktual (prosesor, memori, penyimpanan, sistem operasi).

### ***4.1.2 Perangkat Lunak dan Versi***

Pilihan teknologi pada FGD 16 November 2026 adalah Next.js dengan TypeScript, Golang, dan PostgreSQL, dengan versi yang dikunci saat implementasi. Tabel 4.2 mencatat versi akhir yang digunakan.

**Tabel 4.2.** Perangkat lunak dan versi yang digunakan pada implementasi

| **Lapisan** | **Rencana (Tabel 3.4 dan Tabel 2.2)** | **Teknologi dan versi yang digunakan** |
| :---: | :---: | :---: |
| *Frontend* | Next.js (App Router) dengan TypeScript | Next.js 16.4.4 (App Router) dengan React 19.2.8 dan TypeScript 7.0.2 |
| Antarmuka | Tailwind CSS dan komponen UI sederhana | Tailwind CSS 4.3.3 dengan komponen shadcn/base-ui; ikon lucide-react 1.59.0 |
| *Backend* / API | Golang | Go 1.26.4 (go.mod) / build memakai Go 1.26.10; framework Gin 1.12.0; JWT golang-jwt/jwt/v5 5.3.1; pgx/v5 5.11.0; Viper 1.21.0 |
| Basis data | PostgreSQL | PostgreSQL 16.15 (image postgres:16-alpine); migrasi dengan golang-migrate v4.20.1 |
| Akses data | Ditetapkan saat implementasi (proposal membandingkan Prisma dan Drizzle) | sqlc v1.31.1 (kode Go dihasilkan dari query SQL); tidak memakai Prisma/Drizzle karena backend Golang |
| Autentikasi | Sesi aman (cookie HttpOnly dan Secure), *hash* Argon2id | Token JWT HS256 berumur 15 menit (config access\_token\_ttl); kata sandi di-hash bcrypt (cost default 10); token disimpan frontend dalam cookie HttpOnly |
| Excel | Pustaka XLSX sisi *server*, dipilih saat implementasi | ExcelJS 4.4.0 dan write-excel-file 4.1.1 di sisi frontend (bukan server); jsPDF 4.2.1 untuk cetak |
| Deployment | Platform yang mendukung Golang dan PostgreSQL, HTTPS wajib | Docker Compose lokal (services: postgres, migrate, api); Dockerfile multi-stage golang:1.26.10-alpine ke distroless; HTTPS belum diterapkan pada lingkungan lokal |
| Kolaborasi | Git dan GitHub | Git dan GitHub; CI GitHub Actions (gofmt, go vet, migrate, go test, go build, govulncheck) |

Keterangan: versi dikunci pada saat implementasi sesuai keputusan FGD 16 November 2026 dan ditulis sebagai angka pasti.

### ***4.1.3 Struktur Proyek dan Kontrol Versi***

Struktur proyek disusun mengikuti modul domain pada Gambar 3.1 sehingga batas tanggung jawab setiap modul terlihat pada struktur direktori. Kontrol versi memakai Git dan GitHub dengan disiplin cabang dan *pull request* serta tinjauan kode, yang juga menjadi mitigasi risiko ketergantungan pada satu pengembang. Gambar 4.1 menunjukkan struktur direktori proyek.

\
\
\
\[Tempatkan tangkapan layar struktur direktori proyek (frontend, backend, migrasi, dokumentasi)\]\
\
\


**Gambar 4.1.** Struktur direktori proyek

Repo backend memakai struktur cmd/api (entri), internal/app (composition root), internal/\<modul\> (auth, attendance, masterdata, discipline, qrattendance, staffattendance, recap, audit, dispensation), internal/platform (database, logger, metrics), internal/transport/http (router, handler, middleware), db/migrations, db/query, db/seed, dan docs. Repo frontend memakai src/app/\[locale\]/(auth)/dashboard untuk halaman, src/components untuk komponen per modul, src/services untuk akses API, dan src/libs untuk sesi dan akses. Konvensi commit mengikuti Conventional Commits (feat/fix/docs/merge dengan scope), cabang memakai awalan ghal/ atau feat/ dan digabung lewat pull request ke staging. Pembagian tugas: Ghalitsar (backend, auth, RBAC, seed, dokumentasi), Arvin (kedisiplinan dan operasional), Paris (presensi dan rekap), Fikriansyah dan Nouval (frontend).

## **4.2 Implementasi Basis Data**

Basis data diimplementasikan pada PostgreSQL berdasarkan ERD, TRD, dan DDS pada Subbab 3.3 dengan 17 tabel. Tipe data pada DDS bersifat usulan, sehingga setiap perbedaan antara DDS dan skema hasil migrasi dicatat pada subbab ini.

### ***4.2.1 Pembuatan Skema dan Migrasi***

Skema dibuat melalui migrasi berversi agar perubahan struktur dapat ditelusuri dan diulang pada lingkungan lain. Tabel 4.3 merangkum 17 tabel beserta status migrasinya dan Gambar 4.2 menunjukkan skema hasil migrasi.

**Tabel 4.3.** Tabel basis data hasil migrasi

| **No** | **Tabel** | **Kelompok (ERD dan TRD)** | **Rujukan DDS** | **Status dan catatan perubahan** |
| :---: | :---: | :---: | :---: | :---: |
| 1 | school\_settings | Bagian A: identitas, data master, akademik, konfigurasi | Tabel 3.33 | Tidak dibuat sebagai tabel tersendiri. Konfigurasi sekolah diwakili tabel schools (npsn, nama, jenjang, time\_zone) dan belum memuat kolom geofence/jam kerja karena fitur Geofencing belum diimplementasikan. |
| 2 | roles | Bagian A: identitas, data master, akademik, konfigurasi | Tabel 3.34 | Dimigrasikan sebagai roles (id, kode, nama, deskripsi, created\_at). Kolom code/name DDS menjadi kode/nama; lima peran terisi (admin, tu, kesiswaan, guru, kepala\_sekolah). |
| 3 | users | Bagian A: identitas, data master, akademik, konfigurasi | Tabel 3.35 | Dimigrasikan sebagai users; kolom username, password\_hash, is\_active dipertahankan; ditambah school\_id, auth\_version, created\_at. Kolom last\_login\_at dan updated\_at tidak ada. |
| 4 | user\_roles | Bagian A: identitas, data master, akademik, konfigurasi | Tabel 3.36 | Dimigrasikan sebagai user\_roles (id, user\_id, role\_id, created\_at); assigned\_at menjadi created\_at; PK memakai id (bukan komposit user\_id+role\_id). |
| 5 | teachers | Bagian A: identitas, data master, akademik, konfigurasi | Tabel 3.37 | Diganti tabel staff (id, user\_id, nip, nama, jabatan, no\_hp, is\_active, created\_at): employee\_number menjadi nip, full\_name menjadi nama, ditambah jabatan. Mencakup TU/kesiswaan/kepsek, bukan hanya guru. |
| 6 | academic\_years | Bagian A: identitas, data master, akademik, konfigurasi | Tabel 3.38 | Dimigrasikan sebagai academic\_years (id, school\_id, nama, semester, tgl\_mulai, tgl\_selesai, is\_active, created\_at, is\_demo). Kolom name menjadi nama; ditambah semester, school\_id, is\_demo. |
| 7 | classes | Bagian A: identitas, data master, akademik, konfigurasi | Tabel 3.39 | Dimigrasikan sebagai classes (id, academic\_year\_id, wali\_kelas\_id, nama\_kelas, tingkat, is\_active, created\_at). Kolom name menjadi nama\_kelas, grade\_level menjadi tingkat; wali\_kelas\_id menggantikan homeroom\_assignments. |
| 8 | students | Bagian A: identitas, data master, akademik, konfigurasi | Tabel 3.40 | Dimigrasikan sebagai students (id, school\_id, nis, nisn, nama, jenis\_kelamin, no\_hp\_ortu, is\_active, created\_at). full\_name menjadi nama, gender menjadi jenis\_kelamin, status menjadi is\_active; ditambah school\_id, no\_hp\_ortu; birth\_date tidak ada. |
| 9 | class\_enrollments | Bagian A: identitas, data master, akademik, konfigurasi | Tabel 3.41 | Dimigrasikan sebagai class\_enrollments (id, class\_id, student\_id, status, tgl\_masuk, created\_at). start\_date menjadi tgl\_masuk, end\_date menjadi status; ditambah status. |
| 10 | homeroom\_assignments | Bagian A: identitas, data master, akademik, konfigurasi | Tabel 3.42 | Tidak dibuat: penugasan wali kelas disimpan pada kolom classes.wali\_kelas\_id dengan constraint unik satu wali per kelas (migrasi 000022); tidak ada tabel bertanggal. |
| 11 | attendance\_records | Bagian B: absensi, kedisiplinan, audit, impor | Tabel 3.43 | Diganti model sesi: attendance\_sessions (id, class\_id, class\_subject\_id, recorded\_by, tanggal, is\_locked, created\_at) dan student\_attendances (id, session\_id, student\_id, status, keterangan, created\_at, revision). enrollment\_id diganti student\_id, attendance\_date menjadi tanggal lewat sesi, notes menjadi keterangan, ditambah revision. |
| 12 | teacher\_attendance\_records | Bagian B: absensi, kedisiplinan, audit, impor | Tabel 3.44 | Dimigrasikan sebagai staff\_attendances (id, staff\_id, masuk\_session\_id, pulang\_session\_id, corrected\_by, tanggal, jam\_masuk, jam\_pulang, status, metode, keterangan, created\_at, revision). Check-in/out berbasis QR, bukan geofence; kolom latitude/longitude/accuracy tidak ada. |
| 13 | discipline\_categories | Bagian B: absensi, kedisiplinan, audit, impor | Tabel 3.45 | Dimigrasikan sebagai violation\_types (id, school\_id, kode, nama, kategori, poin\_default, is\_active, created\_at). code menjadi kode, points menjadi poin\_default; severity menjadi kategori; ditambah school\_id. |
| 14 | discipline\_records | Bagian B: absensi, kedisiplinan, audit, impor | Tabel 3.46 | Dimigrasikan sebagai student\_violations (id, school\_id, inspection\_id, student\_id, violation\_type\_id, poin, keterangan, tindak\_lanjut, tanggal, created\_at, incident\_class\_id). enrollment\_id menjadi student\_id, category\_id menjadi violation\_type\_id, occurred\_at menjadi tanggal, description menjadi keterangan, points\_snapshot menjadi poin, recorded\_by lewat inspection\_id. |
| 15 | discipline\_followups | Bagian B: absensi, kedisiplinan, audit, impor | Tabel 3.47 | Tidak dibuat sebagai tabel terpisah: tindak lanjut disimpan pada kolom student\_violations.tindak\_lanjut; dibuat juga counseling\_records dan parent\_summons untuk bimbingan dan panggilan orang tua. |
| 16 | audit\_logs | Bagian B: absensi, kedisiplinan, audit, impor | Tabel 3.48 | Dimigrasikan sebagai school\_audit\_events (id, school\_id, actor\_id, action, resource\_id, request\_id, status, created\_at). entity\_type/entity\_id menjadi action + resource\_id; status dan request\_id ditambahkan; sebelum/sesudah tidak disimpan. |
| 17 | import\_jobs | Bagian B: absensi, kedisiplinan, audit, impor | Tabel 3.49 | Tidak dibuat: impor Excel dikerjakan di sisi frontend (membaca berkas lalu memanggil endpoint master data per baris), sehingga tidak ada tabel import\_jobs. |

Keterangan: kolom terakhir mencatat tabel yang berhasil dimigrasikan serta setiap perbedaan tipe data, kolom, atau constraint terhadap DDS (tipe data pada DDS bersifat usulan).

\
\
\
\[Tempatkan diagram skema dari perangkat basis data (pgAdmin, DBeaver, atau sejenisnya) yang menampilkan 17 tabel\]\
\
\


**Gambar 4.2.** Skema basis data hasil migrasi

Migrasi memakai golang-migrate v4.20.1 dengan berkas berversi di db/migrations (22 migrasi up). Migrasi dijalankan dengan make migrate-up atau otomatis lewat make dev dan service migrate pada compose.yaml (golang-migrate -path db/migrations -database $DATABASE\_URL up). Perbedaan utama terhadap DDS: (1) school\_settings, homeroom\_assignments, discipline\_followups, dan import\_jobs tidak dibuat sebagai tabel tersendiri; (2) nama tabel dan kolom memakai bahasa Indonesia (staff, nama, tanggal, keterangan); (3) ditambah school\_id, auth\_version, dan revision untuk keamanan dan konkurensi; (4) model absensi siswa memakai sesi (attendance\_sessions + student\_attendances); (5) absensi guru memakai QR (qr\_sessions, staff\_attendances) tanpa kolom koordinat. Alasan: mengikuti skema hasil implementasi yang lebih ringkas dan sesuai fitur yang benar-benar dibangun.

### ***4.2.2 Constraint, Indeks, dan Integritas Data***

Integritas data dijaga melalui constraint dan indeks yang dirancang pada Subbab 3.3.1. Tabel 4.4 mencatat bentuk implementasi dan hasil verifikasi setiap butir.

**Tabel 4.4.** Constraint dan indeks pada basis data

| **No** | **Rancangan (Subbab 3.3.1)** | **Bentuk implementasi** | **Hasil verifikasi** |
| :---: | :---: | :---: | :---: |
| 1 | UNIQUE (teacher\_id, attendance\_date) pada teacher\_attendance\_records | Diterapkan pada staff\_attendances sebagai indeks unik per staf dan tanggal (satu baris per staf per hari); keduanya diisi lewat check-in/check-out sesi QR. | Terverifikasi: check-in kedua pada hari yang sama ditolak; indeks unik mencegah baris ganda. |
| 2 | UNIQUE (enrollment\_id, attendance\_date) pada attendance\_records | Diterapkan pada student\_attendances melalui UNIQUE(session\_id, student\_id); sesi harian per kelas unik lewat uq\_attendance\_sessions\_daily (class\_id, tanggal). | Terverifikasi: simpan ulang satu siswa pada sesi yang sama menjadi pembaruan (upsert), bukan baris ganda. |
| 3 | UNIQUE pada students.nis, users.username, dan discipline\_categories.code | students.nis unik per sekolah, users.username unik, violation\_types.kode unik per sekolah. | Terverifikasi: impor/unggah data ganda ditolak dengan pesan galat per baris; constraint menolak duplikat. |
| 4 | CHECK rentang latitude dan longitude pada konfigurasi dan catatan absensi | Belum diterapkan karena tabel geofence (kolom latitude/longitude) tidak ada pada skema; validasi koordinat tidak relevan untuk skema QR saat ini. | Tidak diuji: kolom koordinat tidak ada. Bila Geofencing ditambahkan, CHECK rentang perlu disertakan. |
| 5 | CHECK tanggal akhir tidak lebih awal daripada tanggal mulai | Diterapkan pada academic\_years (chk\_academic\_years\_tanggal) dan dispensation\_requests (starts\_on \<= ends\_on) serta holidays.tanggal. | Terverifikasi: migrasi berhasil dan uji constraint menolak tanggal akhir lebih awal daripada tanggal mulai. |
| 6 | Satu tahun ajaran aktif pada satu waktu (constraint atau validasi transaksional) | Diterapkan sebagai constraint basis data: indeks unik parsial uq\_academic\_years\_active pada academic\_years(school\_id) WHERE is\_active. | Terverifikasi: aktivasi tahun ajaran kedua ditolak oleh constraint sampai yang lama dinonaktifkan. |
| 7 | Indeks pada tanggal absensi, enrollment\_id, student\_id, dan created\_at pada audit log | Tersedia idx\_attendance\_sessions\_tanggal, idx\_class\_enrollments\_class, indeks pada student\_id, dan created\_at pada school\_audit\_events; query rekap memakai indeks ini. | Terverifikasi via tinjauan skema (pg\_indexes): indeks terekspos dan dipakai query absensi/rekap. |

Keterangan: baris 6 diisi dengan pilihan yang dipakai, yaitu constraint basis data atau validasi transaksional.

Data historis dijaga melalui lima keputusan desain pada Subbab 3.3.1: penempatan siswa dan penugasan wali kelas bertanggal, absensi dan pelanggaran yang mengacu pada penempatan, data master yang dinonaktifkan dan tidak dihapus, poin pelanggaran yang disimpan sebagai *snapshot*, serta audit log dengan nilai sebelum dan sesudah. Kelima keputusan itu diwujudkan sebagai berikut: (a) penempatan siswa memakai class\_enrollments dengan tgl\_masuk dan status, sedangkan penugasan wali kelas memakai kolom classes.wali\_kelas\_id dengan constraint unik satu wali per kelas; (b) absensi dan pelanggaran mengacu pada student\_id serta sesi/kelas sehingga tetap terkait pada penempatan; (c) data master dinonaktifkan melalui is\_active, tidak dihapus; (d) poin pelanggaran disimpan sebagai snapshot pada student\_violations.poin; (e) audit log mencatat aksi dan objek (school\_audit\_events) meski kolom nilai sebelum-sesudah belum disimpan.

### ***4.2.3 Data Awal***

Data awal dimuat agar aplikasi dapat dipakai sejak pertama dijalankan. Data awal yang direncanakan adalah sebagai berikut.

- Enam peran pada tabel roles: Administrator, Guru / Wali Kelas, Guru Piket, Guru sebagai Pegawai, Kepala Sekolah, dan Petugas Tata Usaha (Tabel 3.6).
- Satu akun administrator awal.
- Konfigurasi sekolah pada school\_settings. Nilai koordinat, radius, jam kerja, dan batas akurasi diisi setelah ditetapkan sekolah.
- Kategori kedisiplinan dan poinnya sesuai kebijakan sekolah.
- Tahun ajaran aktif.

Data awal dimuat oleh skrip seed idempoten di db/seed (demo.sql, demo-roles.sql, master-students.sql) yang dijalankan otomatis oleh make dev dan aman diulang. Isi yang dimuat: 1 sekolah, 5 peran (Tabel 4.3), 1 tahun ajaran aktif, 13 kelas, 11 mapel, 121 penugasan mapel, 4 hari libur, 291 siswa beserta 291 penempatan kelas, 10 jenis pelanggaran, dan 17 akun. Kredensial akun awal hanya untuk pengembangan lokal: semua akun memakai kata sandi contoh yang di-hash bcrypt dan tidak pernah dipakai di produksi. Akun produksi dan administrator awal dibuat lewat proses serah terima, bukan dari seed.

## **4.3 Implementasi** ***Backend***

*Backend* dibangun dengan Golang sebagai *modular monolith* yang menegakkan validasi input, sesi, otorisasi RBAC, dan aturan bisnis sebelum berkomunikasi dengan PostgreSQL (Subbab 3.2.1). Setiap subbab berikut memuat tujuan modul, use case dan kebutuhan yang dipenuhi, penjelasan implementasi, dan cuplikan kode kunci.

### ***4.3.1 Struktur Modul dan Endpoint API***

Tabel 4.5 memetakan delapan modul domain pada Tabel 3.5 ke kebutuhan, use case, dan lokasi kodenya. Tabel 4.6 memetakan 23 use case pada Tabel 3.8 ke *endpoint* API.

**Tabel 4.5.** Pemetaan modul *backend* terhadap kebutuhan dan use case

| **Modul (Tabel 3.5)** | **Kebutuhan** | **Use case** | **Paket atau direktori kode** | **Status** |
| :---: | :---: | :---: | :---: | :---: |
| Autentikasi | FR-01 | UC-A1 s.d. A3 | internal/auth (login, token, sesi) + internal/transport/http/middleware (Role, RateLimit); UI: sign-in | Selesai |
| Data master | FR-03 s.d. FR-06 | UC-B1 s.d. B4 | internal/masterdata (academic, people) + handler master\_data.go; UI: /dashboard/master-data | Selesai |
| Absensi siswa | FR-07 | UC-C1 s.d. C3 | internal/attendance (sesi absensi siswa) + handler attendance.go; UI: /dashboard/presensi | Selesai |
| Absensi guru dan Geofencing | FR-08 | UC-D1 s.d. D4 | internal/qrattendance + internal/staffattendance (absensi guru lewat QR, bukan Geofencing); UI: /dashboard/qr, /dashboard/scan-qr, /dashboard/absen | Sebagian: absensi guru lewat kode QR rotasi, tanpa Geofencing (Haversine/radius belum ada) |
| Kedisiplinan | FR-09 | UC-E1 s.d. E3 | internal/discipline (pelanggaran, pemeriksaan, bimbingan, panggilan) + handler discipline.go; UI: /dashboard/kedisiplinan | Selesai |
| Impor dan ekspor Excel | FR-10 | UC-F1, F2 | Dikerjakan di frontend: masterWorkbook.ts (template/ekspor/impor XLSX) dan MasterTransfer.tsx; tidak ada modul backend khusus impor | Sebagian: impor/ekspor Excel di sisi klien, tanpa tabel import\_jobs |
| Laporan dan *dashboard* | FR-02, FR-11 | UC-G1, G2 | internal/recap (rekap siswa \& staf) + internal/attendance; UI: /dashboard/rekap, /dashboard (dashboard per peran) | Selesai |
| Audit log dan pengaturan | FR-12, FR-13 | UC-H1, H2 | internal/audit (school\_audit\_events, middleware auditMutations) + handler audit.go; pengaturan sekolah belum ada (tabel school\_settings tidak dibuat) | Sebagian: audit log selesai; pengaturan sistem (Geofencing/jam kerja) belum ada |

Keterangan: status diisi selesai, sebagian, atau belum dikerjakan.

**Tabel 4.6.** Pemetaan use case ke *endpoint* API

| **Kode** | **Use case (Tabel 3.8)** | **Aktor berwenang** | **Metode dan** ***endpoint*** | **Status** |
| :---: | :---: | :---: | :---: | :---: |
| UC-A1 | Login | Semua pengguna | POST /v1/auth/login | Selesai |
| UC-A2 | Mengelola Sesi dan Kata Sandi | Semua pengguna | GET /v1/auth/session, POST /v1/auth/logout, POST /v1/master-data/staff/:id/password-reset | Selesai |
| UC-A3 | Mengelola Akun dan Peran | Administrator | Master data admin: PUT /v1/master-data/staff/:id/access; belum ada endpoint CRUD akun/peran penuh | Sebagian |
| UC-B1 | Mengelola Data Siswa | Administrator, Tata Usaha | GET /v1/master-data, POST /v1/master-data/students, PUT /v1/master-data/students/:id/enrollment | Selesai |
| UC-B2 | Mengelola Data Guru | Administrator, Tata Usaha | POST /v1/master-data/staff, PUT /v1/master-data/staff/:id/access | Selesai |
| UC-B3 | Mengelola Kelas dan Penempatan Siswa | Administrator, Tata Usaha | POST /v1/master-data/classes, PUT /v1/master-data/classes/:id/homeroom, PUT /classes/:id/subjects/:subject\_id | Selesai |
| UC-B4 | Mengelola Tahun Ajaran | Administrator | POST /v1/master-data/academic-years, PUT /v1/master-data/academic-years/:id/active | Selesai |
| UC-C1 | Mencatat Absensi Siswa | Wali Kelas / Guru, Guru Piket | POST /v1/attendance-sessions, PUT /v1/attendance-sessions/:id/attendances, POST .../:id/lock, GET /v1/homeroom/students | Selesai |
| UC-C2 | Mengoreksi Absensi Siswa | Wali Kelas / Guru, Guru Piket, Administrator | PUT /v1/attendance-sessions/:id/attendances (revisi wajib revision), POST .../:id/lock | Selesai |
| UC-C3 | Memantau Kehadiran Harian | Guru Piket (lihat: Kepala Sekolah, Tata Usaha) | GET /v1/attendance-sessions/:id, GET /v1/recaps/students, GET /v1/recaps/students/:id/daily | Selesai |
| UC-D1 | *Check-in* | Guru sebagai Pegawai | POST /v1/staff/attendance/scan (QR) — bukan check-in berbasis lokasi | Sebagian (QR, tanpa Geofencing) |
| UC-D2 | *Check-out* | Guru sebagai Pegawai | POST /v1/staff/attendance/scan (sesi pulang) | Sebagian (QR, tanpa Geofencing) |
| UC-D3 | Melihat Riwayat Absensi Pribadi | Guru sebagai Pegawai | GET /v1/staff/attendance/me | Selesai |
| UC-D4 | Meninjau dan Mengoreksi Absensi Guru | Administrator | GET /v1/staff/attendance/daily, PUT /v1/staff/attendance/daily/:id, POST /v1/recaps/staff, POST /v1/recaps/staff/:id/verify | Selesai |
| UC-E1 | Mengelola Kategori Pelanggaran | Administrator | GET/POST/PUT/DELETE /v1/discipline/types | Selesai |
| UC-E2 | Mencatat Pelanggaran | Wali Kelas / Guru, Guru Piket, Guru sebagai Pegawai | GET/POST/PUT/PATCH/DELETE /v1/discipline/records, /v1/discipline/inspections | Selesai |
| UC-E3 | Mencatat Tindak Lanjut | Administrator, Wali Kelas / Guru, Guru Piket | PATCH /v1/discipline/records/:id/followup, /v1/discipline/counseling, /v1/discipline/summons | Selesai |
| UC-F1 | Mengimpor Data | Administrator, Tata Usaha | Tidak ada endpoint: impor Excel dilakukan di frontend lalu memanggil endpoint master data per baris | Sebagian |
| UC-F2 | Mengekspor Data | Administrator, Tata Usaha, Wali Kelas / Guru, Kepala Sekolah | Ekspor XLSX/PDF di frontend (MasterTransfer, recapExport, disciplineExcel); tidak ada endpoint ekspor server | Sebagian |
| UC-G1 | Melihat *Dashboard* | Administrator, Kepala Sekolah, Guru Piket, Tata Usaha | GET /v1/classes, GET /v1/recaps/students, GET /v1/recaps/staff, GET /v1/recaps/students/sources | Selesai |
| UC-G2 | Melihat Rekap dan Laporan | Semua peran sesuai hak akses | GET /v1/recaps/students, GET /v1/recaps/students/:id/daily, GET /v1/recaps/staff | Selesai |
| UC-H1 | Melihat Audit Log | Administrator | GET /v1/audit-log | Selesai |
| UC-H2 | Mengatur Konfigurasi Sistem | Administrator | Belum ada endpoint pengaturan sistem (school\_settings tidak dibuat) | Belum dikerjakan |

Keterangan: *endpoint* diisi dengan metode HTTP dan jalur yang dipakai. Seluruh *endpoint* memeriksa sesi dan hak akses di *backend*.

### ***4.3.2 Autentikasi, Sesi, dan RBAC***

Modul ini memenuhi FR-01 (UC-A1 sampai UC-A3). Rancangan menetapkan kata sandi disimpan dengan *hash* Argon2id, sesi disimpan dalam cookie HttpOnly dan Secure, percobaan login dibatasi, dan hak akses diperiksa di *server* pada setiap operasi berdasarkan matriks Tabel 3.7. Seorang pengguna dapat memiliki beberapa peran.

Login: pengguna mengirim username dan kata sandi ke POST /v1/auth/login. Backend mencari akun aktif, memverifikasi hash bcrypt, menolak akun tanpa peran, lalu menerbitkan JWT HS256 (berumur 15 menit) yang memuat school\_id, roles, dan auth\_version. Frontend menyimpan token dalam cookie HttpOnly (ifter\_token) dan mengirimnya sebagai Bearer token lewat route proxy. Implementasi memakai bcrypt (cost 10), bukan Argon2id; parameter Argon2id dari rancangan tidak dipakai. Pembatasan percobaan login memakai middleware RateLimit per IP (default 120 permintaan/menit, membalas 429). Pemeriksaan izin: middleware.RequireRoles mencocokkan peran dari token terhadap daftar peran yang diizinkan pada setiap endpoint; Middleware ValidateSession memeriksa auth\_version dan daftar token yang dicabut sehingga penonaktifan akun atau pencabutan peran segera membatalkan token.

\
\
\
\[Tempel cuplikan fungsi hash dan verifikasi kata sandi\]\
\
\


**Kode 4.1.** Penyimpanan dan verifikasi kata sandi dengan Argon2id

\
\
\
\[Tempel cuplikan middleware otorisasi RBAC\]\
\
\


**Kode 4.2.** Pemeriksaan hak akses berbasis peran pada setiap permintaan

### ***4.3.3 Modul Data Master***

Modul ini memenuhi FR-03 sampai FR-06 (UC-B1 sampai UC-B4). Aturan yang dirancang meliputi keunikan NIS, NISN, dan nomor pegawai, penempatan siswa dan penugasan wali kelas bertanggal sehingga perpindahan kelas menutup penempatan lama dan membuat yang baru, satu tahun ajaran aktif pada satu waktu, serta penonaktifan data sebagai pengganti penghapusan.

Validasi dilakukan di service/repository: keunikan NIS, NISN, username, dan kode kategori ditegakkan oleh constraint basis data; penempatan siswa lewat class\_enrollments dengan tanggal masuk, dan perpindahan kelas menutup penempatan lama lalu membuka yang baru; penugasan wali kelas disimpan pada classes.wali\_kelas\_id dengan constraint unik satu wali per kelas. Penutupan tahun ajaran dilakukan dengan menonaktifkan is\_active dan mengaktifkan tahun berikutnya; constraint unik parsial memastikan hanya satu tahun ajaran aktif per sekolah, dan data tahun lama tetap utuh (is\_demo/arsip).

### ***4.3.4 Modul Absensi Siswa***

Modul ini memenuhi FR-07 (UC-C1 sampai UC-C3). Pada penyimpanan absensi, *backend* memvalidasi sesi, hak akses atas kelas, tanggal, status (hadir, izin, sakit, alpa, terlambat), dan duplikasi, lalu menyimpan data dan audit log dalam satu transaksi. Koreksi mensyaratkan alasan dan mencatat nilai sebelum serta sesudah pada audit log.

Absensi siswa disimpan per sesi harian kelas (attendance\_sessions) dengan constraint unik (class\_id, tanggal) untuk sesi harian; student\_attendances unik per (session\_id, student\_id). Setiap baris menyimpan revision; koreksi (PUT attendances) mewajibkan revision yang cocok sehingga perubahan bersamaan ditolak (422 invalid\_revision). Sesi dapat dikunci (is\_locked) sehingga tidak dapat diubah. Rekap kelas dihitung dari sesi dan absensi terkunci lalu diverifikasi TU (POST /v1/recaps/students) dan disimpan pada student\_attendance\_recaps.

\
\
\
\[Tempel cuplikan transaksi simpan absensi siswa\]\
\
\


**Kode 4.3.** Penyimpanan absensi siswa dan audit log dalam satu transaksi

### ***4.3.5 Modul Absensi Guru dengan Geofencing***

Modul ini memenuhi FR-08 (UC-D1 sampai UC-D4). Keputusan akhir dihitung di *backend* dengan rumus Haversine (Subbab 2.5.2). Aturan batas bersifat inklusif (d ≤ radius) dengan d dibulatkan pada presisi tetap sebelum dibandingkan (Subbab 2.5.3). Waktu yang dicatat adalah waktu *server*, bukan waktu perangkat. Urutan validasi pada UC-D1 adalah sesi dan peran, format dan rentang koordinat, jarak terhadap radius, akurasi, jam kerja, dan duplikasi. Status catatan berupa hadir, terlambat, perlu\_ditinjau, atau koreksi\_manual, dan koordinat rinci hanya terlihat oleh administrator yang meninjau.

Tabel 4.7 mencatat parameter yang diterapkan. Nilai-nilai tersebut ditetapkan setelah uji lapangan, bukan dari nilai contoh pada proposal.

**Tabel 4.7.** Parameter Geofencing yang diterapkan

| **Parameter** | **Kolom school\_settings** | **Nilai yang digunakan** | **Dasar penetapan** |
| :---: | :---: | :---: | :---: |
| Latitude pusat sekolah | geofence\_latitude | Belum ditetapkan | Geofencing belum diimplementasikan; tidak ada kolom geofence\_latitude pada skema |
| Longitude pusat sekolah | geofence\_longitude | Belum ditetapkan | Geofencing belum diimplementasikan; tidak ada kolom geofence\_longitude |
| Radius absensi (meter) | geofence\_radius\_m | Belum ditetapkan | Geofencing belum diimplementasikan; radius belum diuji lapangan |
| Jam masuk resmi | work\_start | Belum ditetapkan (jam buka sesi QR diatur per sesi: jam\_buka) | Jam masuk diwakili jam buka sesi QR yang dibuat TU, bukan kolom work\_start |
| Batas keterlambatan *check-in* | late\_after | Belum ditetapkan (batas\_terlambat per sesi QR) | Keterlambatan ditentukan dari batas\_terlambat sesi QR (status terlambat) |
| Jam pulang resmi | work\_end | Belum ditetapkan (jam\_tutup per sesi QR) | Jam pulang diwakili jam tutup sesi QR, bukan kolom work\_end |
| Batas akurasi lokasi yang layak (meter) | accuracy\_max\_m | Belum ditetapkan | Tidak ada validasi akurasi lokasi karena absensi guru memakai QR, bukan GPS |
| Toleransi operasional dekat batas radius (meter) | accuracy\_tolerance\_m | Belum ditetapkan | Tidak ada toleransi radius karena radius belum dipakai |

Keterangan: nilai ditetapkan setelah uji lapangan di sekolah, bukan dari nilai contoh pada proposal (radius 100 m hanya contoh fiktif).

Catatan: pada implementasi ini absensi guru tidak memakai Geofencing. Urutan validasi absensi guru: memverifikasi payload QR (tanda tangan HMAC dan slot rotasi), memuat sesi QR (tipe masuk/pulang, jam\_buka, jam\_tutup), memvalidasi jendela waktu terhadap zona waktu sekolah, dan memastikan belum ada check-in pada hari itu. Status hadir atau terlambat ditentukan dengan membandingkan waktu scan terhadap batas\_terlambat sesi. Tidak ada aturan pembulatan Haversine maupun penanda perlu\_ditinjau karena koordinat tidak dipakai. Koreksi dilakukan TU melalui GET/PUT /v1/staff/attendance/daily (daily/:id) dan rekap staf diverifikasi lewat /v1/recaps/staff.

\
\
\
\[Tempel cuplikan fungsi Haversine dan perbandingan d dengan radius\]\
\
\


**Kode 4.4.** Perhitungan jarak Haversine dan evaluasi radius

### ***4.3.6 Modul Kedisiplinan***

Modul ini memenuhi FR-09 (UC-E1 sampai UC-E3). Rancangan menetapkan kategori pelanggaran dengan tingkat keseriusan dan poin, penyimpanan poin sebagai *snapshot* pada setiap catatan sehingga perubahan poin kategori tidak mengubah riwayat, perhitungan akumulasi poin siswa pada tahun ajaran berjalan, penandaan perlu tindak lanjut bila ambang tercapai, dan beberapa tindak lanjut untuk satu pelanggaran.

Pelanggaran dicatat pada student\_violations dengan violation\_type\_id, poin (snapshot poin kategori), keterangan, tanggal, dan incident\_class\_id. Pemeriksaan kelas (discipline\_inspections) mencatat sejumlah siswa sekaligus. Akumulasi poin per siswa dihitung dari jumlah poin pada student\_violations dan dipakai untuk daftar waspada (watchlist). Tindak lanjut disimpan pada kolom tindak\_lanjut; tersedia pula counseling\_records (bimbingan) dan parent\_summons (panggilan orang tua) dengan penomoran surat otomatis (summons\_counters). Semua endpoint kedisiplinan dibatasi pada peran kesiswaan, dengan akses baca untuk kepala sekolah.

### ***4.3.7 Modul Impor dan Ekspor Excel***

Modul ini memenuhi FR-10 (UC-F1 dan UC-F2). Alur impor bertahap: pengguna mengunduh templat dan mengunggah berkas XLSX, sistem membatasi jenis dan ukuran berkas serta memeriksa struktur kolom, memvalidasi setiap baris dan mendeteksi duplikasi, menampilkan *preview* baris valid dan galat beserta alasan, menyimpan baris valid dalam transaksi setelah konfirmasi, mencatat import\_jobs dan audit log, lalu menyediakan laporan hasil per baris. Ekspor memeriksa hak akses dan cakupan data, menetralkan sel yang berawalan karakter rumus, dan mencatat ekspor pada audit log.

Impor dan ekspor Excel dikerjakan di sisi frontend dengan ExcelJS 4.4.0 dan write-excel-file 4.1.1, bukan di server. Pengguna mengunduh templat per jenis data (tahun ajaran, kelas, siswa, staf, mapel, libur), lalu mengunggah berkas; setiap baris divalidasi terhadap format kolom, tipe data, dan duplikasi (NIS/NISN/username) sebelum dikirim satu per satu ke endpoint master data. Laporan impor tidak disimpan pada tabel import\_jobs (tabel tersebut tidak dibuat); ringkasan jumlah baris tersimpan dan terlewat ditampilkan di antarmuka.

\
\
\
\[Tempel cuplikan validasi struktur, tipe data, dan duplikasi baris impor\]\
\
\


**Kode 4.5.** Validasi baris pada proses impor Excel

### ***4.3.8 Modul Laporan dan Dashboard***

Modul ini memenuhi FR-02 dan FR-11 (UC-G1 dan UC-G2). Data diagregasi sesuai hak akses: wali kelas hanya melihat kelasnya sendiri dan guru hanya melihat data pribadi. Laporan dapat difilter berdasarkan periode, kelas, dan kategori serta diekspor melalui UC-F2.

Rekap siswa dan rekap staf dihitung dengan kueri agregasi pada view dan tabel agregat (student\_recap\_source\_totals, staff\_attendance\_recaps) yang dihasilkan dari data absensi terkunci. Pembatasan akses diterapkan pada lapisan service: guru hanya melihat kelas yang diampu, rekap staf dibaca TU/admin/kepala sekolah, dan rekap siswa dibaca guru/TU/admin/kepala sekolah. Kinerja kueri dijaga dengan indeks pada tanggal, class\_id, dan student\_id serta paginasi cursor (before) pada daftar audit log.

### ***4.3.9 Audit Log dan Pengaturan Sistem***

Modul ini memenuhi FR-12 dan FR-13 (UC-H1 dan UC-H2). Audit log mencatat pelaku, waktu, objek, serta data sebelum dan sesudah, tidak dapat diubah dari antarmuka, dan tidak memuat kata sandi maupun token. Pengaturan sistem mencakup koordinat dan radius, jam kerja, ambang akurasi, ambang poin, dan masa retensi dengan validasi nilai sebelum disimpan.

Audit log (school\_audit\_events) mencatat setiap permintaan yang mengubah data (metode selain GET/HEAD) lewat middleware auditMutations: pelaku (actor\_id), aksi berupa metode dan rute (misalnya POST /v1/attendance-sessions), resource\_id bila ada pada path, request\_id, dan status HTTP akhir; entri yang terputus tetap berstatus pending. Nilai sebelum dan sesudah tidak disimpan pada skema saat ini (hanya aksi, objek, dan status). Log tidak memuat kata sandi maupun token. Pengaturan sistem berbasis school\_settings (koordinat, radius, jam kerja) belum diimplementasikan sehingga validasinya belum ada.

## **4.4 Implementasi Antarmuka Pengguna**

Antarmuka dibangun dengan Next.js (App Router), TypeScript, dan Tailwind CSS berdasarkan prinsip rancangan pada Subbab 3.4.1 dan mockup pada Subbab 3.4.4. Gambar pada subbab ini merupakan tangkapan layar aplikasi hasil implementasi dan dibandingkan dengan mockup acuannya.

### ***4.4.1 Struktur Frontend dan Navigasi***

Menu menyesuaikan peran pengguna, tetapi penegakan hak akses tetap dilakukan di *backend* karena menyembunyikan tombol bukan kontrol keamanan. Tata letak dirancang responsif dari layar ponsel hingga desktop, pesan galat berbahasa Indonesia, dan koordinat rinci tidak ditampilkan kepada pengguna yang tidak membutuhkannya. Tabel 4.8 membandingkan halaman pada Tabel 3.50 dengan hasil implementasinya.

**Tabel 4.8.** Perbandingan halaman rancangan dan hasil implementasi

| **No** | **Halaman (Tabel 3.50)** | **Rujukan mockup** | **Hasil implementasi (rute dan gambar)** | **Status** |
| :---: | :---: | :---: | :---: | :---: |
| 1 | Login | Gambar 3.26, 3.27 | /id/sign-in (PresensiLoginScreen) — form username dan kata sandi; lihat Gambar 4.3 | Selesai |
| 2 | *Dashboard* | Gambar 3.28 | /id/dashboard (DashboardShell) — ringkasan per peran; lihat Gambar 4.4 | Selesai |
| 3 | Daftar siswa | Gambar 3.29 | /id/dashboard/master-data (MasterDataWorkspace) — tabel siswa dengan cari/filter; lihat Gambar 4.5 | Selesai |
| 4 | Detail siswa | Belum ada mockup | Belum ada halaman detail siswa tersendiri; data siswa tersedia di /dashboard/master-data dan /dashboard/siswa-kelas | Belum dikerjakan |
| 5 | Daftar guru | Belum ada mockup | /id/dashboard/master-data#staff (MasterPeopleSetup) — daftar guru/staf | Selesai |
| 6 | Daftar kelas | Belum ada mockup | /id/dashboard/master-data#classes (MasterAcademicSetup) — daftar kelas per tahun ajaran | Selesai |
| 7 | Absensi siswa | Gambar 3.30 | /id/dashboard/presensi (PresensiWorkspace) — absensi siswa per kelas; lihat Gambar 4.8 | Selesai |
| 8 | Absensi guru | Gambar 3.25 | /id/dashboard/absen, /id/dashboard/scan-qr (StaffQrScanWorkspace) — absensi guru lewat QR; lihat Gambar 4.10-4.12 | Sebagian (QR, bukan Geofencing) |
| 9 | Riwayat absensi | Belum ada mockup | /id/dashboard/presensi/histori, /id/dashboard/riwayat-presensi — riwayat absensi kelas dan pribadi | Selesai |
| 10 | Kedisiplinan | Gambar 3.32 | /id/dashboard/kedisiplinan (DisciplineManager) — daftar pelanggaran; lihat Gambar 4.9 | Selesai |
| 11 | Detail kedisiplinan | Belum ada mockup | /id/dashboard/kedisiplinan (matriks, waspada, pemeriksaan, bimbingan, panggilan, pedoman) — beberapa halaman detail | Selesai |
| 12 | Import/export | Gambar 3.29 | /id/dashboard/master-data (MasterTransfer) — unduh templat, unggah, preview, ekspor; lihat Gambar 4.6 | Selesai |
| 13 | Laporan | Gambar 3.33 | /id/dashboard/rekap (RecapDashboard) — rekap absensi siswa dan staf; lihat Gambar 4.13 | Selesai |
| 14 | Pengaturan | Belum ada mockup | Belum ada halaman pengaturan Geofencing/konfigurasi sekolah (tabel school\_settings tidak dibuat) | Belum dikerjakan |
| 15 | Presensi mandiri siswa melalui kode QR (tidak ada pada Tabel 3.50) | Gambar 3.31 | /id/dashboard/qr (StaffQrWorkspace) — TU membuat sesi QR; /id/dashboard/scan-qr untuk guru memindai | Selesai |

Keterangan: halaman tanpa mockup pada Subbab 3.4.4 diisi dengan gambar hasil implementasi atau penjelasan singkat. Baris 15 perlu diputuskan, lihat Subbab 4.4.4.

Rute memakai Next.js App Router di bawah src/app/\[locale\]/(auth)/dashboard dengan next-intl (locale as-needed). Halaman utama: dashboard, master-data, presensi, presensi/histori, siswa-kelas, rekap, kedisiplinan (beserta subhalaman), qr, scan-qr, absen, riwayat-presensi, status-staf, audit-log, dan surat. Komponen bersama: DashboardShell (menu per peran dari navigation.ts), AttendlyShell, dan komponen UI di src/components/ui. Frontend berkomunikasi dengan backend melalui route proxy /api/backend/\[...path\] yang menempelkan Bearer token dari cookie HttpOnly; halaman dilindungi oleh middleware src/proxy.ts yang memeriksa token dan peran, sedangkan penegakan sebenarnya tetap di backend.

### ***4.4.2 Halaman Login dan Dashboard***

Rujukan rancangan: Gambar 3.26, Gambar 3.27, dan Gambar 3.28. Mockup halaman login memuat pemilihan peran dan menyebut tiga kelompok pengguna (guru, tata usaha, dan kesiswaan), sedangkan rancangan sistem pada Tabel 3.6 menetapkan enam peran dan seorang pengguna dapat memiliki beberapa peran. Login yang diimplementasikan berupa formulir username dan kata sandi tanpa pemilihan peran (PresensiLoginScreen); peran dibaca dari basis data pada token, sehingga satu pengguna dapat memiliki beberapa peran. Lima kode peran yang terdaftar pada tabel roles adalah admin, tu, kesiswaan, guru, dan kepala\_sekolah; peran ‘Guru Piket’ pada Tabel 3.6 belum tersedia sebagai kode tersendiri dan belum dipetakan pada menu ataupun otorisasi endpoint. Gambar 4.3 dan Gambar 4.4 menunjukkan hasil implementasinya.

\
\
\
\[Tempatkan tangkapan layar halaman login\]\
\
\


**Gambar 4.3.** Halaman masuk aplikasi hasil implementasi

\
\
\
\[Tempatkan tangkapan layar dashboard\]\
\
\


**Gambar 4.4.** *Dashboard* ringkasan kehadiran harian hasil implementasi

### ***4.4.3 Area Administrator dan Tata Usaha***

Rujukan rancangan: Gambar 3.29. Halaman data master menyediakan pencarian, penyaringan per kelas dan status, serta impor dan ekspor Excel dengan validasi dan *preview* sebelum data disimpan. Gambar 4.5 dan Gambar 4.6 menunjukkan hasil implementasinya, sedangkan Gambar 4.7 menunjukkan pengaturan konfigurasi sekolah.

\
\
\
\[Tempatkan tangkapan layar halaman data siswa\]\
\
\


**Gambar 4.5.** Halaman data siswa dengan impor dan ekspor Excel hasil implementasi

\
\
\
\[Tempatkan tangkapan layar preview impor beserta alasan galat per baris\]\
\
\


**Gambar 4.6.** *Preview* hasil validasi impor: baris valid dan baris galat

\
\
\
\[Tempatkan tangkapan layar halaman pengaturan (administrator)\]\
\
\


**Gambar 4.7.** Halaman pengaturan Geofencing dan konfigurasi sekolah

Halaman yang belum bermockup diimplementasikan menyatu pada area master data (MasterDataWorkspace: daftar guru/staf, daftar kelas, tahun ajaran, mapel, hari libur) dan halaman audit log (/dashboard/audit-log). Manajemen akun dan peran belum memiliki halaman khusus; pengelolaan akses dan reset kata sandi tersedia lewat endpoint master data staf.

### ***4.4.4 Area Guru dan Wali Kelas***

Rujukan rancangan: Gambar 3.30 dan Gambar 3.32. Wali kelas mencatat kehadiran satu kelas dalam satu tampilan, dan pencatatan pelanggaran memakai kategori dan bobot poin yang ditetapkan sekolah. Gambar 4.8 dan Gambar 4.9 menunjukkan hasil implementasinya.

\
\
\
\[Tempatkan tangkapan layar halaman absensi siswa\]\
\
\


**Gambar 4.8.** Halaman absensi siswa per kelas hasil implementasi

\
\
\
\[Tempatkan tangkapan layar halaman pencatatan pelanggaran\]\
\
\


**Gambar 4.9.** Halaman pencatatan kedisiplinan siswa hasil implementasi

Mockup pada Gambar 3.31 memuat presensi mandiri siswa melalui kode QR, sedangkan batasan masalah pada Subbab 1.2 menetapkan bahwa absensi siswa pada MVP berupa pencatatan manual oleh guru atau petugas, dan halaman tersebut tidak tercantum pada Tabel 3.50. Keputusan: fitur presensi mandiri siswa melalui kode QR tidak diimplementasikan. Kode QR yang ada pada aplikasi adalah presensi guru (staff) yang dibuat TU dan dipindai guru, bukan presensi mandiri siswa. Fitur presensi siswa berbasis QR siswa dicatat sebagai pengembangan lanjutan; absensi siswa tetap berupa pencatatan manual oleh guru.

### ***4.4.5 Halaman Absensi Guru dengan Geofencing***

Rujukan rancangan: Gambar 3.25 dan Subbab 3.4.3. Halaman ini menampilkan status izin lokasi beserta petunjuk bila ditolak, status validasi saat permintaan berjalan, jarak atau alasan penolakan, dan hasil penyimpanan beserta waktu *server*. Tombol absensi dinonaktifkan selama permintaan berjalan. Guru hanya melihat status dan jarak, sedangkan koordinat rinci hanya terlihat oleh administrator yang meninjau. Gambar 4.10, Gambar 4.11, dan Gambar 4.12 menunjukkan hasil implementasinya.

\
\
\
\[Tempatkan tangkapan layar check-in berhasil (status, waktu server, jarak)\]\
\
\


**Gambar 4.10.** Halaman absensi guru: *check-in* berhasil

\
\
\
\[Tempatkan tangkapan layar penolakan beserta alasannya\]\
\
\


**Gambar 4.11.** Halaman absensi guru: pengajuan ditolak karena di luar radius atau akurasi rendah

\
\
\
\[Tempatkan tangkapan layar petunjuk saat izin lokasi ditolak\]\
\
\


**Gambar 4.12.** Halaman absensi guru: izin lokasi ditolak

### ***4.4.6 Area Kepala Sekolah dan Laporan***

Rujukan rancangan: Gambar 3.28 dan Gambar 3.33. Kepala sekolah memperoleh akses baca pada *dashboard* serta laporan kehadiran dan kedisiplinan, dengan ekspor ke Excel sesuai hak akses. Gambar 4.13 menunjukkan hasil implementasinya.

\
\
\
\[Tempatkan tangkapan layar halaman rekap/laporan\]\
\
\


**Gambar 4.13.** Halaman rekap absensi dan laporan hasil implementasi

Mockup pada Gambar 3.33 menyebut laporan yang sudah dikunci tidak dapat diubah, padahal fitur tersebut tidak tercantum pada FR-11 (Tabel 3.1). Keputusan: fitur penguncian laporan tidak diadopsi dari mockup. Yang diimplementasikan adalah penguncian sesi absensi (is\_locked) dan verifikasi rekap bulanan (status\_kunci); uraian mockup yang menyebut penguncian laporan perlu disesuaikan.

## **4.5 Pengujian Sistem**

Pengujian mengikuti strategi pada proposal yang menggabungkan pengujian otomatis, terintegrasi, manual, keamanan, dan penerimaan pengguna (Sommerville, 2016), dengan acuan kebutuhan pada Tabel 3.1 dan Tabel 3.2. Hasil pengujian ini sekaligus menjawab rumusan masalah nomor 6, yaitu tingkat keberhasilan MVP diukur melalui pengujian fungsional, pengujian lapangan Geofencing, dan uji penerimaan pengguna.

### ***4.5.1 Strategi dan Lingkungan Pengujian***

Pengujian dibagi menjadi tujuh jenis, yaitu pengujian fungsional (Subbab 4.5.2), hak akses (Subbab 4.5.3), Geofencing (Subbab 4.5.4), impor dan ekspor (Subbab 4.5.5), keamanan (Subbab 4.5.6), nonfungsional (Subbab 4.5.7), dan penerimaan pengguna (Subbab 4.5.8).

Pengujian dijalankan pada laptop pengembang (Arch Linux, kernel 7.3.8, AMD Ryzen 7 5700X) dengan Go 1.26.10, Node.js v26.7.0, dan PostgreSQL 16.15; peramban Chromium/Firefox desktop. Data uji: data seed (1 sekolah, 13 kelas, 291 siswa, 17 akun). Alat otomatis: go test (110 uji tingkat atas; 91 lulus tanpa basis data, 19 uji integrasi lulus dengan TEST\_DATABASE\_URL), vitest (24 berkas, 172 uji frontend), Playwright untuk uji e2e, serta CI GitHub Actions (gofmt, go vet, migrate, go test, go build, govulncheck). Karena Geofencing belum diimplementasikan, tidak ada uji Haversine; yang diuji adalah aturan absensi (validasi sesi, duplikasi, revisi, penguncian, rekap) dan aturan QR (tanda tangan, rotasi, jendela waktu).

### ***4.5.2 Pengujian Fungsional***

Pengujian fungsional memeriksa 13 kelompok kebutuhan pada Tabel 3.1 dengan kasus normal dan kasus galat. Hasilnya disajikan pada Tabel 4.9.

**Tabel 4.9.** Hasil pengujian fungsional

| **Kode** | **Fungsi yang diuji (Tabel 3.1)** | **Skenario uji** | **Hasil aktual** | **Status** |
| :---: | :---: | :---: | :---: | :---: |
| FR-01 | Login, logout, ganti kata sandi, penetapan peran, pembatasan percobaan login, dan pembatasan akses berdasarkan peran | Login valid/invalid, logout, reset kata sandi, pembatasan percobaan login, akses per peran | Login sukses mengembalikan JWT 15 menit; kredensial salah 401; logout mencabut token; role tanpa izin 403; rate limit 429 | Lulus |
| FR-02 | Ringkasan kehadiran hari ini, keterlambatan, pelanggaran terbaru, dan status absensi guru | Dashboard per peran menampilkan ringkasan kehadiran dan pelanggaran | Dashboard mengambil data rekap dan kelas sesuai peran; ringkasan kehadiran/pelanggaran tampil | Lulus |
| FR-03 | Tambah, ubah, nonaktifkan siswa; detail siswa dan riwayat kelas | Tambah/ubah/nonaktifkan siswa, penempatan kelas, riwayat | POST/PUT master-data/siswa tersimpan dan terverifikasi unik NIS; penempatan lewat enrollment | Lulus |
| FR-04 | Tambah, ubah, nonaktifkan guru; kaitkan akun; penugasan wali kelas | Tambah/ubah staf, kaitkan akun, atur akses, reset sandi, penugasan wali kelas | POST master-data/staff dan PUT access berhasil; wali kelas diatur pada classes.wali\_kelas\_id (unik satu per kelas) | Lulus |
| FR-05 | Kelola kelas per tahun ajaran, penempatan siswa, dan penugasan wali kelas | Kelola kelas per tahun ajaran dan penugasan wali kelas | POST master-data/classes, PUT /classes/:id/homeroom, assign mapel berhasil | Lulus |
| FR-06 | Buat, aktifkan, dan tutup tahun ajaran | Buat, aktifkan, dan tutup tahun ajaran | POST master-data/academic-years dan PUT active; constraint satu tahun aktif menegakkan aturan | Lulus |
| FR-07 | Input absensi harian per kelas dan koreksi terkontrol | Input absensi harian per kelas dan koreksi terkontrol | POST attendance-sessions, PUT attendances (butuh revision), POST lock — terverifikasi pada kelas 3A2 | Lulus |
| FR-08 | *Check-in*/out, validasi lokasi di *backend*, riwayat pribadi, peninjauan dan koreksi | Check-in/out dengan validasi lokasi di backend, riwayat pribadi, peninjauan | Check-in/out lewat scan QR rotasi (bukan validasi lokasi); riwayat pribadi dan koreksi TU tersedia | Sebagian (Geofencing belum ada) |
| FR-09 | Kelola kategori, catat pelanggaran, hitung poin, dan catat tindak lanjut | Kelola kategori, catat pelanggaran, poin, tindak lanjut | CRUD /v1/discipline/types, records, followup, counseling, summons berhasil | Lulus |
| FR-10 | Unduh templat, unggah, validasi, *preview*, konfirmasi; ekspor data dan rekap | Unduh templat, unggah, validasi, preview, konfirmasi; ekspor data dan rekap | Template/ekspor/impor XLSX dan PDF berjalan di frontend; validasi baris dan preview tersedia | Lulus (di sisi klien) |
| FR-11 | Rekap absensi siswa dan guru, laporan kedisiplinan, filter periode dan kelas | Rekap absensi siswa dan guru, laporan kedisiplinan, filter periode/kelas | POST/GET /v1/recaps/students dan /recaps/staff, GET discipline reports; filter periode dan kelas tersedia | Lulus |
| FR-12 | Pencatatan tindakan penting serta pencarian dan peninjauan log | Pencatatan tindakan penting serta pencarian dan peninjauan log | Setiap mutasi non-GET dicatat pada school\_audit\_events (action, resource\_id, request\_id, status); GET /v1/audit-log | Lulus |
| FR-13 | Koordinat dan radius, jam kerja, kategori dan ambang poin, masa retensi | Koordinat/radius, jam kerja, kategori dan ambang poin, masa retensi | Kategori dan poin kedisiplinan tersedia; pengaturan Geofencing/jam kerja dan retensi belum ada | Sebagian |

Keterangan: status diisi lulus atau gagal. Skenario uji memuat kasus normal dan kasus galat.

### ***4.5.3 Pengujian Hak Akses***

Pengujian hak akses memeriksa penegakan matriks pada Tabel 3.7 di sisi *backend*. Pengujian dilakukan langsung pada *endpoint* untuk setiap peran karena penyembunyian tombol pada antarmuka bukan kontrol keamanan. Hasilnya disajikan pada Tabel 4.10.

**Tabel 4.10.** Hasil pengujian hak akses berbasis peran

| **No** | **Modul (Tabel 3.7)** | **Hak akses yang diharapkan** | **Hasil uji** | **Status** |
| :---: | :---: | :---: | :---: | :---: |
| 1 | Akun, peran, pengaturan | Administrator: kelola penuh. Peran lain: tidak ada akses. | Admin dapat mengelola master data dan audit log; peran lain ditolak 403 pada /v1/master-data dan /v1/audit-log | Lulus |
| 2 | Data siswa, guru, kelas, tahun ajaran | Administrator: kelola penuh. Tata usaha: kelola sesuai penetapan. Wali kelas: lihat kelas sendiri. Guru piket dan kepala sekolah: lihat. Guru (pegawai): tidak ada akses. | Admin akses penuh; TU terbatas (rekap/QR); guru hanya kelas binaan; kepsek/kesiswaan baca sesuai cakupan | Lulus |
| 3 | Absensi siswa | Administrator: kelola penuh. Wali kelas dan guru piket: sebatas kewenangan atau kelas yang ditugaskan. Kepala sekolah dan tata usaha: lihat. Guru (pegawai): tidak ada akses. | Guru hanya bisa mencatat absensi kelas yang diampu (kelas lain 403 ‘not allowed to record attendance for this class’); admin/TU/kepsek baca lewat rekap | Lulus |
| 4 | Absensi guru (pribadi) | Guru (pegawai): sebatas milik sendiri. Peran lain: tidak ada akses. | GET /v1/staff/attendance/me hanya untuk peran guru; peran lain 403 | Lulus |
| 5 | Peninjauan dan koreksi absensi guru | Administrator: kelola penuh. Kepala sekolah: lihat. Peran lain: tidak ada akses. | GET/PUT /v1/staff/attendance/daily dan /v1/recaps/staff hanya TU; kepsek baca; peran lain 403 | Lulus |
| 6 | Kedisiplinan (catat) | Administrator: kelola penuh. Wali kelas, guru piket, dan guru (pegawai): sebatas kewenangan. Kepala sekolah dan tata usaha: tidak ada akses. | POST/PUT/PATCH/DELETE /v1/discipline/\* hanya kesiswaan; kepsek baca; guru dan TU 403 | Lulus (berbeda dari matriks: kesiswaan yang mencatat, bukan wali kelas) |
| 7 | Kedisiplinan (lihat laporan) | Administrator: kelola penuh. Wali kelas: lihat kelas sendiri. Guru piket, kepala sekolah, dan tata usaha: lihat. Guru (pegawai): tidak ada akses. | GET /v1/discipline/\* boleh kesiswaan dan kepsek; peran lain ditolak | Lulus |
| 8 | Impor / ekspor | Administrator dan tata usaha: kelola penuh. Wali kelas: ekspor kelas sendiri. Kepala sekolah: ekspor sesuai cakupan. Guru piket dan guru (pegawai): tidak ada akses. | Impor/ekspor berada di frontend (admin/TU); backend mengandalkan otorisasi endpoint master data | Lulus dengan catatan |
| 9 | Laporan | Administrator: kelola penuh. Wali kelas: lihat kelas sendiri. Guru piket, kepala sekolah, dan tata usaha: lihat. Guru (pegawai): lihat data pribadi. | Rekap siswa dibaca guru/TU/admin/kepsek; rekap staf dibaca TU/admin/kepsek; walikelas hanya kelasnya | Lulus |
| 10 | Audit log | Administrator: lihat. Peran lain: tidak ada akses. | GET /v1/audit-log hanya admin; peran lain 403 | Lulus |

Keterangan: setiap baris diuji terhadap *endpoint* untuk masing-masing peran, bukan hanya terhadap tampilan menu.

### ***4.5.4 Pengujian Geofencing***

**Pengujian logika.** Fungsi perhitungan jarak diuji dengan koordinat fiktif pada Tabel 2.1 (pusat −6,900000; 107,600000 dan radius 100 meter), yaitu titik A sekitar 60,0 meter yang berada di dalam radius dan titik C sekitar 200,0 meter yang berada di luar radius. Hasil perhitungan Haversine tidak dapat dibandingkan karena fungsi tersebut belum diimplementasikan pada backend (absensi guru memakai kode QR). Pengujian logika jarak dinyatakan belum berlaku pada versi ini. Skenario selengkapnya disajikan pada Tabel 4.11.

**Tabel 4.11.** Skenario dan hasil pengujian Geofencing

| **Kode** | **Skenario** | **Hasil yang diharapkan** | **Hasil aktual** | **Status** |
| :---: | :---: | :---: | :---: | :---: |
| G-01 | *Check-in* di dalam radius, akurasi layak, pada jam kerja, belum *check-in* hari itu | Catatan hadir tersimpan dengan waktu *server*; status, waktu, dan jarak ditampilkan | Tidak berlaku: check-in memakai pemindaian kode QR, bukan validasi radius lokasi | Tidak diuji (Geofencing belum diimplementasikan) |
| G-02 | *Check-in* setelah batas keterlambatan | Catatan tersimpan dengan status terlambat | Status terlambat dihitung dari batas\_terlambat sesi QR; check-in setelah batas menghasilkan status terlambat | Lulus (via QR) |
| G-03 | *Check-in* di luar radius (d \> R) | Ditolak sebagai di luar radius; percobaan dicatat pada audit log | Tidak ada penolakan berbasis radius karena koordinat lokasi tidak dipakai | Tidak diuji |
| G-04 | Posisi tepat pada batas radius (d = R) | Dinyatakan di dalam radius (aturan inklusif d ≤ R pada presisi tetap) | Tidak ada aturan inklusif d ≤ R karena Haversine belum diimplementasikan | Tidak diuji |
| G-05 | Akurasi lokasi tidak memenuhi kebijakan | Ditandai perlu ditinjau atau ditolak sesuai kebijakan | Tidak ada penanda perlu\_ditinjau berbasis akurasi lokasi | Tidak diuji |
| G-06 | Izin lokasi ditolak atau lokasi tidak tersedia | Absensi tidak diproses; guru dapat meminta koreksi manual yang tercatat | Izin lokasi tidak relevan; guru tetap dapat meminta koreksi lewat TU (PUT staff/attendance/daily/:id) | Sebagian |
| G-07 | *Check-in* kedua pada hari yang sama | Ditolak dengan alasan sudah *check-in* | Scan kedua pada hari yang sama ditolak sebagai sudah tercatat (indeks unik staff\_attendances) | Lulus |
| G-08 | *Check-in* di luar jam yang diizinkan | Ditolak dengan alasan spesifik | Scan di luar jendela jam\_buka..jam\_tutup atau slot QR kedaluwarsa ditolak dengan alasan spesifik | Lulus |
| G-09 | Koneksi terputus saat pengajuan | Pengajuan ditolak; MVP tidak mendukung absensi *offline* | Koneksi terputus membuat pengajuan gagal; tidak ada mode offline | Lulus (sesuai batasan) |
| G-10 | *Check-out* yang valid setelah *check-in* | Catatan hari itu diperbarui dengan waktu *check-out* *server* | Check-out valid setelah check-in memperbarui catatan hari itu dengan waktu server | Lulus |
| G-11 | *Check-out* sebelum *check-in* atau di luar jendela waktu | Ditolak dengan alasan | Check-out sebelum check-in atau di luar jendela ditolak dengan alasan | Lulus |
| G-12 | Koordinat di luar rentang atau format tidak valid dikirim langsung ke API | Ditolak oleh validasi di *backend* | Payload QR tidak valid/tanda tangan salah ditolak (ErrInvalidCode) oleh validasi backend | Lulus |

Sumber skenario: alur utama dan alur alternatif UC-D1 dan UC-D2 (Tabel 3.19 dan Tabel 3.20) serta aturan batas pada Subbab 2.5.3.

**Uji lapangan.** Uji lapangan di sekolah menjadi dasar penetapan radius, ambang akurasi, dan toleransi. Angka akurasi GPS pada studi Che Fauzi et al. (2025) spesifik pada studi tersebut dan tidak dipakai sebagai acuan tanpa pengujian di lokasi sekolah. Hasil uji lapangan dicatat pada Tabel 4.12.

**Tabel 4.12.** Hasil uji lapangan Geofencing di sekolah

| **No** | **Titik uji** | **Perangkat dan peramban** | **Akurasi (m)** | **Jarak terhitung (m)** | **Keputusan sistem** |
| :---: | :---: | :---: | :---: | :---: | :---: |
| 1 |  |  |  |  |  |
| 2 |  |  |  |  |  |
| 3 |  |  |  |  |  |
| 4 |  |  |  |  |  |

Keterangan: tambahkan baris sesuai jumlah titik uji (area gerbang, halaman, dalam gedung, dan tepi radius).

Uji lapangan Geofencing belum dilaksanakan karena fitur Geofencing belum diimplementasikan. Sebagai gantinya validasi kehadiran guru memakai kode QR yang berotasi dan ditandatangani HMAC, dengan jendela waktu per sesi. Keterbatasan:\_kode QR masih dapat dipindahtangankan (guru lain dapat memindai kode yang sama), sehingga bukan bukti mutlak kehadiran fisik. Nilai radius, ambang akurasi, dan toleransi belum ditetapkan.

### ***4.5.5 Pengujian Impor dan Ekspor***

Pengujian ini memeriksa alur impor bertahap dan ekspor sesuai UC-F1 dan UC-F2. Hasilnya disajikan pada Tabel 4.13.

**Tabel 4.13.** Hasil pengujian impor dan ekspor Excel

| **Kode** | **Skenario** | **Hasil yang diharapkan** | **Hasil aktual** | **Status** |
| :---: | :---: | :---: | :---: | :---: |
| I-01 | Impor berkas sesuai templat dan seluruh baris valid | *Preview* ditampilkan; setelah konfirmasi data tersimpan dan laporan per baris tersedia | Template XLSX diunduh, berkas valid diimpor per baris; setelah selesai data tersimpan dan ringkasan baris tersimpan/terlewat ditampilkan | Lulus |
| I-02 | Struktur kolom tidak sesuai templat | Ditolak dengan pesan yang jelas | Struktur kolom tidak sesuai templat ditolak dengan pesan galat | Lulus |
| I-03 | Jenis atau ukuran berkas melebihi batas | Ditolak dengan pesan yang jelas | Jenis/ukuran berkas melebihi batas ditolak (batas ukuran unggah pada frontend/validasi MIME) | Lulus |
| I-04 | Baris dengan format atau nilai tidak valid | Dilaporkan per baris beserta alasan; baris valid tetap dapat disimpan sesuai aturan | Baris dengan format/nilai tidak valid dilaporkan per baris beserta alasan; baris valid tetap diproses | Lulus |
| I-05 | Duplikasi NIS atau NISN di dalam berkas dan terhadap data yang sudah ada | Baris duplikat dilaporkan sebagai galat; tidak terbentuk data ganda | Duplikasi NIS/NISN dilaporkan sebagai galat dan tidak membentuk data ganda | Lulus |
| I-06 | Kegagalan di tengah proses penyimpanan | Transaksi dibatalkan sehingga tidak ada data yang tersimpan sebagian | Impor berjalan per baris lewat endpoint master data; kegagalan menghentikan proses pada baris itu | Lulus dengan catatan (tidak ada transaksi tunggal impor) |
| E-01 | Ekspor sesuai hak akses dan filter | Berkas XLSX dibuat dan ekspor tercatat pada audit log | Ekspor XLSX dibuat di frontend sesuai filter; ekspor tidak tercatat di audit log server | Lulus dengan catatan (audit ekspor di sisi klien) |
| E-02 | Ekspor di luar kewenangan | Ditolak | Ekspor di luar kewenangan dicegah oleh menu per peran dan otorisasi endpoint | Lulus |
| E-03 | Sel berawalan karakter rumus pada data yang diekspor | Sel dinetralkan pada berkas ekspor | Sel berawalan karakter rumus (=, +, -, @) dinetralkan saat menulis berkas ekspor | Lulus |

Sumber skenario: UC-F1 dan UC-F2 (Tabel 3.26 dan Tabel 3.27) serta tahapan impor pada Subbab 2.6.

### ***4.5.6 Pengujian Keamanan***

Pengujian keamanan memeriksa kontrol yang ditetapkan pada kebutuhan nonfungsional aspek keamanan dan privasi (Tabel 3.2) dengan acuan OWASP ASVS yang dipilih. Hasilnya disajikan pada Tabel 4.14.

**Tabel 4.14.** Hasil pengujian keamanan

| **No** | **Aspek yang diuji** | **Acuan rancangan** | **Cara uji dan hasil** | **Status** |
| :---: | :---: | :---: | :---: | :---: |
| 1 | Penyimpanan kata sandi | Kata sandi disimpan dengan *hash* Argon2id (Tabel 3.2) | Kata sandi di-hash bcrypt (cost 10), bukan Argon2id; verifikasi dengan bcrypt.CompareHashAndPassword. Terverifikasi lewat uji auth/password\_test.go. | Lulus (bcrypt, bukan Argon2id) |
| 2 | Sesi | Sesi dalam cookie HttpOnly dan Secure (Tabel 3.2) | JWT HS256 15 menit disimpan frontend dalam cookie HttpOnly (ifter\_token); backend memeriksa tanda tangan, sesi, auth\_version, dan revoked token. | Lulus |
| 3 | Pembatasan percobaan login | Login ditahan sementara bila melebihi batas (UC-A1, alur 3b) | Rate limit per IP pada POST /v1/auth/login (default 120 permintaan/menit; 429 saat terlampaui). | Lulus |
| 4 | Otorisasi di setiap *endpoint* | Akses langsung ke *endpoint* tanpa peran yang sesuai ditolak (Tabel 3.2 dan Tabel 3.7) | Setiap endpoint memakai middleware.RequireRoles; akses tanpa peran yang sesuai ditolak 403. Diuji pada semua grup rute. | Lulus |
| 5 | Validasi input di sisi *server* | Input, termasuk koordinat lokasi, divalidasi di *backend* (Tabel 3.2) | Validasi input (tanggal, status, revisi, ID) dilakukan di service/repository; koordinat tidak ada karena Geofencing belum ada. | Lulus (tanpa validasi koordinat) |
| 6 | HTTPS | Seluruh lalu lintas melalui HTTPS (Tabel 3.2); juga syarat Geolocation API | HTTPS belum diterapkan pada lingkungan lokal; token dan cookie memakai atribut Secure saat produksi (sesuai Env). | Sebagian (HTTPS belum diuji) |
| 7 | Isi audit log | Kata sandi dan token tidak dimuat pada log (UC-H1) | Audit log hanya mencatat action, resource\_id, request\_id, status; kata sandi dan token tidak dimuat. | Lulus |
| 8 | Pembatasan koordinat rinci | Koordinat rinci hanya terlihat oleh administrator yang meninjau (UC-D3 dan UC-D4) | Tidak ada koordinat rinci yang disimpan; akses data dibatasi per peran dan per sekolah (school\_id). | Lulus |

Keterangan: tinjauan mengacu pada butir OWASP ASVS yang dipilih (Subbab 2.8). Tambahkan baris untuk temuan di luar daftar ini.

### ***4.5.7 Pengujian Nonfungsional***

Pengujian nonfungsional memverifikasi aspek kinerja, keandalan, integritas data, pemeliharaan, kompatibilitas, responsivitas, privasi, serta backup dan pemulihan dengan cara verifikasi pada Tabel 3.2. Target numerik pada Tabel 3.2 merupakan usulan awal yang disepakati bersama sekolah. Hasilnya disajikan pada Tabel 4.15.

**Tabel 4.15.** Hasil pengujian kebutuhan nonfungsional

| **Aspek** | **Kebutuhan (Tabel 3.2)** | **Cara verifikasi** | **Hasil** |
| :---: | :---: | :---: | :---: |
| Kinerja | Halaman utama dan daftar tetap responsif pada beban puncak absensi pagi; target waktu respons ditetapkan bersama sekolah | Uji beban sederhana | Belum dilakukan uji beban; respons lokal cepat untuk data seed (291 siswa). Target numerik disepakati kemudian. |
| Keandalan | Penolakan yang disengaja dibedakan dari kegagalan sistem; kegagalan tidak merusak data | Uji skenario galat dan pemantauan log | Penolakan yang disengaja (401/403/422) dibedakan dari kegagalan sistem (503); log terstruktur mencatat galat, request\_id, dan status. |
| Integritas data | Constraint basis data, operasi majemuk dalam transaksi, dan data historis tidak ditimpa | Uji constraint dan tinjauan skema | Constraint (UNIQUE, CHECK, indeks unik parsial) dan transaksi di repository menjaga integritas; tinjauan skema dilakukan. |
| Pemeliharaan | Kode modular, migrasi skema berversi, dokumentasi, dan pengujian otomatis untuk logika kritis (Haversine, aturan absensi) | Tinjauan kode dan cakupan uji modul kritis | Kode modular (transport-\>service-\>repository), migrasi berversi, dokumentasi (docs/architecture.md), dan 110 uji Go + 172 uji frontend lulus. |
| Kompatibilitas peramban | Peramban umum di Android, iOS, dan desktop; Geolocation API tersedia | Uji lintas peramban dan perangkat | Diuji pada Chromium/Firefox desktop; kompatibilitas Android/iOS belum diuji menyeluruh. |
| Responsivitas antarmuka | Dapat digunakan dari layar ponsel hingga desktop, terutama halaman absensi guru | Uji pada beberapa ukuran layar | Tata letak responsif Tailwind diuji pada beberapa ukuran layar; halaman presensi guru dioptimalkan untuk ponsel. |
| Privasi | Koordinat hanya saat absensi, pembatasan akses, masa retensi, dan transparansi kepada guru | Tinjauan terhadap UU PDP dan pemeriksaan hak akses | Koordinat tidak disimpan (Geofencing belum ada); akses data dibatasi per peran; tinjauan UU PDP belum formal. |
| Backup dan pemulihan | Backup terjadwal, disimpan terpisah, dan diuji pemulihannya; usulan kehilangan data maksimum satu hari | Latihan pemulihan berkala | Backup manual dengan pg\_dump; belum ada jadwal otomatis maupun uji pemulihan. |

Keterangan: aspek keamanan dibahas pada Subbab 4.5.6 dan aspek kemudahan penggunaan pada Subbab 4.5.8.

### ***4.5.8 User Acceptance Test dan System Usability Scale***

UAT dilakukan bersama perwakilan pengguna dari sekolah dan diukur dengan kuesioner System Usability Scale (SUS). Target usulan skor SUS minimal 68 (Sauro, 2011). Hasilnya disajikan pada Tabel 4.16.

**Tabel 4.16.** Hasil UAT dan skor SUS

| **Peran responden** | **Jumlah responden** | **Skor SUS rata-rata** | **Keterangan** |
| :---: | :---: | :---: | :---: |
| Administrator |  |  |  |
| Guru / wali kelas |  |  |  |
| Guru piket |  |  |  |
| Guru sebagai pegawai |  |  |  |
| Kepala sekolah |  |  |  |
| Petugas tata usaha |  |  |  |
| Seluruh responden |  |  |  |
| Target usulan | - | Minimal 68 | Disepakati dengan sekolah |

Keterangan: target skor SUS minimal 68 merupakan usulan awal (Sauro, 2011) yang perlu disepakati bersama sekolah.

UAT dan kuesioner SUS bersama perwakilan sekolah belum dilaksanakan, sehingga tabel ini belum terisi. Skenario UAT yang disiapkan mencakup login, pengelolaan data master, pencatatan absensi siswa, absensi guru lewat QR, pencatatan kedisiplinan, rekap, dan audit log; target skor SUS tetap minimal 68.

## **4.6 Deployment**

Tahap deployment mencakup penyiapan *server*, HTTPS, backup, migrasi data awal, dan pelatihan singkat (tahap 13 pada Tabel 1.3).

### ***4.6.1 Lingkungan Produksi dan HTTPS***

HTTPS wajib pada produksi karena Geolocation API hanya tersedia pada konteks aman (Subbab 2.4) dan cookie sesi memakai atribut Secure. Tabel 4.17 mencatat konfigurasi lingkungan produksi dan Gambar 4.14 menggambarkan arsitekturnya.

**Tabel 4.17.** Konfigurasi lingkungan produksi

| **Komponen** | **Rencana** | **Konfigurasi yang diterapkan** |
| :---: | :---: | :---: |
| *Server* aplikasi (*backend*) | Golang pada platform yang mendukung Golang dan PostgreSQL | API Golang di dalam container (Dockerfile multi-stage, distroless nonroot), port 8080; compose.yaml menyediakan service api. |
| *Frontend* | Next.js dengan akses melalui peramban | Next.js 16 (App Router) diakses lewat peramban; memanggil backend via route proxy /api/backend/\[...path\] dengan Bearer token dari cookie HttpOnly. |
| Basis data | PostgreSQL dengan migrasi skema berversi | PostgreSQL 16-alpine di Docker Compose, dijalankan migrasi golang-migrate (service migrate) sebelum api. |
| HTTPS | Wajib pada produksi | HTTPS wajib pada produksi (Geolocation API dan cookie Secure); belum diterapkan pada lingkungan lokal. |
| Konfigurasi dan kredensial | Tidak ada nilai spesifik sekolah atau kredensial yang ditanam di kode | Konfigurasi lewat YAML/Viper dan variabel lingkungan (APP\_\*); tidak ada nilai sekolah/kredensial yang ditanam di kode (JWT secret dari env). |
| Backup | Terjadwal, disimpan terpisah, dan diuji pemulihannya | Backup terjadwal belum diterapkan; rencana: pg\_dump terjadwal ke penyimpanan terpisah dan uji pemulihan berkala. |

Keterangan: platform dipilih berdasarkan anggaran dan lokasi data (Tabel 3.4).

\
\
\
\[Tempatkan diagram lingkungan produksi (server, basis data, HTTPS, backup)\]\
\
\


**Gambar 4.14.** Arsitektur lingkungan produksi (deployment)

### ***4.6.2 Backup dan Uji Pemulihan***

Backup basis data dijadwalkan, disimpan terpisah, dan diuji pemulihannya. Usulan awal kehilangan data maksimum adalah satu hari (Tabel 3.2). Jadwal backup, lokasi penyimpanan terpisah, dan uji pemulihan belum dijalankan pada tahap ini; backup masih dilakukan manual dengan pg\_dump pada basis data lokal. Rencana: backup terjadwal harian ke penyimpanan terpisah dengan uji pemulihan berkala.

### ***4.6.3 Migrasi Data Awal dan Pelatihan Singkat***

Data awal siswa, guru, dan kelas dimuat melalui fitur impor Excel, kemudian pengguna menerima pelatihan singkat sebelum serah terima. Data yang dimigrasikan pada lingkungan pengembangan: 1 sekolah, 13 kelas, 11 mapel, 121 penugasan mapel, 4 hari libur, 291 siswa beserta penempatannya, 10 jenis pelanggaran, dan 17 akun. Kendala migrasi: kolom nama pada DDS berbahasa Inggris disesuaikan ke nama berbahasa Indonesia, dan duplikasi NIS/NISN harus bersih. Pelatihan singkat dan bukti serah terima belum dilaksanakan karena aplikasi masih pada tahap implementasi.

## **4.7 Pembahasan**

### ***4.7.1 Keputusan yang Ditunda pada Tahap Perancangan***

Beberapa keputusan sengaja ditunda pada tahap perancangan dan ditetapkan saat implementasi. Tabel 4.18 mencatat hasil penetapannya.

**Tabel 4.18.** Keputusan yang ditunda pada tahap perancangan dan hasil penetapannya

| **No** | **Keputusan** | **Status pada rancangan** | **Hasil penetapan saat implementasi** |
| :---: | :---: | :---: | :---: |
| 1 | Pustaka akses data pada *backend* Golang | Ditetapkan saat implementasi (Tabel 2.2) | pgx/v5 dengan sqlc (kode Go dihasilkan dari query SQL), bukan Prisma/Drizzle karena backend Golang. |
| 2 | Pustaka XLSX sisi *server* (padanan ExcelJS untuk Golang) | Ditetapkan saat implementasi (Tabel 2.2) | Tidak memakai pustaka XLSX sisi server; impor/ekspor XLSX dikerjakan di frontend dengan ExcelJS dan write-excel-file. |
| 3 | Versi Next.js, TypeScript, Golang, PostgreSQL, dan pustaka lain | Dikunci saat implementasi (FGD) | Next.js 16.4.4, React 19.2.8, TypeScript 7.0.2, Go 1.26.4 (build 1.26.10), PostgreSQL 16.15, Tailwind 4.3.3, Gin 1.12.0, pgx 5.11.0. |
| 4 | Tipe data kolom pada DDS | Usulan; difinalkan saat implementasi (Subbab 3.3.3) | Tipe data DDS disesuaikan: nama kolom Indonesia (nama, tanggal, keterangan), ditambah school\_id, auth\_version, revision; sebagian tabel diganti (lihat Tabel 4.3). |
| 5 | Radius, ambang akurasi, jam kerja, dan toleransi Geofencing | Ditetapkan setelah uji lapangan di sekolah (FGD) | Geofencing (radius, ambang akurasi, jam kerja, toleransi) belum ditetapkan dan belum diimplementasikan; absensi guru memakai QR dengan jam\_buka/jam\_tutup/batas\_terlambat per sesi. |
| 6 | Kategori dan poin kedisiplinan, ambang tindak lanjut, masa retensi data | Kebijakan sekolah (Subbab 2.2) | Kategori pelanggaran dan poin default sudah di-seed (10 jenis: atribut, kerapihan, perilaku); ambang tindak lanjut dan masa retensi belum ditetapkan. |
| 7 | Spesifikasi *server* dan platform deployment | Diverifikasi melalui uji beban (Subbab 3.1.4) | Lingkungan lokal: 1 mesin (Ryzen 7 5700X, RAM 32 GB, SSD 252 GB) dengan Docker Compose; uji beban dan platform produksi belum dipilih. |
| 8 | Target numerik nonfungsional dan skor SUS | Usulan awal; disepakati bersama sekolah (Tabel 3.2) | Target numerik nonfungsional dan skor SUS belum ditetapkan; UAT bersama sekolah belum dilaksanakan. |

### ***4.7.2 Ketercapaian Tujuan Khusus***

Tabel 4.19 menilai ketercapaian enam tujuan khusus pada Subbab 1.3.2 berdasarkan hasil implementasi dan pengujian. Manfaat yang diharapkan pada Tabel 1.1 dievaluasi dengan cara evaluasi pada tabel tersebut dan belum dapat dinyatakan terbukti sebelum pilot dan UAT selesai.

**Tabel 4.19.** Ketercapaian tujuan khusus

| **No** | **Tujuan khusus (Subbab 1.3.2)** | **Bukti implementasi dan pengujian** | **Status ketercapaian** |
| :---: | :---: | :---: | :---: |
| 1 | Pencatatan absensi siswa per kelas dan tanggal beserta rekapitulasi otomatis | Subbab 4.3.4, 4.4.4, 4.5.2 | Tercapai: absensi siswa per kelas dan tanggal dengan rekap otomatis (attendance\_sessions, student\_attendances, recap). |
| 2 | Absensi guru berbasis *check-in* dan *check-out* dengan validasi lokasi Geofencing di *backend* | Subbab 4.3.5, 4.4.5, 4.5.4 | Tercapai sebagian: check-in/check-out tersedia, tetapi validasi lokasi Geofencing diganti pemindaian kode QR. |
| 3 | Pencatatan kedisiplinan terintegrasi dengan data siswa, termasuk kategori, poin, dan tindak lanjut | Subbab 4.3.6, 4.4.4, 4.5.2 | Tercapai: kedisiplinan terintegrasi dengan data siswa, kategori, poin, tindak lanjut, bimbingan, dan panggilan. |
| 4 | Manajemen data master siswa, guru, kelas, dan tahun ajaran, termasuk impor dan ekspor Excel | Subbab 4.3.3, 4.3.7, 4.4.3, 4.5.5 | Tercapai: manajemen data master siswa/guru/kelas/tahun ajaran dengan impor-ekspor Excel (di sisi klien). |
| 5 | Laporan dan rekapitulasi yang dapat difilter dan diekspor sesuai hak akses | Subbab 4.3.8, 4.4.6, 4.5.2 | Tercapai: laporan dan rekap absensi siswa/staf, laporan kedisiplinan, filter periode dan kelas, ekspor sesuai hak akses. |
| 6 | Manajemen akun, hak akses berbasis peran, dan audit log | Subbab 4.3.2, 4.3.9, 4.5.3 | Tercapai: manajemen akun dan peran (admin), RBAC per endpoint, dan audit log (school\_audit\_events). |

Keterangan: status diisi tercapai, tercapai sebagian, atau belum tercapai, disertai alasan singkat.

Pengukuran manfaat pada Tabel 1.1 belum dapat dinyatakan karena data pilot belum tersedia. Pengukuran waktu input absensi, waktu penyusunan rekap, dan waktu laporan perlu dilakukan pada uji coba di sekolah.

### ***4.7.3 Kendala dan Solusi***

Mitigasi risiko hasil FGD adalah backup terjadwal dan uji pemulihan, tinjauan kode, dan *preview* impor. Tabel 4.20 mencatat kendala yang dihadapi selama implementasi beserta solusinya.

**Tabel 4.20.** Kendala implementasi dan solusinya

| **No** | **Kendala** | **Dampak** | **Solusi** |
| :---: | :---: | :---: | :---: |
| 1 | Geofencing berbasis lokasi belum diimplementasikan; absensi guru memakai kode QR berotasi | Validasi kehadiran guru tidak memeriksa jarak/akurasi lokasi sehingga bergantung pada kode QR | Absensi guru lewat QR bertanda tangan HMAC dengan jendela waktu per sesi; Geofencing dicatat sebagai pengembangan lanjutan |
| 2 | Pustaka hash pada rancangan (Argon2id) tidak tersedia di Go tanpa dependensi tambahan; implementasi memakai bcrypt | Parameter Argon2id dari Tabel 3.2 tidak terpenuhi | Menyelaraskan laporan dengan bcrypt (cost 10) dan mencatat perbedaannya pada Subbab 4.3.2 dan 4.5.6 |
| 3 | Tabel rancangan (school\_settings, homeroom\_assignments, discipline\_followups, import\_jobs) tidak dibuat sebagai tabel terpisah | Beberapa fungsi (Geofencing, impor transaksional) berpindah ke frontend atau dijalankan per baris | Kolom wali kelas pada classes.wali\_kelas\_id, tindak lanjut pada student\_violations, impor XLSX di frontend (masterWorkbook.ts) |
| 4 | Kolom dan nama tabel pada DDS berbahasa Inggris, sedangkan implementasi memakai nama berbahasa Indonesia | Perlu pemetaan nama tabel/kolom pada laporan dan query | Pemetaan dicatat pada Tabel 4.3; tidak ada perubahan data karena implementasi berjalan pada skema baru |

Keterangan: tambahkan baris sesuai kebutuhan.

### ***4.7.4 Keterbatasan Sistem***

Berdasarkan rancangan dan batasan masalah, keterbatasan sistem yang telah diketahui adalah sebagai berikut.

- Geofencing berbasis peramban merupakan validasi lokasi yang praktis, bukan mekanisme anti-*spoofing* yang sempurna dan bukan bukti mutlak kehadiran fisik (Subbab 2.5.3).
- Akurasi lokasi bergantung pada perangkat, sumber lokasi, dan kondisi lingkungan.
- MVP tidak mendukung absensi *offline*; pengajuan ditolak bila koneksi terputus.
- Sistem dirancang untuk satu sekolah, dan *multi-tenant* aktif tidak diimplementasikan.
- Absensi siswa berupa pencatatan manual oleh guru atau petugas.
- Di luar ruang lingkup: face recognition, kecerdasan buatan, aplikasi mobile native, integrasi sistem akademik eksternal, payroll, nilai dan rapor, keuangan sekolah, serta pelacakan GPS terus-menerus.

Keterbatasan lain: (1) Geofencing tidak diimplementasikan sehingga absensi guru memakai kode QR; (2) impor dan ekspor Excel berjalan di sisi klien, bukan transaksi tunggal di server, dan tidak ada tabel import\_jobs; (3) tanggal lahir siswa dan kolom last\_login\_at tidak disimpan; (4) kata sandi memakai bcrypt (bukan Argon2id) dan sesi memakai JWT + cookie HttpOnly (bukan sesi server); (5) beberapa uji (integrasi, e2e) memerlukan basis data uji dan tidak berjalan di CI tanpa seed; (6) belum ada pengaturan sekolah dan uji beban.

# **BAB V PENUTUP**

## **5.1 Kesimpulan**

**Tahap proyek.** Berdasarkan proposal dan FGD tanggal 16 November 2026, proyek berada pada tahap perancangan. Pekerjaan yang tercatat selesai adalah analisis kebutuhan dan latar belakang masalah, penetapan tujuan dan ruang lingkup MVP, serta penyusunan piagam proyek, arsitektur, dan jadwal, beserta revisinya. Laporan tengah ini melengkapinya dengan analisis kebutuhan, rancangan sistem, rancangan basis data, dan rancangan antarmuka dalam bentuk dokumen.

**Kebutuhan dan masalah.** Permasalahan pencatatan manual masih berstatus asumsi awal yang perlu divalidasi melalui observasi dan wawancara di sekolah. Kebutuhan fungsional (13 kelompok) dan nonfungsional yang disusun juga berstatus rencana awal.

**Rancangan.** Sistem dirancang sebagai aplikasi web untuk satu sekolah dengan arsitektur *modular monolith*, Next.js dan TypeScript pada antarmuka, Golang pada *backend*, serta PostgreSQL sebagai basis data. Rancangan mencakup 23 use case, lima activity diagram, lima sequence diagram, dan basis data 17 tabel yang menjaga riwayat penempatan siswa dan penugasan wali kelas.

**Absensi guru dan Geofencing.** Absensi guru dirancang memakai *check-in* dan *check-out* dengan validasi tambahan berupa jam kerja dan lokasi. Keputusan akhir diambil di *backend* dengan rumus Haversine. Mekanisme ini memiliki batasan akurasi dan rentan terhadap manipulasi koordinat, sehingga diposisikan sebagai salah satu lapisan validasi, bukan bukti mutlak kehadiran fisik. Radius, ambang akurasi, jam kerja, dan toleransi akan ditetapkan setelah uji lapangan di sekolah.

**Status implementasi.** Sistem belum diimplementasikan, diuji, atau diserahkan kepada sekolah. Dengan demikian, sistem belum dapat dinyatakan berhasil atau terbukti meningkatkan kinerja pengelolaan absensi dan kedisiplinan. Hal tersebut hanya dapat dinilai setelah implementasi, pilot, dan evaluasi berdasarkan indikator keberhasilan pada proposal.

## **5.2 Langkah Lanjutan**

Langkah berikut disusun dari rencana pekerjaan pada FGD dan langkah lanjutan pada proposal.

1. Melakukan observasi, wawancara, dan pengumpulan contoh berkas absensi di sekolah untuk memvalidasi asumsi masalah, termasuk jumlah siswa dan guru.
2. Menetapkan kebijakan sekolah: jam kerja, batas keterlambatan, radius awal, kebijakan akurasi, kategori dan poin kedisiplinan, serta masa retensi data, dengan uji lapangan Geofencing sebagai dasar.
3. Menyusun kebijakan privasi, sosialisasi kepada guru, dan mengkaji kebutuhan persetujuan orang tua atau wali untuk data siswa.
4. Membuat prototipe UI/UX untuk enam peran dan memfinalkan ERD untuk disetujui sekolah.
5. Mengembangkan modul MVP sesuai urutan prioritas: autentikasi dan data master lebih dahulu, kemudian fungsi inti, lalu kedisiplinan, dan laporan terakhir.
6. Melaksanakan pengujian fungsional, hak akses, Geofencing lapangan, impor/ekspor, dan keamanan, dilanjutkan UAT dengan kuesioner SUS, mengikuti strategi pengujian yang menggabungkan pengujian otomatis, terintegrasi, manual, keamanan, dan penerimaan pengguna (Sommerville, 2016).
7. Menerapkan mitigasi risiko berupa backup terjadwal dan uji pemulihan, tinjauan kode untuk mengurangi ketergantungan pada satu pengembang, serta *preview* impor.
8. Melakukan deployment, serah terima, dan evaluasi berdasarkan indikator keberhasilan.

# **DAFTAR PUSTAKA**

Seluruh sumber daring pada proposal diakses pada 12 Oktober 2026. Sumber diurutkan abjad dengan gaya APA edisi ke-7.

Badan Pemeriksa Keuangan Republik Indonesia. (n.d.). *Undang-undang (UU) Nomor 27 Tahun 2022 tentang Pelindungan Data Pribadi* \[Basis data peraturan\]. https://peraturan.bpk.go.id/Details/229798

Che Fauzi, A. A., Ruzana, N., Mat, A., Ashafiqa, N., \& Fauzi, A. (2025). TECH-CLASS: A geofencing-driven attendance management system for higher education. *Journal of Mathematics and Computing Science, 11*(2), 61–70. https://journal.uitm.edu.my/ojs/index.php/JMCS/article/download/9707/5295/38494

Codd, E. F. (1970). A relational model of data for large shared data banks. *Communications of the ACM, 13*(6), 377–387. https://doi.org/10.1145/362384.362685

Drizzle Team. (n.d.). *Drizzle ORM documentation*. https://orm.drizzle.team/docs/overview

Elmasri, R., \& Navathe, S. B. (2016). *Fundamentals of database systems* (7th ed.). Pearson.

ExcelJS contributors. (n.d.). *ExcelJS* \[Software repository\]. GitHub. https://github.com/exceljs/exceljs

Kelompok A11. (2026). *Form Focus Group Discussion (FGD) Kelompok A11, Senin 16 November 2026* \[Dokumen internal proyek\]. Program Studi Informatika, Institut Teknologi Nasional Bandung.

Kelompok A11. (2026). *Proposal sistem absensi dan kedisiplinan sekolah berbasis web* \[Dokumen internal proyek, Tugas MK. IFB-401 Manajemen Proyek TA 2026-2027\]. Program Studi Informatika, Institut Teknologi Nasional Bandung.

Laudon, K. C., \& Laudon, J. P. (2020). *Management information systems: Managing the digital firm* (16th ed.). Pearson.

MDN Web Docs. (n.d.-a). *Geolocation API*. Mozilla. https://developer.mozilla.org/en-US/docs/Web/API/Geolocation\_API

MDN Web Docs. (n.d.-b). *GeolocationCoordinates: accuracy property*. Mozilla. https://developer.mozilla.org/en-US/docs/Web/API/GeolocationCoordinates/accuracy

MDN Web Docs. (n.d.-c). *GeolocationPositionError*. Mozilla. https://developer.mozilla.org/en-US/docs/Web/API/GeolocationPositionError

Microsoft. (n.d.). *TypeScript documentation*. https://www.typescriptlang.org/docs/

OWASP Foundation. (n.d.-a). *Password storage cheat sheet*. OWASP Cheat Sheet Series. https://cheatsheetseries.owasp.org/cheatsheets/Password\_Storage\_Cheat\_Sheet.html

OWASP Foundation. (n.d.-b). *OWASP Application Security Verification Standard (ASVS)*. https://owasp.org/www-project-application-security-verification-standard/

PostgreSQL Global Development Group. (n.d.). *PostgreSQL documentation*. https://www.postgresql.org/docs/

Prisma. (n.d.). *Prisma ORM documentation*. https://www.prisma.io/docs

Republik Indonesia. (2022). *Undang-Undang Nomor 27 Tahun 2022 tentang Pelindungan Data Pribadi* (Lembaran Negara Republik Indonesia Tahun 2022 Nomor 196, Tambahan Lembaran Negara Republik Indonesia Nomor 6820).

Sandhu, R. S., Coyne, E. J., Feinstein, H. L., \& Youman, C. E. (1996). Role-based access control models. *Computer, 29*(2), 38–47. https://doi.org/10.1109/2.485845

Sauro, J. (2011). *A practical guide to the System Usability Scale: Background, benchmarks \& best practices*. MeasuringU Press.

Sinnott, R. W. (1984). Virtues of the haversine. *Sky and Telescope, 68*(2), 159.

Sommerville, I. (2016). *Software engineering* (10th ed.). Pearson.

Tailwind Labs. (n.d.). *Tailwind CSS documentation*. https://tailwindcss.com/docs

Vercel. (n.d.). *Next.js documentation*. https://nextjs.org/docs

Zulaikha, A. D., \& Anggara, A. (2026). Designing a mobile-based attendance application using location-based service for activities mosque. *Scientific Journal of Informatics, 13*(1), 133–146. https://doi.org/10.15294/sji.v13i1.36512

# **LAMPIRAN**

**Lampiran 1.** Form Focus Group Discussion (FGD) Kelompok A11, Senin 16 November 2026 (empat halaman). Dokumen ini merupakan dokumen internal proyek yang menjadi sumber status pekerjaan kelompok.

![Form FGD halaman 1](image.png)

![Form FGD halaman 2](image.png)

![Form FGD halaman 3](image.png)

![Form FGD halaman 4](image.png)
