package main

import "fmt"

const NMAX = 20

type stasiun struct {
	kodeStasiun, totalAQI, jmlBacaan int
	lokasi                           string
	rataAQI                          float64
}
type tabStasiun [NMAX]stasiun

func inputData(T *tabStasiun, n int) {
	for i := 0; i < n; i++ {
		var s stasiun
		fmt.Scan(&s.kodeStasiun, &s.lokasi)
		for x := 0; ; {
			fmt.Scan(&x)
			if x == -1 {
				break
			}
			s.totalAQI += x
			s.jmlBacaan++
		}
		if s.jmlBacaan > 0 {
			s.rataAQI = float64(s.totalAQI) / float64(s.jmlBacaan)
		}
		T[i] = s
	}
}

func kategori(aqi float64) string {
	switch {
	case aqi >= 300:
		return "Berbahaya"
	case aqi >= 200:
		return "Sangat_Tidak_Sehat"
	case aqi >= 150:
		return "Tidak_Sehat"
	case aqi >= 100:
		return "Tidak_Sehat_Sensitif"
	case aqi >= 50:
		return "Sedang"
	default:
		return "Baik"
	}
}

func insertionSort(T *tabStasiun, n int) {
	for i := 1; i < n; i++ {
		temp, j := T[i], i-1
		for j >= 0 && (T[j].rataAQI < temp.rataAQI || (T[j].rataAQI == temp.rataAQI && T[j].kodeStasiun > temp.kodeStasiun)) {
			T[j+1], j = T[j], j-1
		}
		T[j+1] = temp
	}
}

func cetakLaporan(T tabStasiun, n int) {
	fmt.Println("Laporan Kualitas Udara Kota Bandung")
	for i := 0; i < n; i++ {
		fmt.Printf("%d. %d %s: AQI rata-rata %.2f (%s)\n", i+1, T[i].kodeStasiun, T[i].lokasi, T[i].rataAQI, kategori(T[i].rataAQI))
	}
}

func prosesQuery(T tabStasiun, n, q int) {
	fmt.Println("Hasil Pencarian")
	for i := 0; i < q; i++ {
		var cari int
		fmt.Scan(&cari)
		idx := -1
		for j := 0; j < n; j++ {
			if T[j].kodeStasiun == cari {
				idx = j
				break
			}
		}
		if idx != -1 {
			s := T[idx]
			fmt.Printf("%d %s: Total AQI %d dari %d bacaan, Rata-rata %.2f (%s)\n", s.kodeStasiun, s.lokasi, s.totalAQI, s.jmlBacaan, s.rataAQI, kategori(s.rataAQI))
		} else {
			fmt.Printf("%d: Kode stasiun tidak ditemukan\n", cari)
		}
	}
}

func main() {
	var n, q int
	var T tabStasiun
	fmt.Scan(&n, &q)
	if n > NMAX {
		n = NMAX
	}
	inputData(&T, n)
	insertionSort(&T, n)
	cetakLaporan(T, n)
	prosesQuery(T, n, q)
}
