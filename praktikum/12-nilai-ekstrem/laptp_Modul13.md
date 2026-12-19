# <h1 align="center">Tugas Pendahuluan Modul 13  - NILAI EKSTRIM </h1>
<p align="center">Fathan Al Akbar - 109092630006</p>

### 1. DIGITPULUHAN.GO
 
```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if puluhan(A[i]) > puluhan(A[idx]) ||
			(puluhan(A[i]) == puluhan(A[idx]) && A[i] > A[idx]) {
			idx = i
		}
	}
	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if puluhan(A[i]) < puluhan(A[idx]) ||
			(puluhan(A[i]) == puluhan(A[idx]) && A[i] < A[idx]) {
			idx = i
		}
	}
	return idx
}

func main() {
	var A arrInt
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	fmt.Println("Digit puluhan terbesar:", A[idxPuluhanMax(A, n)])
	fmt.Println("Digit puluhan terkecil:", A[idxPuluhanMin(A, n)])
}

```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/12-nilai-ekstrem/tp/soal-1/output%2052.png)


#### Deskripsi
`digitpuluhan.go` Sebuah sistem pengolahan data angka ingin mengurutkan sekumpulan bilangan bulat positif menggunakan metode Insertion Sort Modifikasi. Pengurutan dilakukan berdasarkan digit puluhan (digit kedua dari kanan) secara ascending. Jika terdapat dua bilangan dengan digit puluhan yang sama, bilangan diurutkan berdasarkan nilainya secara ascending. Setelah data terurut, program mencari semua bilangan yang memiliki digit puluhan D menggunakan Sequential Search.


### 2. LOMBA.GO

```go
package main

import "fmt"

const NMAX = 100

type Peserta struct {
	id, nama string
	nilai    int
	durasi   int
}

type TabPeserta [NMAX]Peserta

func idxTerbaik(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[idx].nilai ||
			(T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func idxTerendah(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[idx].nilai ||
			(T[i].nilai == T[idx].nilai && T[i].durasi > T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func diAtasRata(T TabPeserta, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	rata := float64(total) / float64(n)

	count := 0
	for i := 0; i < n; i++ {
		if float64(T[i].nilai) > rata {
			count++
		}
	}
	return count
}

func main() {
	var T TabPeserta
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	b := idxTerbaik(T, n)
	r := idxTerendah(T, n)

	fmt.Println("Peserta terbaik:")
	fmt.Println(T[b].id, T[b].nama, T[b].nilai, T[b].durasi)
	fmt.Println("Peserta dengan nilai terendah:")
	fmt.Println(T[r].id, T[r].nama, T[r].nilai, T[r].durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:", diAtasRata(T, n))
}

```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/12-nilai-ekstrem/tp/soal-2/output%2053.png)

#### Deskripsi
`lomba.go` Panitia sebuah lomba coding ingin mengelola data peserta lomba. Setiap peserta memiliki ID, nama, nilai akhir tes, dan durasi pengerjaan tes (dalam menit). Panitia ingin mengurutkan data peserta menggunakan metode Selection Sort berdasarkan nilai akhir secara descending; jika nilai sama, diurutkan berdasarkan durasi pengerjaan lebih cepat (ascending). Setelah itu, panitia ingin mengetahui peringkat seorang peserta berdasarkan ID-nya menggunakan Sequential Search.

## Kesimpulan
Kesimpulan dari kedua soal pada Tugas Pendahuluan Modul 14 ini adalah bahwa pengurutan (*sorting*) dapat dimodifikasi dengan beberapa kriteria penentu (*tie-breaker*) seperti mengurutkan angka secara *ascending* berdasarkan digit puluhan lalu nilai aslinya pada `digitpuluhan.go` dengan **Insertion Sort Modifikasi**, serta mengurutkan data *struct* peserta lomba secara *descending* berdasarkan nilai akhir lalu durasi tercepat (*ascending*) pada `lomba.go` dengan **Selection Sort** sementara **Sequential Search** digunakan setelah proses pengurutan untuk mencari seluruh data yang memenuhi syarat tertentu maupun menemukan posisi atau peringkat data tertentu di dalam array.