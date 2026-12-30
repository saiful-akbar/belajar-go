/*
	Studi kasus: Validasi dan pemrosesan transaksi penjualan.

	Tugas A — Menggunakan if dan else
	Buat pemeriksaan login:
	- Jika isLoggedIn == true, tampilkan User sudah login.
	- Jika false, tampilkan User belum login.

	Tugas B — Menggunakan if, else if, dan else
	Buat pemeriksaan stok:
	- Jika stok lebih besar atau sama dengan jumlah pembelian, tampilkan Stok mencukupi.
	- Jika stok lebih dari 0 tetapi kurang dari jumlah pembelian, tampilkan Stok tidak mencukupi.
	- Jika stok 0, tampilkan Stok habis.

	Tugas C — Menggunakan operator logika dan if
	Buat variabel: canCreateSale := isLoggedIn && hasPermission && stock >= quantity

	Kemudian:
	- Jika canCreateSale bernilai true, tampilkan Transaksi dapat diproses.
	- Jika false, tampilkan Transaksi tidak dapat diproses.

	Tugas D — Menggunakan switch
	Periksa paymentStatus dengan kemungkinan:
	Nilai	Output
	"""paid"""	Pembayaran lunas
	"""partial"""	Pembayaran sebagian
	"""unpaid"""	Belum ada pembayaran
	Selain itu	Status tidak dikenal

	Tugas E — Bonus
	Hitung total transaksi: grandTotal := productPrice * quantity
	Kemudian tentukan kategori transaksi:
	Grand Total	Kategori
	>= 1.000.000	Transaksi besar
	>= 500.000	Transaksi menengah
	Di bawah 500.000	Transaksi kecil

	Gunakan if, else if, dan else.

	Kriteria review
	Saya akan memeriksa:
	1. Ketepatan penggunaan if, else if, dan else.
	2. Ketepatan penggunaan switch.
	3. Urutan dan logika pemeriksaan kondisi.
	4. Penggunaan operator logika.
	5. Kerapian struktur kode dan fungsi.

	Petunjuk: Kerjakan dalam satu file main.go, lalu kirimkan kode lengkapnya. Tidak perlu menyalin contoh kode saya secara persis. Tujuannya adalah melatih kemampuan menyusun logika sendiri.
*/

package fundamentals

import "fmt"

func ControlFlow() {
	productPrice := 200000
	quantity := 4
	stock := 10
	isLoggedIn := true
	hasPermission := true
	paymentStatus := "partial"

	// A. Pemeriksaan login
	if isLoggedIn {
		fmt.Println("User sudah login")
	} else {
		fmt.Println("User belum login")
	}

	// B. Pemeriksaan stok
	if stock >= quantity {
		fmt.Println("Stok mencukupi")
	} else if stock > 0 && stock < quantity {
		fmt.Println("Stok tidak mencukupi")
	} else {
		fmt.Println("Stok habis")
	}

	// C. Validasi transaksi
	canCreateSale := isLoggedIn && hasPermission && stock >= quantity

	if canCreateSale {
		fmt.Println("Transaksi dapat diproses.")
	} else {
		fmt.Println("Transaksi tidak dapat diproses.")
	}

	// D. Pemeriksaan status pembayaran.
	switch paymentStatus {
	case "paid":
		fmt.Println("Pembayaran lunas.")
	case "partial":
		fmt.Println("Pembayaran sebagian.")
	case "unpaid":
		fmt.Println("Belum ada pembayaran.")
	default:
		fmt.Println("Status tidak dikenal.")
	}

	// E. Menentukan kategori transaksi.
	grandTotal := productPrice * quantity

	if grandTotal >= 1000000 {
		fmt.Println("Transaksi besar.")
	} else if grandTotal >= 500000 {
		fmt.Println("Transaksi menengah.")
	} else {
		fmt.Println("Transaksi kecil")
	}
}
