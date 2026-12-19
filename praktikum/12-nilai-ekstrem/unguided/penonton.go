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
