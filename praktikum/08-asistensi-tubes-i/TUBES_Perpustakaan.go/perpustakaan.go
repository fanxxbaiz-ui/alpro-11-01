package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const (
	BatasHariPeminjaman = 7
	DendaPerBukuPerHari = 1000
	MaksimumDenda       = 50000
)

type Peminjam struct {
	Nama          string
	JumlahBuku    int
	LamaPinjam    int
	HariTerlambat int
	Denda         int
}

func hitungDenda(p Peminjam) Peminjam {
	if p.LamaPinjam > BatasHariPeminjaman {
		p.HariTerlambat = p.LamaPinjam - BatasHariPeminjaman
		dendaMentah := p.HariTerlambat * p.JumlahBuku * DendaPerBukuPerHari

		if dendaMentah > MaksimumDenda {
			p.Denda = MaksimumDenda
		} else {
			p.Denda = dendaMentah
		}
	} else {
		p.HariTerlambat = 0
		p.Denda = 0
	}
	return p
}

func formatRupiah(angka int) string {
	// Format sederhana pemisah ribuan dengan titik
	s := fmt.Sprintf("%d", angka)
	if len(s) <= 3 {
		return "Rp" + s
	}

	var bagian []string
	for len(s) > 3 {
		bagian = append([]string{s[len(s)-3:]}, bagian...)
		s = s[:len(s)-3]
	}
	bagian = append([]string{s}, bagian...)
	return "Rp" + strings.Join(bagian, ".")
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	var jumlahPeminjam int
	fmt.Print("Masukkan jumlah peminjam: ")
	fmt.Scanln(&jumlahPeminjam)

	if jumlahPeminjam <= 0 {
		fmt.Println("Jumlah peminjam harus lebih dari 0.")
		return
	}

	daftarPeminjam := make([]Peminjam, 0, jumlahPeminjam)
	totalPeminjamTerlambat := 0
	akumulasiDenda := 0

	for i := 0; i < jumlahPeminjam; i++ {
		fmt.Printf("\n--- Data Peminjam ke-%d ---\n", i+1)

		fmt.Print("Nama peminjam: ")
		nama, _ := reader.ReadString('\n')
		nama = strings.TrimSpace(nama)

		var jumlahBuku int
		fmt.Print("Jumlah buku: ")
		fmt.Scanln(&jumlahBuku)

		var lamaPinjam int
		fmt.Print("Lama peminjaman (hari): ")
		fmt.Scanln(&lamaPinjam)

		p := Peminjam{
			Nama:       nama,
			JumlahBuku: jumlahBuku,
			LamaPinjam: lamaPinjam,
		}

		hasil := hitungDenda(p)
		daftarPeminjam = append(daftarPeminjam, hasil)

		if hasil.HariTerlambat > 0 {
			totalPeminjamTerlambat++
		}
		akumulasiDenda += hasil.Denda
	}

	// Output rincian tiap peminjam
	fmt.Println("\n========================================")
	fmt.Println("RINCIAN KETERLAMBATAN & DENDA PEMINJAM")
	fmt.Println("========================================")

	for i, p := range daftarPeminjam {
		status := "Tepat Waktu"
		if p.HariTerlambat > 0 {
			status = fmt.Sprintf("Terlambat %d hari", p.HariTerlambat)
		}

		fmt.Printf("%d. %s | Buku: %d | Lama: %d hari | Status: %s | Denda: %s\n",
			i+1, p.Nama, p.JumlahBuku, p.LamaPinjam, status, formatRupiah(p.Denda))
	}

	// Output ringkasan akhir
	fmt.Println("----------------------------------------")
	fmt.Printf("Total Peminjam Terlambat : %d orang\n", totalPeminjamTerlambat)
	fmt.Printf("Akumulasi Seluruh Denda  : %s\n", formatRupiah(akumulasiDenda))
	fmt.Println("========================================")
}
