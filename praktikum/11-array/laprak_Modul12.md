# <h1 align="center">Laporan Praktikum Modul 12 - ARRAY  </h1>
<p align="center">Fathan Al Akbar - 109092630006</p>

## Dasar Teori

### A. PENGERTIAN ARRAY
Dalam bahasa pemrograman, **array** (larik) adalah struktur data yang menyimpan sekumpulan elemen bertipe data sama di dalam blok memori yang berurutan, di mana setiap elemen dapat diakses langsung menggunakan nomor indeks atau posisinya (yang umumnya dimulai dari `0` pada bahasa seperti Go, C, dan JavaScript, atau sesuai aturan soal). Pada array statis, kapasitas maksimumnya ditentukan sejak awal sehingga sangat efisien untuk menyimpan banyak data sejenis tanpa membuat puluhan variabel terpisah, serta sangat mudah diolah menggunakan perulangan untuk proses pencarian, penyaringan, perhitungan, pengurutan, hingga penyisipan dan penghapusan data.
### B. JENIS - JENIS ARRAY
#### 1. Array Satu Dimensi
Daftar linear elemen dalam satu baris/urutan, misalnya daftar nama (arrString) atau daftar nilai ujian.

#### 2. Array Multi Dimensi:
Array di dalam array, paling umum berbentuk array dua dimensi (matriks/tabel dengan baris dan kolom) seperti papan permainan, citra piksel, atau tabel data.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. CURAH.GO

```go
package main

import "fmt"

const NMAX int = 9999

type arrReal [NMAX]float64

// Procedure bacaData(in/out A : arrReal, in n : integer)
func bacaData(A *arrReal, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure cetakData(in A : arrReal, in n : integer)
func cetakData(A arrReal, n int) {
	for i := 0; i < n; i++ {
		if i == n-1 {
			fmt.Printf("%.1f.\n", A[i])
		} else {
			fmt.Printf("%.1f, ", A[i])
		}
	}
}

// Procedure cariMaksMin(in A : arrReal, in n : integer, out iMaks, iMin : integer)
func cariMaksMin(A arrReal, n int, iMaks, iMin *int) {
	*iMaks = 0
	*iMin = 0
	for i := 1; i < n; i++ {
		// Menggunakan > dan < (bukan >= atau <=) agar jika ada nilai sama, indeks pertama yang diambil
		if A[i] > A[*iMaks] {
			*iMaks = i
		}
		if A[i] < A[*iMin] {
			*iMin = i
		}
	}
}

// Function rataRata(A : arrReal, n : integer) -> real
func rataRata(A arrReal, n int) float64 {
	var total float64 = 0
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return total / float64(n)
}

// Procedure balikData(in/out A : arrReal, in n : integer)
func balikData(A *arrReal, n int) {
	var temp float64
	for i := 0; i < n/2; i++ {
		temp = A[i]
		A[i] = A[n-1-i]
		A[n-1-i] = temp
	}
}

func main() {
	var data arrReal
	var n, iMaks, iMin int

	// Baca banyaknya data N
	fmt.Scan(&n)

	// Validasi batas N sesuai soal (1 <= N <= 9999)
	if n >= 1 && n <= NMAX {
		// 1. Baca N data curah hujan
		bacaData(&data, n)

		// 2. Cetak data awal
		fmt.Print("Data awal: ")
		cetakData(data, n)

		// 3. Cari dan cetak nilai tertinggi & terendah beserta posisinya (indeks + 1)
		cariMaksMin(data, n, &iMaks, &iMin)
		fmt.Printf("Tertinggi: %.1f (data ke-%d)\n", data[iMaks], iMaks+1)
		fmt.Printf("Terendah: %.1f (data ke-%d)\n", data[iMin], iMin+1)

		// 4. Hitung dan cetak rata-rata (2 angka di belakang koma)
		fmt.Printf("Rata-rata: %.2f\n", rataRata(data, n))

		// 5. Balik urutan elemen tanpa array bantuan dan cetak hasilnya
		balikData(&data, n)
		fmt.Print("Data setelah dibalik: ")
		cetakData(data, n)
	}
}

```
##### Output
![Screenshot Output Unguided](/alpro-11-01/praktikum/11-array/guided/output%2031.png)

#### Deskripsi
 curah.go meminta program membaca $N$ data curah hujan ke *array* `arrReal` (`bacaData`), mencari posisi nilai tertinggi dan terendah (`cariMaksMin`), menghitung rata-rata (`rataRata`), membalik urutan elemen tanpa *array* bantuan (`balikData`), lalu mencetak lima baris keluaran (data awal, nilai maks/min beserta posisinya mulai dari 1, rata-rata 2 desimal, dan data terbalik dengan format 1 desimal berjarak koma berakhiran titik lewat `cetakData`).




## Unguided

### 1. PERPUSTAKAAN.GO

```go
package main

import (
	"fmt"
)

const NMAX = 100

type Book struct {
	code     string
	title    string
	borrowed int
	pages    int
}

type Books [NMAX]Book

func bacaData(T *Books, n *int, x *int) {
	*n = 0
	var code, title string
	var borrowed, pages int

	for {
		fmt.Scan(&code)
		if code == "SELESAI" {
			break
		}
		fmt.Scan(&title, &borrowed, &pages)
		(*T)[*n] = Book{
			code:     code,
			title:    title,
			borrowed: borrowed,
			pages:    pages,
		}
		(*n)++
	}
	fmt.Scan(x)
}

func cetakData(T Books, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", T[i].code, T[i].title, T[i].borrowed, T[i].pages)
	}
}

func hapusBuku(T *Books, n *int, x int) {
	i := 0
	for i < *n {
		if (*T)[i].borrowed < x {
			// Geser elemen ke kiri
			for j := i; j < *n-1; j++ {
				(*T)[j] = (*T)[j+1]
			}
			(*n)--
		} else {
			i++
		}
	}
}

func totalPinjam(T Books, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].borrowed
	}
	return total
}

func idxFavorit(T Books, n int) int {
	if n <= 0 {
		return -1
	}
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].borrowed > T[idx].borrowed {
			idx = i
		} else if T[i].borrowed == T[idx].borrowed {
			if T[i].pages < T[idx].pages {
				idx = i
			}
		}
	}
	return idx
}

func main() {
	var T Books
	var n, x int

	bacaData(&T, &n, &x)

	fmt.Println("Data awal:")
	cetakData(T, n)

	hapusBuku(&T, &n, x)

	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
		return
	}

	fmt.Println("Data setelah penghapusan:")
	cetakData(T, n)

	total := totalPinjam(T, n)
	fmt.Printf("Total peminjaman: %d\n", total)

	idxFav := idxFavorit(T, n)
	if idxFav != -1 {
		fmt.Println("Buku paling sering dipinjam:")
		fmt.Printf("%s %s %d %d\n", T[idxFav].code, T[idxFav].title, T[idxFav].borrowed, T[idxFav].pages)
	}
}

```

##### Output
![Screenshot Output Unguided](/alpro-11-01/praktikum/11-array/unguided/output%2034.png)

#### Deskripsi
perpustakaan.go meminta program membaca data buku hingga `"SELESAI"` beserta batas `X` (`bacaData`), menghapus buku dengan peminjaman kurang dari `X` (`hapusBuku`), lalu menampilkan data awal, data tersisa (atau pesan kosong jika habis), total peminjaman (`totalPinjam`), dan buku terfavorit dengan halaman paling sedikit jika seri (`idxFavorit`).



## Kesimpulan
Kedua soal melatih pengolahan *array* dengan subprogram (prosedur/fungsi), di mana **curah.go** berfokus pada pembacaan data numerik ke *array* `arrReal` untuk mencari nilai tertinggi dan terendah beserta posisinya, menghitung rata-rata, serta membalik urutan elemen tanpa *array* bantuan, sedangkan **perpustakaan.go** berfokus pada pengelolaan *array* tipe bentukan (`books`) dengan menghapus buku yang jumlah peminjamannya kurang dari batas `X`, menghitung total peminjaman, dan menentukan buku terfavorit dengan kriteria halaman paling sedikit jika seri.
## Referensi
1. Materi Modul 11 Tipe pembentukan & array
2. Gogel