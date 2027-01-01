# Mengapa `(a|b)*abb` cukup dengan empat state aktif?

Bayangkan kamu membaca input satu karakter demi satu. Setelah membaca `aa`, apakah kamu masih punya peluang menemukan akhiran `abb`? Ya. Huruf `a` kedua bisa menjadi awal akhiran itu. Mesin cukup mengingat **bagian akhir input yang masih bisa dipakai untuk membentuk `abb`**.

Panduan Teori Bahasa dan Automata (TBA) ini menelusuri bagaimana `rex` menemukan ingatan yang diperlukan itu dari pola. Jalankan contoh dari direktori utama repo dengan Go. Jika CLI sudah terpasang, ganti `go run ./cmd/rex` dengan `rex`.

## 1. Tentukan bahasa yang diterima

`(a|b)*` membolehkan nol atau lebih huruf dari himpunan `{a, b}`. Tiga huruf terakhir wajib `abb`. Karena `rex` mencocokkan **seluruh input**, keputusan akhir baru diambil setelah input habis.

```sh
go run ./cmd/rex match '(a|b)*abb' aabb
go run ./cmd/rex match '(a|b)*abb' abab
go run ./cmd/rex match '(a|b)*abb' abba
```

Hanya `aabb` yang cocok. `abab` berakhir dengan `bab`. Pada `abba`, mesin sempat mencapai state penerima setelah `abb`, lalu meninggalkannya saat membaca `a` terakhir. CLI mengembalikan kode keluar 0 untuk cocok, 1 untuk tidak cocok, dan 2 untuk kesalahan pola atau argumen.

## 2. Baca pola sebagai pohon

```sh
go run ./cmd/rex ast '(a|b)*abb'
```

```text
Concat
  Concat
    Concat
      Repeat('*')
        Alternate
          Literal('a')
          Literal('b')
      Literal('a')
    Literal('b')
  Literal('b')
```

[Parser](../regex/parser.go) memakai satu fungsi untuk setiap tingkat [tata bahasa](PRD.md#4-sintaks-yang-didukung). Baca pohon sintaks abstrak (AST) dari dalam ke luar.

1. `parseAtom` membaca grup dalam kurung. Di dalamnya, `parseExpr` membentuk pilihan `a|b`.
2. `parseFactor` menempelkan `*` ke seluruh grup. Aturan `factor = atom [quantifier]` juga menjelaskan mengapa `a**` ditolak sedangkan `(a*)*` valid.
3. `parseTerm` menyambungkan hasil pengulangan dengan `a`, `b`, lalu `b` dari kiri ke kanan. Inilah asal tiga simpul `Concat`.

## 3. Ikuti dua kemungkinan sekaligus di NFA

```sh
go run ./cmd/rex nfa '(a|b)*abb'
```

[Konstruksi Thompson](../regex/nfa.go) memberi setiap fragmen satu pintu masuk dan satu pintu keluar. Pada contoh ini, NFA mulai di `q0` dan menerima di `q13`. Transisi **ε** tidak menghabiskan karakter. Dari `q0`, mesin bisa masuk ke bagian berulang lewat `q1` atau langsung mencoba `abb` lewat `q7`.

**ε-closure** dari himpunan state mencakup semua state yang dapat dicapai melalui nol atau lebih transisi ε. Hitung langkah pertama dengan keluaran NFA di atas.

```text
S₀ = ε-closure({0})       = {0, 1, 2, 4, 7, 8}
move(S₀, a)               = {3, 9}
S₁ = ε-closure({3, 9})    = {1, 2, 3, 4, 6, 7, 8, 9, 10}
```

Mengapa ada dua tujuan pada `a` pertama? Transisi `q2 → q3` memakai `a` untuk pengulangan. Transisi `q8 → q9` memakainya sebagai awal `abb`. Simulasi NFA menyimpan keduanya dalam satu himpunan. Saat menghitung setiap closure, mesin menandai state yang pernah dikunjungi agar siklus ε seperti pada `()*` tetap selesai.

## 4. Ubah setiap himpunan menjadi satu state DFA

```sh
go run ./cmd/rex dfa '(a|b)*abb'
go run ./cmd/rex table '(a|b)*abb'
```

[Subset construction](../regex/dfa.go) menyimpan setiap himpunan yang berbeda satu kali. Setiap baris berikut menunjukkan state setelah membaca contoh input dari awal. Angka di dalam kurung kurawal adalah nomor state **NFA**. Nomor di kolom kedua milik **DFA sebelum minimisasi**.

| Input terbaca | State DFA | Himpunan state NFA |
| --- | --- | --- |
| kosong | q0 | {0, 1, 2, 4, 7, 8} |
| `x` | q1 | ∅ |
| `a` atau `aa` | q2 | {1, 2, 3, 4, 6, 7, 8, 9, 10} |
| `b` | q3 | {1, 2, 4, 5, 6, 7, 8} |
| `aab` | q4 | {1, 2, 4, 5, 6, 7, 8, 11, 12} |
| `aabb` | q5 | {1, 2, 4, 5, 6, 7, 8, **13**} |

Hanya `q5` memuat state penerima NFA. Himpunan kosong adalah **dead state**. Begitu mesin memasukinya, tidak ada lanjutan input yang bisa diterima. CLI menyembunyikannya, sehingga nomor `q1` terlihat hilang.

Mesin menyediakan kolom untuk setiap literal pola, karakter baris baru, dan `OTHER` untuk semua rune sisanya. Pemisahan baris baru penting karena wildcard `.` menolaknya. Pada pola ini kolom baris baru dan `OTHER` selalu menuju dead state sehingga keduanya tersembunyi.

## 5. Gabungkan state yang menerima lanjutan yang sama

Dari `q0` dan `q3` pada DFA tadi, setiap `a` menuju `q2` dan setiap `b` menuju `q3`. Keduanya menolak input kosong. Keduanya juga menuju dead state untuk karakter lain. Walaupun himpunan NFA-nya berbeda, tidak ada lanjutan input yang bisa membedakan keduanya.

[Algoritma Moore](../regex/minimize.go) mula-mula memisahkan state penerima dari semua state lain. Pada tiap putaran, dua state dalam satu grup dipisahkan jika ada simbol yang membawa keduanya ke grup berbeda. Tabel ini masih memakai nomor DFA lama.

| Putaran | Grup setelah pemisahan | Lanjutan yang membedakan |
| --- | --- | --- |
| Awal | {0, 1, 2, 3, 4}, {5} | Hanya q5 menerima input kosong |
| 1 | {0, 1, 2, 3}, {4}, {5} | Dari q4, `b` mencapai q5 |
| 2 | {0, 1, 3}, {2}, {4}, {5} | Dari q2, `bb` mencapai q5 |
| 3 | {0, 3}, {1}, {2}, {4}, {5} | Dari q0 dan q3, `abb` diterima. Dari q1, selalu ditolak |

Partisi sudah stabil. Mesin menomori ulang grup dari state awal dengan pencarian melebar (BFS), lalu menaruh dead state paling akhir. Hasilnya lima state termasuk dead state, atau **empat state aktif** yang terlihat.

```sh
go run ./cmd/rex table --minimize '(a|b)*abb'
```

![DFA minimal dengan q0 sebagai awal dan q3 sebagai penerima](dfa_min.png)

| State baru | State lama | Akhiran terpanjang yang juga awalan `abb` | Baca `a` | Baca `b` |
| --- | --- | --- | --- | --- |
| → q0 | q0, q3 | kosong | q1 | q0 |
| q1 | q2 | `a` | q1 | q2 |
| q2 | q4 | `ab` | q1 | q3 |
| \* q3 | q5 | `abb` | q1 | q0 |

Sekarang ikuti `aabb` dengan jari di diagram. Jalurnya `q0 → q1 → q1 → q2 → q3`. Putaran di `q1` menjawab pertanyaan pembuka. Setelah `aa`, mesin masih mengingat satu `a` yang bisa mengawali `abb`.

### Bisakah jumlah state dikurangi lagi?

Ambil lima input awal yang mencapai lima state berbeda. Coba tambahkan empat lanjutan berikut. Tanda ✓ berarti gabungannya diterima. Simbol ε berarti string kosong.

| Input awal | State | ε | `b` | `bb` | `abb` |
| --- | --- | --- | --- | --- | --- |
| ε | q0 | × | × | × | ✓ |
| `a` | q1 | × | × | ✓ | ✓ |
| `ab` | q2 | × | ✓ | × | ✓ |
| `abb` | q3 | ✓ | × | × | ✓ |
| `x` | dead | × | × | × | × |

Setiap baris berbeda. Untuk dua baris mana pun, ada lanjutan yang diterima dari satu state dan ditolak dari state lainnya. Menggabungkan pasangan itu akan mengubah bahasa. Ini inti argumen Myhill–Nerode. Jika alfabet hanya berisi `a` dan `b`, baris `x` tidak terjangkau dan empat state cukup. Karena `rex` juga menerima rune lain sebagai input, DFA lengkap memerlukan kelimanya.

## 6. Jelaskan biaya saat wawancara

- **Kompilasi.** [`Compile`](../regex/regex.go) membangun lalu meminimalkan DFA. Himpunan berisi *m* state NFA memiliki 2<sup>m</sup> himpunan bagian. Mesin hanya membuat himpunan yang dapat dicapai. Batas 1.000 rune dan 10.000 state DFA sebelum minimisasi tidak menjamin waktu kompilasi atau penggunaan memori tertentu.
- **Pencocokan.** Untuk *n* rune input dan *k* kolom alfabet, pencarian biner memilih kolom lalu satu akses tabel menentukan state berikutnya. Biayanya O(*n* log *k*), linear terhadap panjang input untuk pola tetap. `Match` memakai ruang kerja O(1) di luar DFA dan tidak melakukan backtracking.
- **Pemakaian ulang.** Kompilasi sekali jika banyak input memakai pola yang sama. Setiap pemanggilan `Match` menyimpan state saat ini secara lokal, sehingga beberapa goroutine dapat berbagi satu `*Regexp`. Perhatikan pemisahan biaya kompilasi dan pencocokan pada [benchmark](../README.md#benchmarks).

## Uji pemahaman

1. Mengapa `xabb` ditolak padahal tiga huruf terakhirnya benar?
2. Apa lanjutan terpendek yang membedakan `q1` dan `q2` pada DFA **setelah** minimisasi?
3. Jika pada `a` pertama mesin hanya mengikuti cabang pengulangan, apa yang terjadi pada input `abb`?

<details>
<summary>Buka pembahasan setelah mencoba</summary>

1. `x` berada di luar `{a, b}` sehingga mesin masuk dead state. Pencocokan seluruh input tidak memulai ulang pencarian di posisi berikutnya.
2. Satu `b` cukup. Dari `q2` mesin mencapai `q3` yang menerima. Dari `q1` mesin baru mencapai `q2`. Keduanya menolak lanjutan kosong.
3. Mesin akan kehilangan kesempatan memulai akhiran `abb` dan keliru menolak input tersebut. Himpunan aktif NFA mempertahankan kedua kemungkinan. DFA menyimpan hasil perhitungan itu di tabel transisi.

</details>
