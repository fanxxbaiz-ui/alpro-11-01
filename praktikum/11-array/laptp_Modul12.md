# <h1 align="center">Tugas Pendahuluan Modul 12  - ARRAY </h1>
<p align="center">Fathan Al Akbar - 109092630006</p>

### 1. PELAMAR.GO

```go
package main

import (
	"fmt"
)

const NMAX = 100

type Applicant struct {
	id           string
	name         string
	testGrade    float64
	testDuration int
}

type Applicants [NMAX]Applicant

func main() {
	var A Applicants
	var n int = 0

	var id, name string
	var testGrade float64
	var testDuration int

	for {
		fmt.Scan(&id)
		if id == "END" {
			break
		}
		fmt.Scan(&name, &testGrade, &testDuration)

		A[n].id = id
		A[n].name = name
		A[n].testGrade = testGrade
		A[n].testDuration = testDuration
		n++
	}

	var batasKelulusan float64
	fmt.Scan(&batasKelulusan)

	fmt.Println("Data awal:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n", A[i].id, A[i].name, A[i].testGrade, A[i].testDuration)
	}

	var B Applicants
	var m int = 0
	salinLolos(A, n, batasKelulusan, &B, &m)

	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
	} else {
		fmt.Printf("Pelamar lolos (nilai >= %.1f):\n", batasKelulusan)
		for i := 0; i < m; i++ {
			fmt.Printf("%s %s %.1f %d\n", B[i].id, B[i].name, B[i].testGrade, B[i].testDuration)
		}
		fmt.Printf("Jumlah pelamar lolos: %d\n", m)

		// 5. Menghitung dan Menampilkan Rata-rata Durasi Pengerjaan
		rata := ratadurasi(B, m)
		fmt.Printf("Rata-rata durasi: %.2f menit\n", rata)
	}
}

func salinLolos(A Applicants, n int, batas float64, B *Applicants, m *int) {
	*m = 0
	for i := 0; i < n; i++ {
		if A[i].testGrade >= batas {
			B[*m] = A[i]
			(*m)++
		}
	}
}

func ratadurasi(B Applicants, m int) float64 {
	if m == 0 {
		return 0.0
	}
	var totalDuration int = 0
	for i := 0; i < m; i++ {
		totalDuration += B[i].testDuration
	}
	return float64(totalDuration) / float64(m)
}

```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/11-array/tp/soal-1/output%2032.png)


#### Deskripsi
Soal pelamar.go meminta program untuk membaca data pelamar hingga `"END"` dan batas kelulusan, menyalin peserta yang nilainya memenuhi syarat ke *array* kedua lewat prosedur `salinLolos`, lalu menampilkan data awal, daftar pelamar lolos, jumlahnya, serta rata-rata durasi lewat fungsi `rataDurasi` (atau pesan tidak ada yang lolos jika kosong).

### 2. NAMA.GO

 
```go
package main

import (
	"fmt"
)

const NMAX = 9999

type arrString [NMAX]string

// Prosedur untuk membaca data nama sebanyak n
func bacaData(A *arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&(*A)[i])
	}
}

func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		if i == n-1 {
			fmt.Printf("%s.", A[i])
		} else {
			fmt.Printf("%s, ", A[i])
		}
	}
	fmt.Println()
}

func sisipData(A *arrString, n *int, p int, x string) {
	for i := *n; i >= p; i-- {
		(*A)[i] = (*A)[i-1]
	}
	(*A)[p-1] = x
	(*n)++
}

func hapusData(A *arrString, n *int, q int) {
	for i := q - 1; i < *n-1; i++ {
		(*A)[i] = (*A)[i+1]
	}
	(*n)--
}

func main() {
	var n int
	fmt.Scan(&n)

	var A arrString
	bacaData(&A, n)

	var p int
	var x string
	fmt.Scan(&p, &x)

	var q int
	fmt.Scan(&q)

	fmt.Print("Data awal: ")
	cetakData(A, n)

	sisipData(&A, &n, p, x)
	fmt.Print("Setelah penyisipan: ")
	cetakData(A, n)

	hapusData(&A, &n, q)
	fmt.Print("Setelah penghapusan: ")
	cetakData(A, n)
}

```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/11-array/tp/soal-2/output%2033.png)



#### Deskripsi
Soal nama.go meminta program untuk membaca sejumlah $N$ nama ke dalam *array* bertipe `arrString` (maksimal 9999 elemen), menyisipkan nama baru pada posisi ke-$P$ (dengan menggeser elemen berikutnya ke kanan) lewat prosedur `sisipData`, lalu menghapus elemen pada posisi ke-$Q$ setelah penyisipan (dengan menggeser elemen berikutnya ke kiri) lewat prosedur `hapusData`. Program menampilkan isi *array* pada tiga tahap—data awal, setelah penyisipan, dan setelah penghapusan—dengan format dipisahkan koma dan diakhiri tanda titik lewat prosedur `cetakData`.


## Kesimpulan
Kedua soal melatih pengolahan *array* dalam bahasa Go menggunakan tipe data bentukan dan subprogram (prosedur/fungsi), dengan **pelamar.go** berfokus pada penyaringan serta perhitungan rata-rata durasi data pelamar yang lolos, sedangkan **nama.go** berfokus pada manipulasi isi *array* string melalui penyisipan dan penghapusan elemen berbasis posisi serta pergeseran data.