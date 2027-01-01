# PRD rex: Regex Engine dengan Go

Spesifikasi [v1.0.0](https://github.com/Conk999/Regex-Engine/releases/tag/v1.0.0) · 1 Januari 2027

## 1. Ringkasan

**rex** adalah library dan CLI regex engine yang ditulis dengan Go. Pola di-parse menjadi AST, diubah menjadi NFA (Thompson’s construction), lalu menjadi DFA (subset construction) untuk mencocokkan string. Setiap tahap bisa ditampilkan, sehingga proyek ini berguna sebagai portofolio sekaligus alat belajar Teori Bahasa dan Automata.

## 2. Tujuan dan batasan

**Tujuan**

- Mencocokkan seluruh string (full match) terhadap pola, dengan waktu linear terhadap panjang input.
- Menampilkan AST, NFA, DFA, dan tabel transisi.
- Hasil match sama dengan package `regexp` bawaan Go untuk sintaks yang didukung.
- Hanya memakai standard library.

**Di luar scope v1.0**

- Capture group dan backreference
- Character class (`[a-z]`, `\d`), anchor (`^`, `$`), repetisi `{n,m}`
- Pencarian substring dan web UI

## 3. Pengguna dan skenario

| Pengguna | Kebutuhan |
| --- | --- |
| Mahasiswa TBA | Memeriksa hitungan manual NFA dan DFA |
| Developer Go | Memakai `regex.Compile` sebagai library |
| Reviewer portofolio | Memahami desain dan kualitas kode dari README |

## 4. Sintaks yang didukung

| Sintaks | Arti | Prioritas |
| --- | --- | --- |
| `a` | Literal (satu rune) | P0 |
| `ab` | Konkatenasi | P0 |
| `a\|b` | Alternasi | P0 |
| `a*` | Nol atau lebih | P0 |
| `(ab)` | Pengelompokan | P0 |
| `a+` | Satu atau lebih | P1 |
| `a?` | Opsional | P1 |
| `.` | Rune apa saja kecuali newline | P1 |
| `\*` | Escape metacharacter | P1 |

Precedence dari yang tertinggi: kurung, quantifier, konkatenasi, alternasi.

```
expr   = term { "|" term } ;
term   = { factor } ;
factor = atom [ "*" | "+" | "?" ] ;
atom   = literal | "." | "\" meta | "(" expr ")" ;
meta   = "|" | "*" | "+" | "?" | "(" | ")" | "." | "\" | "[" | "]" | "{" | "}" | "^" | "$" ;
```

Aturan tambahan:

- Pola kosong, `()`, dan `a|` valid dan bisa mencocokkan string kosong.
- Quantifier ganda seperti `a**` adalah error.
- `[ ] { } ^ $` wajib di-escape, supaya artinya tidak berbeda diam-diam dari `regexp`.

## 5. Kebutuhan fungsional

| ID | Kebutuhan | Kriteria diterima |
| --- | --- | --- |
| FR-1 | Parse pola menjadi AST | Error menyebut posisi karakter yang salah |
| FR-2 | Bangun NFA | Satu start state dan satu accept state |
| FR-3 | Bangun DFA | Gagal dengan error jika lebih dari 10.000 state |
| FR-4 | Match string | `(a\|b)*abb` menerima `aabb`, menolak `abab` |
| FR-5 | Minimisasi DFA | `(a\|b)*abb` menjadi 4 state, di luar dead state |
| FR-6 | Tampilkan AST, NFA, DFA | Output teks dan Graphviz DOT |
| FR-7 | Tampilkan tabel transisi | Start dan accept state diberi tanda |

### CLI

```bash
rex match '(a|b)*abb' aabb
rex ast   '(a|b)*abb'
rex nfa   --format=dot '(a|b)*abb'
rex dfa   --minimize --format=dot '(a|b)*abb' | dot -Tpng -o dfa.png
rex table --minimize '(a|b)*abb'
```

Exit code: `0` cocok atau sukses, `1` tidak cocok, `2` pola atau argumen salah.

### Contoh tabel transisi

Dengan `--minimize`, `rex table` menampilkan empat state aktif untuk `(a|b)*abb`. Tabel ini tidak menampilkan dead state untuk karakter lain. Tanpa flag tersebut, `rex table` menampilkan DFA sebelum minimisasi.

| State | a | b |
| --- | --- | --- |
| → q0 | q1 | q0 |
| q1 | q1 | q2 |
| q2 | q1 | q3 |
| \* q3 | q1 | q0 |

## 6. Kebutuhan non-fungsional

- **Performa:** matching DFA O(n). Tidak ada backtracking.
- **Keamanan:** pola apa pun tidak boleh membuat panic. Panjang pola dibatasi 1.000 rune.
- **Kualitas:** coverage package `regex` minimal 85%, `go vet` bersih.
- **Concurrency:** `*Regexp` immutable setelah compile, sehingga aman dipakai banyak goroutine.

## 7. Arsitektur

```
pattern -> Parser -> AST -> Thompson -> NFA -> Subset -> DFA -> Minimize -> Match
```

```
rex/
  cmd/rex/main.go
  regex/
    ast.go
    parser.go
    nfa.go
    dfa.go
    minimize.go
    dot.go
    regex.go
    *_test.go
  .github/workflows/ci.yml
  go.mod
  README.md
  LICENSE
```

### Tipe data inti

```go
type Node interface{ isNode() }

type Literal struct{ R rune }
type AnyChar struct{}
type Empty struct{}
type Concat struct{ Left, Right Node }
type Alternate struct{ Left, Right Node }
type Repeat struct {
    Sub Node
    Op  rune // '*', '+', '?'
}

type Edge struct {
    Epsilon bool
    Any     bool
    R       rune
    To      int
}

type NFA struct {
    Edges         [][]Edge
    Start, Accept int
}

type DFA struct {
    Symbols []rune  // literal di pola, plus '\n'
    Trans   [][]int // kolom terakhir = OTHER
    Start   int
    Accept  []bool
}
```

API publik:

```go
func Compile(pattern string) (*Regexp, error)
func (r *Regexp) Match(s string) bool
```

## 8. Desain algoritma

**Parser.** Recursive descent, satu fungsi per aturan grammar: `parseExpr`, `parseTerm`, `parseFactor`, `parseAtom`. Setelah `parseExpr` selesai, sisa input (misalnya `)` tanpa pasangan) dianggap error.

**Thompson’s construction.** Tiap node AST menghasilkan fragmen dengan satu start dan satu accept:

- Literal: `s -a-> f`
- Concat: accept kiri disambung epsilon ke start kanan
- Alternate: start baru bercabang epsilon ke kedua fragmen, keduanya bermuara ke accept baru
- Star: epsilon untuk masuk, melewati, mengulang, dan keluar
- Plus: seperti star tanpa jalur melewati
- Optional: seperti star tanpa jalur mengulang

**Subset construction.** Start DFA = epsilon-closure dari start NFA. Untuk tiap himpunan state dan tiap simbol, hitung `closure(move(set, simbol))`. Gunakan himpunan yang sudah diurutkan sebagai key map. Himpunan kosong menjadi dead state.

**Alfabet.** Unicode terlalu besar untuk dijadikan kolom DFA. Kolomnya cukup: tiap literal di pola, newline, dan satu kelas `OTHER` untuk rune lainnya. `.` mencakup semua literal kecuali newline, ditambah `OTHER`.

**Minimisasi.** Mulai dari partisi accept dan non-accept, lalu pecah grup yang transisinya mengarah ke grup berbeda sampai stabil (algoritma Moore).

## 9. Strategi testing

1. **Table-driven test** untuk parser, NFA, DFA, dan match, termasuk string kosong, Unicode, dan newline.
2. **Differential test** terhadap `regexp`, dengan pola dibungkus `\A(?:...)\z` agar sama-sama full match.
3. **Fuzzing:** lewati input yang bukan UTF-8 valid atau yang ditolak `Compile`, sisanya bandingkan dengan `regexp`.
4. **Golden test** untuk output DOT dan tabel. Urutan state harus deterministik, jadi jangan bergantung pada iterasi map.
5. **Benchmark** compile dan match dengan input 1 KB, 100 KB, dan 1 MB.

```bash
go test -race -cover ./...
go test -fuzz=FuzzMatch -fuzztime=60s ./regex
go test -bench=. -benchmem ./regex
```

## 10. Workflow pengerjaan

Estimasi 3 minggu dengan pengerjaan paruh waktu.

| Milestone | Hari | Pekerjaan | Selesai jika |
| --- | --- | --- | --- |
| M0 Setup | 1 | Repo, `go.mod`, struktur folder, CI, README awal | CI hijau |
| M1 Parser | 2-4 | AST, parser, pesan error, `rex ast` | Test pola valid dan invalid lolos |
| M2 NFA | 5-7 | Thompson, simulasi NFA, differential test | `rex match` jalan lewat NFA |
| M3 DFA | 8-11 | Epsilon-closure, subset construction, batas state | Hasil DFA sama dengan NFA dan `regexp` |
| M4 Visualisasi | 12-14 | DOT, tabel transisi, semua subcommand | PNG automata bisa dibuat |
| M5 Kualitas | 15-17 | Fuzzing, benchmark, coverage | Coverage 85% atau lebih, fuzz 60 detik bersih |
| M6 Rilis | 18-21 | Minimisasi, README, tag `v1.0.0` | Semua FR terpenuhi |

Simulasi NFA di M2 sengaja dipertahankan: berguna sebagai pembanding saat men-debug DFA.

### Alur Git per milestone

1. Buat satu issue berisi checklist pekerjaan.
2. Buat branch, misalnya `feat/parser`.
3. Tulis test dulu, lalu implementasi.
4. Commit kecil dengan format `feat:`, `fix:`, `test:`, `docs:`.
5. Jalankan `gofmt -l .`, `go vet ./...`, dan `go test ./...`.
6. Buka pull request, pastikan CI hijau, baca ulang diff, lalu merge ke `main`.

### CI

```yaml
name: ci
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - run: go vet ./...
      - run: go test -race -cover ./...
```

## 11. Risiko

| Risiko | Mitigasi |
| --- | --- |
| Jumlah state DFA meledak, misalnya `(a\|b)*a(a\|b)(a\|b)...` | Batas 10.000 state dengan error yang jelas |
| Loop tak berujung pada epsilon, misalnya `(a*)*` | Epsilon-closure menandai state yang sudah dikunjungi |
| Scope melebar | Fitur di luar scope dicatat sebagai issue v1.1 |
| Beda perilaku dengan `regexp` | Differential test sejak M2 |

## 12. Definition of done v1.0

- [x] FR-1 sampai FR-7 memenuhi kriteria penerimaan
- [x] [CI di `main`](https://github.com/Conk999/Regex-Engine/actions/runs/53089976389) lolos pada commit rilis `6c2debd`
- [x] [README](../README.md) berisi contoh CLI, gambar DFA, diagram arsitektur, hasil benchmark, dan batasan
- [x] [Tag `v1.0.0`](https://github.com/Conk999/Regex-Engine/tree/v1.0.0) sudah dirilis
