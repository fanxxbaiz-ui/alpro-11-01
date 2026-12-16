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
