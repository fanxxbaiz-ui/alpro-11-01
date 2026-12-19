package main

import "fmt"

const NMAX = 366

type tabHujan [NMAX]int

func rataRata(A tabHujan, n int) float64 {
	if n <= 0 {
		return 0
	}
	total := 0
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return float64(total) / float64(n)
}

func hitungDiAtas(A tabHujan, n int, r float64) int {
	c := 0
	for i := 0; i < n; i++ {
		if float64(A[i]) > r {
			c++
		}
	}
	return c
}

func hujanTerlama(A tabHujan, n int, panjang, mulai *int) {
	*panjang, *mulai = 0, 0
	curLen, curStart := 0, 0
	for i := 0; i < n; i++ {
		if A[i] > 0 {
			if curLen == 0 {
				curStart = i + 1
			}
			curLen++
			if curLen > *panjang {
				*panjang, *mulai = curLen, curStart
			}
		} else {
			curLen = 0
		}
	}
}

func main() {
	var n, panjang, mulai int
	var A tabHujan
	fmt.Scan(&n)
	if n < 0 {
		n = 0
	} else if n > NMAX {
		n = NMAX
	}
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	r := rataRata(A, n)
	hujanTerlama(A, n, &panjang, &mulai)

	fmt.Printf("Rata-rata curah hujan: %.2f\n", r)
	fmt.Printf("Hari di atas rata-rata: %d\n", hitungDiAtas(A, n, r))
	if panjang > 0 {
		fmt.Printf("Hujan berturut-turut terlama: %d hari (mulai hari ke-%d)\n", panjang, mulai)
	} else {
		fmt.Println("Tidak ada hari hujan")
	}
}
