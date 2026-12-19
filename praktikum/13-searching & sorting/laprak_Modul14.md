# <h1 align="center">Laporan Praktikum Modul 14 - SEARCHING & SORTING  </h1>
<p align="center">Fathan Al Akbar - 109092630006</p>

## Dasar Teori

### A. INSERTION SORT
Insertion Sort mengurutkan array dengan mengambil satu elemen dari bagian yang belum terurut, lalu menyisipkannya ke posisi yang tepat pada bagian yang sudah terurut
### B. SELECTION SORT
Selection Sort mengurutkan array dengan mencari elemen terkecil pada bagian yang belum terurut, lalu menukarnya ke posisi paling depan bagian tersebut

### C. BINARY SEARCH
Binary Search mencari data pada array yang sudah terurut dengan membagi ruang pencarian menjadi dua secara berulang sampai data ditemukan atau `kiri > kanan`
<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. URUTCARI.GO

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
	fmt.Print("Data terurut:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()
}

func insertionSortAsc(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		key := A[i]
		j := i - 1
		for j >= 0 && A[j] > key {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = key
	}
}

func binarySearch(A arrInt, n int, x int, langkah *int) int {
	kiri := 0
	kanan := n - 1
	*langkah = 0

	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		*langkah++

		if A[tengah] == x {
			return tengah
		} else if A[tengah] < x {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	return -1
}

func main() {
	var n, q int
	var A arrInt

	fmt.Scan(&n)
	inputData(&A, n)
	insertionSortAsc(&A, n)
	printData(A, n)

	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		var x, langkah int
		fmt.Scan(&x)

		idx := binarySearch(A, n, x, &langkah)
		if idx != -1 {
			fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", x, idx, langkah)
		} else {
			fmt.Printf("%d tidak ditemukan (%d langkah)\n", x, langkah)
		}
	}
}

```
##### Output
![Screenshot Output Unguided](/alpro-11-01/praktikum/13-searching%20&%20sorting/guided/output%2050.png)

#### Deskripsi
program INI bertujuan untuk mengurutkan N bilangan bulat berbeda yang disimpan dalam array secara ascending menggunakan algoritma Insertion Sort, kemudian mencari sejumlah Q bilangan pada array yang sudah terurut menggunakan Binary Search. Untuk setiap pencarian, tampilkan indeks ditemukannya bilangan serta banyaknya langkah pencarian.

## Unguided

### 1. PENONTON.GO

```go
package main

import "fmt"

const NMAX = 100

type Penonton struct {
	ID         int
	Nama       string
	NomorKursi int
}

type arrPenonton [NMAX]Penonton

func selectionSortKursi(T *arrPenonton, n int) {
	for i := 0; i < n-1; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			if T[j].NomorKursi < T[minIdx].NomorKursi {
				minIdx = j
			}
		}
		if minIdx != i {
			T[i], T[minIdx] = T[minIdx], T[i]
		}
	}
}

func cariKursi(T arrPenonton, n int, k int) int {
	kiri := 0
	kanan := n - 1

	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if T[tengah].NomorKursi == k {
			return tengah
		} else if T[tengah].NomorKursi < k {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	return -1
}

func main() {
	var n, q int
	var T arrPenonton

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	selectionSortKursi(&T, n)

	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", T[i].NomorKursi, T[i].Nama, T[i].ID)
	}

	fmt.Scan(&q)
	fmt.Println("=== HASIL PENCARIAN ===")
	for i := 0; i < q; i++ {
		var k int
		fmt.Scan(&k)

		idx := cariKursi(T, n, k)
		if idx != -1 {
			fmt.Printf("Kursi %d ditempati %s\n", k, T[idx].Nama)
		} else {
			fmt.Printf("Kursi %d kosong\n", k)
		}
	}
}

```

##### Output
![Screenshot Output Unguided](/alpro-11-01/praktikum/13-searching%20&%20sorting/unguided/output%2051.png)

#### Deskripsi
Soal `penonton.go` meminta pembuatan program untuk mengelola data penonton konser yang terdiri dari ID, nama, dan nomor kursi agar petugas pintu masuk dapat mengecek status kursi dengan cepat. Program ini mengurutkan data penonton secara menaik (*ascending*) berdasarkan nomor kursi menggunakan **Selection Sort**, menampilkan daftar penonton yang sudah terurut, lalu menjawab `Q` pertanyaan nomor kursi menggunakan **Binary Search** untuk menentukan apakah kursi tersebut ditempati seseorang atau kosong.


## Kesimpulan
Kedua soal tersebut (`urutcari.go` dan `penonton.go`) menunjukkan cara menggabungkan algoritma *sorting* (**Insertion Sort** dan **Selection Sort**) dengan **Binary Search** di bahasa Go, baik pada data angka sederhana maupun struktur data (`struct`). Intinya, pengurutan data terlebih dahulu wajib dilakukan agar proses pencarian menggunakan *Binary Search* dapat berjalan dengan tepat dan efisien.
## Referensi
1. The Go Authors. (2024). The Go Programming Language Specification. https://go.dev/ref/spec
2. Laboratorium Praktikum Informatika. (2026). Modul 14: Searching dan Sorting - Algoritma dan Pemrograman 2. Bandung: Fakultas Informatika, Universitas Telkom