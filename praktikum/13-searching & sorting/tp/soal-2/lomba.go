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
