package fundamentals

import "fmt"

var productPrices = [5]int{
	15000,
	18000,
	20000,
	28000,
	12000,
}

// Latihan 1 — Basic Array
// Buat array bernama productPrices dengan 5 elemen bertipe int.

// Isi dengan harga produk berikut:
// Index Produk  Harga
// 0     Beras   15000
// 1     Gula    18000
// 2     Minyak  20000
// 3     Telur   28000
// 4     Kopi    12000

// Ketentuan:
// 1. Deklarasikan dan inisialisasikan array.
// 2. Tampilkan seluruh isi array.
// 3. Tampilkan harga produk pada index 2.
// 4. Tampilkan jumlah elemen menggunakan len().

func latihan1() {
	fmt.Println("Latihan 1 — Basic Array")

	fmt.Println(productPrices)
	fmt.Println(productPrices[2])
	fmt.Println(len(productPrices))
}

// Latihan 2 — Manipulasi Array
// Lanjutkan menggunakan array productPrices dari latihan pertama.

// Ketentuan:
// 1. Ubah harga pada index 0 menjadi 16000.
// 2. Ubah harga pada index 3 menjadi 30000.
// 3. Tampilkan kembali seluruh isi array.
// 4. Tampilkan harga terbaru pada index 0 dan 3.

func latihan2() {
	fmt.Println("")
	fmt.Println("Latihan 2 — Manipulasi Array")

	productPrices[0] = 16000
	productPrices[3] = 30000

	fmt.Println(productPrices)
	fmt.Println(productPrices[0], productPrices[3])
}

// Latihan 3 — Iterasi Array
// Ketentuan:
// 1. Gunakan range untuk menampilkan index dan stok masing-masing produk.
// 2. Tampilkan hanya nilai stok tanpa index.
// 3. Hitung total seluruh stok menggunakan looping.
// 4. Hitung jumlah produk yang memiliki stok lebih dari 0.

func latihan3() {
	fmt.Println("")
	fmt.Println("Latihan 3 — Iterasi Array")

	productStocks := [5]int{10, 25, 15, 0, 30}

	// 1. Menggunakan range untuk menampilkan index dan stok masing-masing produk.
	for index, stock := range productStocks {
		fmt.Println(index, stock)
	}

	fmt.Println("")

	// 2. Menampilkan hanya nilai stok tanpa index.
	for _, stock := range productStocks {
		fmt.Println(stock)
	}

	fmt.Println("")

	// 3. Hitung total seluruh stok menggunakan looping.
	var totalStock int

	for _, stock := range productStocks {
		totalStock += stock
	}

	fmt.Println("Total Stok:", totalStock)
	fmt.Println("")

	// 4. Hitung jumlah produk yang memiliki stok lebih dari 0.
	var totalProduct int

	for _, stock := range productStocks {
		if stock > 0 {
			totalProduct++
		}
	}

	fmt.Println("Total Produk:", totalProduct)
}

// Latihan 4 — Kasus POS
// Buat simulasi sederhana perhitungan total harga barang menggunakan dua array:
// - productPrices: [10000, 15000, 20000]
// - productQuantities: [2, 3, 1]

// Ketentuan:
// 1. Hitung subtotal setiap produk (harga × quantity).
// 2. Tampilkan subtotal setiap produk.
// 3. Hitung grand total seluruh produk.
// 4. Tampilkan grand total.

func latihan4() {
	fmt.Println("")
	fmt.Println("Latihan 4 — Kasus POS")
	fmt.Println("")

	productPrices := [3]int{10000, 15000, 20000}
	productQuantities := [3]int{2, 3, 1}

	var grandTotal int

	for index, price := range productPrices {
		subtotal := price * productQuantities[index]
		grandTotal += subtotal

		fmt.Println("Product", index+1)
		fmt.Println("Harga:", price)
		fmt.Println("Quantity:", productQuantities[index])
		fmt.Println("Subtotal:", subtotal)

		fmt.Println("")
	}

	fmt.Println("Grand Total:", grandTotal)
}

func Array() {
	latihan1()
	latihan2()
	latihan3()
	latihan4()
}
