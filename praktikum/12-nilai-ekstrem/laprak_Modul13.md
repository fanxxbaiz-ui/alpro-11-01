# <h1 align="center">Laporan Praktikum Modul 13 - FIND MIN MAX  </h1>
<p align="center">Fathan Al Akbar - 109092630006</p>

## Dasar Teori

### A. PENCARIAN NILAI EKSTRIM
Pencarian nilai ekstrem dalam pemrograman adalah proses menelusuri kumpulan data (seperti array atau slice) untuk menemukan nilai paling kecil (minimum) atau nilai paling besar (maksimum) yang memenuhi kondisi tertentu.
### B. JENIS - JENIS NILAI EKSTRIM
#### 1. MINIMUM (MIN)
nilai paling kecil di antara elemen yang memenuhi kriteria (misalnya nomor terkecil, harga termurah, atau waktu tercepat).

#### 2. MAKSIMUM (MAX)
nilai paling besar di antara elemen yang memenuhi kriteria (misalnya nomor terbesar, skor tertinggi, atau kapasitas paling besar).
 
#### 3. PENCARIAN BERSYARAT
nilai ekstrem tidak selalu diambil dari semua data, melainkan hanya dari elemen yang lolos filter tertentu (seperti bilangan ganjil saja atau bilangan genap saja).
<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. MINMAX.GO

```go
package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Println("Data:")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n int, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min {
			if !*ada || A[i] < *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func keduaTerbesar(A arrInt, n int, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if !*ada || A[i] > *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	printData(A, n)

	minIdx := idxMin(A, n)
	maxIdx := idxMax(A, n)
	minVal := A[minIdx]
	maxVal := A[maxIdx]

	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", minVal, minIdx)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", maxVal, maxIdx)

	var adaKeduaMin, adaKeduaMax bool
	var keduaMin, keduaMax int

	keduaTerkecil(A, n, minVal, &adaKeduaMin, &keduaMin)
	if adaKeduaMin {
		fmt.Printf("Terkecil kedua: %d\n", keduaMin)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	keduaTerbesar(A, n, maxVal, &adaKeduaMax, &keduaMax)
	if adaKeduaMax {
		fmt.Printf("Terbesar kedua: %d\n", keduaMax)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}

```
##### Output
![Screenshot Output Unguided](/alpro-11-01/praktikum/12-nilai-ekstrem/guided/output%2047.png)


#### Deskripsi
 program ini bertujuan untuk mencari nilai terkecil dan terbesar dari sejumlah N bilangan bulat yang disimpan dalam array, beserta indeksnya. Selain itu, program juga harus mencari nilai terkecil kedua dan nilai terbesar kedua. Nilai terkecil kedua adalah nilai terkecil yang lebih besar dari nilai terkecil, sedangkan nilai terbesar kedua adalah nilai terbesar yang lebih kecil dari nilai terbesar. Jika nilai tersebut tidak ada (misalnya semua elemen bernilai sama), tampilkan "tidak ada". 
<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->



## Unguided

### 1. PENONTON.GO

```go
package main

import "fmt"

const NMAX int = 100

type Penonton struct {
	ID         int
	Nama       string
	NomorKursi int
}

type arrPenonton [NMAX]Penonton

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 != 0 && (idx == -1 || T[i].NomorKursi < T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 0 && (idx == -1 || T[i].NomorKursi > T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.NomorKursi)
}

func main() {
	var T arrPenonton
	var n int

	fmt.Scan(&n)
	if n < 1 {
		n = 0
	} else if n > NMAX {
		n = NMAX
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	minGanjilIdx := idxGanjilMin(T, n)
	maxGenapIdx := idxGenapMax(T, n)

	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	if minGanjilIdx == -1 {
		fmt.Println("Tidak ada penonton kursi ganjil")
	} else {
		cetakPenonton(T[minGanjilIdx])
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	if maxGenapIdx == -1 {
		fmt.Println("Tidak ada penonton kursi genap")
	} else {
		cetakPenonton(T[maxGenapIdx])
	}
}

```

##### Output
![Screenshot Output Unguided](/alpro-11-01/praktikum/12-nilai-ekstrem/unguided/output%2048.png)

#### Deskripsi
Program `penonton.go` membaca data sejumlah penonton (maksimal 100 data) berupa ID, nama, dan nomor kursi ke dalam array bertipe `Penonton`. Selanjutnya, program mencari indeks penonton berkursi ganjil dengan nomor paling kecil melalui `idxGanjilMin` serta indeks penonton berkursi genap dengan nomor paling besar melalui `idxGenapMax`, dengan mengembalikan `-1` apabila tidak ada penonton yang memenuhi syarat pada sisi tersebut. Terakhir, program menampilkan hasil kedua kategori tersebut ke layar menggunakan `cetakPenonton` atau mencetak pesan pemberitahuan jika kategori yang dicari tidak ditemukan.
 

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
Kedua teks tersebut membahas pencarian data dan nilai ekstrem pada array: teks pertama berfokus pada pencarian nilai terkecil, terbesar, serta nilai ekstrem kedua beserta indeksnya dari $N$ bilangan bulat (dengan keluaran `"tidak ada"` bila tidak tersedia), sedangkan teks kedua menjelaskan program `penonton.go` yang mencari indeks nomor kursi ganjil terkecil dan genap terbesar dari maksimal 100 data `Penonton` (mengembalikan `-1` dan menampilkan pesan pemberitahuan jika kategori tidak ditemukan).
## Referensi
1. Materi Modul 12 PENCARIAN NILAI EKSTRIM