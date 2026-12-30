package fundamentals

import "fmt"

func Looping() {
	// Latihan 1 — Basic For
	// Buat perulangan untuk menampilkan angka 1 sampai 10.

	fmt.Println("Latihan 1 — Basic For")

	for i := 1; i <= 10; i++ {
		fmt.Println(i)
	}

	// Latihan 2 — For sebagai While
	// Buat simulasi pengurangan stok.
	// Ketentuan:
	// - Stok awal = 5.
	// - Setiap iterasi mengurangi stok sebanyak 1.
	// - Tampilkan stok setiap iterasi.
	// - Jika stok habis, tampilkan "Stock habis".

	fmt.Println("")
	fmt.Println("Latihan 2 — For sebagai While")

	stock := 5

	for stock > 0 {
		fmt.Println("Stok:", stock)
		stock--
	}

	fmt.Println("Stok habis.")

	// Latihan 3 — Range
	// Ketentuan:
	// - Iterasi seluruh produk menggunakan range.
	// - Tampilkan index dan nama produk.
	// - Tampilkan hanya nama produk pada iterasi kedua (gunakan _ untuk index).

	fmt.Println("")
	fmt.Println("Latihan 3 — Range")

	products := []string{
		"Laptop",
		"Mouse",
		"Keyboard",
		"Monitor",
		"Printer",
	}

	for index, product := range products {
		fmt.Println(index, product)
	}

	fmt.Println("")

	for _, product := range products {
		fmt.Println(product)
	}

	// Latihan 4 — Break dan Continue
	// Ketentuan:
	// - Lewati stok yang bernilai 0 menggunakan continue.
	// - Tampilkan stok yang tersedia.
	// - Hentikan perulangan jika menemukan stok bernilai 15 menggunakan break.

	fmt.Println("")
	fmt.Println("Latihan 4 — Break dan Continue")

	stocks := []int{10, 5, 0, 15, 0, 8}

	for _, stock := range stocks {
		if stock == 0 {
			continue
		}

		fmt.Println("Stok tersedia:", stock)

		if stock == 15 {
			break
		}
	}

	// Latihan 5 — Nested Loop
	// Ketentuan:
	// - Iterasi seluruh transaksi.
	// - Tampilkan nomor transaksi.
	// - Tampilkan seluruh produk pada setiap transaksi.
	// - Tampilkan nomor urut produk pada setiap transaksi.

	fmt.Println()
	fmt.Println("Latihan 5 — Nested Loop")

	transactions := [][]string{
		{"Laptop", "Mouse", "Keyboard"},
		{"Monitor", "Printer"},
		{"Flashdisk", "Harddisk", "Webcam"},
	}

	for transactionNumber, products := range transactions {
		if transactionNumber > 0 {
			fmt.Println()
		}

		fmt.Println("Transaksi", transactionNumber+1)

		for productIndex, product := range products {
			fmt.Println(productIndex+1, product)
		}
	}
}
