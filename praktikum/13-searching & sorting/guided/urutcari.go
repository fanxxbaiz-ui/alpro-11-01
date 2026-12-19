package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Print("Data terurut:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()
}

func insertionSortAsc(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		key := A[i]
		j := i - 1
		for j >= 0 && A[j] > key {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = key
	}
}

func binarySearch(A arrInt, n int, x int, langkah *int) int {
	kiri := 0
	kanan := n - 1
	*langkah = 0

	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		*langkah++

		if A[tengah] == x {
			return tengah
		} else if A[tengah] < x {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	return -1
}

func main() {
	var n, q int
	var A arrInt

	fmt.Scan(&n)
	inputData(&A, n)
	insertionSortAsc(&A, n)
	printData(A, n)

	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		var x, langkah int
		fmt.Scan(&x)

		idx := binarySearch(A, n, x, &langkah)
		if idx != -1 {
			fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", x, idx, langkah)
		} else {
			fmt.Printf("%d tidak ditemukan (%d langkah)\n", x, langkah)
		}
	}
}
