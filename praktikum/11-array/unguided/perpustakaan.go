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
