package main

import "fmt"

/*STUDI KASUS - Sistem Tarif Parkir (Aturan Bercabang)
Aturan Dasar:
	.Tarif dasar: Rp5.000 untuk 2 jam pertama
	·Jam ke-3 dan seterusnya: Rp2.000/jam
	·Jika member:
		Diskon 50% jika durasi ≤ 5 jam
		Diskon 30% jika durasi > 5 jam
	·Jika hari libur: Tambah biaya Rp3.000 (flat)
*/

func kalkulasiTarifParkir(durasi int, member bool, hariLibur bool) int {
	// Inisialisasi tarif
	tarifDasar := 5000
	tarifPerJam := 2000
	biayaHariLibur := 3000
	totalFee := 0

	// Hitung tarif dasar dan tarif per jam
	if durasi <= 2 {
		totalFee = tarifDasar
	} else {
		totalFee = tarifDasar + (durasi-2)*tarifPerJam
	}

	// Hitung diskon untuk member
	if member {
		if durasi <= 5 {
			totalFee = int(float32(totalFee) * 0.50) // Diskon 50%
		} else {
			totalFee = int(float32(totalFee) * 0.70) // Diskon 30%
		}
	}

	// Tambah biaya hari libur jika berlaku
	if hariLibur {
		totalFee += biayaHariLibur
	}

	return totalFee
}

func main() {
	// Variabel untuk menyimpan input
	var durasiParkir int
	var member bool
	var hariLibur bool

	fmt.Println("Challenge | Studi Kasus Sistem Tarif Parkir")

	// Contoh penggunaan fungsi kalkulasiTarifParkir dengan soal:
	// Seseorang parkir selama 4 jam, bukan member, dan bukan hari libur. Berapa tarif parkir totalnya?
	durasiParkir = 4
	member = false
	hariLibur = false
	biaya := kalkulasiTarifParkir(durasiParkir, member, hariLibur)
	fmt.Printf("\nDurasi: %d jam, Member: %t, Hari Libur: %t => Biaya Parkir: Rp%d\n", durasiParkir, member, hariLibur, biaya) // Output: Rp9000

	// Seseorang parkir selama 2 jam, member, tetapi hari libur. Berapa total biaya akhirnya?
	durasiParkir = 2
	member = true
	hariLibur = true
	biaya = kalkulasiTarifParkir(durasiParkir, member, hariLibur)
	fmt.Printf("\nDurasi: %d jam, Member: %t, Hari Libur: %t => Biaya Parkir: Rp%d\n", durasiParkir, member, hariLibur, biaya) // Output: Rp5500
}
