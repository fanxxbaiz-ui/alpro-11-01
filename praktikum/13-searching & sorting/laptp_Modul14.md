# <h1 align="center">Tugas Pendahuluan Modul 14  - SEARCHING & SORTING </h1>
<p align="center">Fathan Al Akbar - 109092630006</p>

### 1. DIGIT PULUHAN.GO

```go
package main

import "fmt"

const NMAX = 100

type arrInt [NMAX]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func insertionSortPuluhan(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		temp := A[i]
		pTemp := puluhan(temp)
		j := i - 1

		for j >= 0 {
			pJ := puluhan(A[j])
			harusGeser := pTemp < pJ || (pTemp == pJ && temp < A[j])
			if !harusGeser {
				break
			}
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func cariPuluhan(A arrInt, n, d int) {
	ditemukan := false
	pertama := true

	for i := 0; i < n; i++ {
		if puluhan(A[i]) == d {
			if !pertama {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			ditemukan = true
			pertama = false
		}
	}

	if !ditemukan {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var A arrInt
	var n, d int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&d)

	insertionSortPuluhan(&A, n)

	fmt.Print("Data setelah sorting:")
	for i := 0; i < n; i++ {
		fmt.Print(" ", A[i])
	}
	fmt.Println()

	fmt.Printf("Bilangan dengan digit puluhan %d:\n", d)
	cariPuluhan(A, n, d)
}

```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/13-searching%20&%20sorting/tp/soal-1/output%2048.png)


#### Deskripsi
`digitpuluhan.go` Sebuah sistem pengolahan data angka ingin mengurutkan sekumpulan bilangan bulat positif menggunakan metode Insertion Sort Modifikasi. Pengurutan dilakukan berdasarkan digit puluhan (digit kedua dari kanan) secara ascending. Jika terdapat dua bilangan dengan digit puluhan yang sama, bilangan diurutkan berdasarkan nilainya secara ascending. Setelah data terurut, program mencari semua bilangan yang memiliki digit puluhan D menggunakan Sequential Search.

### 2. LOMBA.GO

 
```go
package main

import "fmt"

const NMAX = 100

type Peserta struct {
	id     string
	nama   string
	nilai  int
	durasi int
}

type TabPeserta [NMAX]Peserta

// Mengurutkan data peserta dengan Selection Sort:
// nilai akhir descending, lalu durasi ascending jika nilai sama
func selectionSortPeserta(T *TabPeserta, n int) {
	for i := 0; i < n-1; i++ {
		idxTerbaik := i
		for j := i + 1; j < n; j++ {
			lebihBaik := T[j].nilai > T[idxTerbaik].nilai ||
				(T[j].nilai == T[idxTerbaik].nilai && T[j].durasi < T[idxTerbaik].durasi)
			if lebihBaik {
				idxTerbaik = j
			}
		}
		if idxTerbaik != i {
			T[i], T[idxTerbaik] = T[idxTerbaik], T[i]
		}
	}
}

// Mengembalikan indeks peserta dengan ID tertentu, atau -1 jika tidak ditemukan
func cariID(T TabPeserta, n int, id string) int {
	for i := 0; i < n; i++ {
		if T[i].id == id {
			return i
		}
	}
	return -1
}

func main() {
	var T TabPeserta
	var n int
	var idCari string

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}
	fmt.Scan(&idCari)

	selectionSortPeserta(&T, n)

	fmt.Println("Data setelah diurutkan:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
	}

	idx := cariID(T, n, idCari)
	if idx != -1 {
		fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n", T[idx].id, T[idx].nama, idx+1)
	} else {
		fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", idCari)
	}
}

```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/13-searching%20&%20sorting/tp/soal-2/output%2049.png)



#### Deskripsi
`lomba.go` Panitia sebuah lomba coding ingin mengelola data peserta lomba. Setiap peserta memiliki ID, nama, nilai akhir tes, dan durasi pengerjaan tes (dalam menit). Panitia ingin mengurutkan data peserta menggunakan metode Selection Sort berdasarkan nilai akhir secara descending; jika nilai sama, diurutkan berdasarkan durasi pengerjaan lebih cepat (ascending). Setelah itu, panitia ingin mengetahui peringkat seorang peserta berdasarkan ID-nya menggunakan Sequential Search.

## Kesimpulan
Kesimpulan dari kedua soal pada Tugas Pendahuluan Modul 14 ini adalah bahwa pengurutan (*sorting*) dapat dimodifikasi dengan beberapa kriteria penentu (*tie-breaker*) seperti mengurutkan angka secara *ascending* berdasarkan digit puluhan lalu nilai aslinya pada `digitpuluhan.go` dengan **Insertion Sort Modifikasi**, serta mengurutkan data *struct* peserta lomba secara *descending* berdasarkan nilai akhir lalu durasi tercepat (*ascending*) pada `lomba.go` dengan **Selection Sort** sementara **Sequential Search** digunakan setelah proses pengurutan untuk mencari seluruh data yang memenuhi syarat tertentu maupun menemukan posisi atau peringkat data tertentu di dalam array.