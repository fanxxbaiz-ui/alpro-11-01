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
