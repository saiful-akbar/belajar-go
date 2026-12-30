package fundamentals

import "fmt"

/*
Mengakses dan Mengubah Elemen Slice
*/
func SliceAccessAndUpdate() {

	/*
		Latihan 1 — Mengakses Elemen Slice

		Ketentuan:
		1. Tampilkan produk pada index 0.
		2. Tampilkan produk pada index 2.
		3. Tampilkan produk pada index 4.
		4. Tampilkan jumlah seluruh produk menggunakan len().
	*/
	fmt.Println("Latihan 1 — Mengakses Elemen Slice")

	productNames := []string{
		"Laptop",
		"Mouse",
		"Keyboard",
		"Monitor",
		"Printer",
	}

	fmt.Println("Produk pada index 0:", productNames[0])
	fmt.Println("Produk pada index 2:", productNames[2])
	fmt.Println("Produk pada index 4:", productNames[4])
	fmt.Println("Jumlah produk:", len(productNames))

	/*
		Latihan 2 — Mengubah Elemen Slice

		Ketentuan:
		1. Tampilkan seluruh harga sebelum perubahan.
		2. Ubah harga pada index 1 menjadi 275000.
		3. Ubah harga pada index 3 menjadi 3200000.
		4. Tampilkan seluruh harga setelah perubahan.
	*/
	fmt.Println()
	fmt.Println("Latihan 2 — Mengubah Elemen Slice")

	productPrices := []int{
		15000000,
		250000,
		150000,
		3000000,
		1200000,
	}

	fmt.Println("Harga sebelum perubahan:", productPrices)

	productPrices[1] = 275000
	productPrices[3] = 3200000

	fmt.Println("Harga setelah perubahan:", productPrices)

	/*
		Latihan 3 — Mengakses Elemen Pertama dan Terakhir

		Ketentuan:
		1. Ambil produk pertama.
		2. Ambil produk terakhir.
		3. Gunakan len() untuk mendapatkan index terakhir.
		4. Tampilkan kedua produk tersebut.
	*/
	fmt.Println()
	fmt.Println("Latihan 3 — Mengakses Elemen Pertama dan Terakhir")

	firstProduct := productNames[0]
	lastProduct := productNames[len(productNames)-1]

	fmt.Println("Produk pertama:", firstProduct)
	fmt.Println("Produk terakhir:", lastProduct)

	/*
		Latihan 4 — Iterasi Slice Menggunakan Range

		Ketentuan:
		1. Tampilkan index dan jumlah stok setiap produk.
		2. Gunakan range.
		3. Tampilkan seluruh data dengan format:
	*/
	productStocks := []int{
		10,
		25,
		15,
		8,
		30,
	}

	fmt.Println()
	fmt.Println("Latihan 4 — Iterasi Slice Menggunakan Range")

	for index, productStock := range productStocks {
		fmt.Printf("Index: %d | Stock: %d\n", index, productStock)
	}

	/*
		Latihan 5 — Memperbarui Stok Menggunakan Range

		Ketentuan:
		1. Tampilkan seluruh stok sebelum perubahan.
		2. Tambahkan stok setiap produk sebanyak 5.
		3. Gunakan range.
		4. Jangan menggunakan append().
		5. Tampilkan seluruh stok setelah perubahan.

		Perhatikan bahwa perubahan harus benar-benar terjadi pada Slice asli, bukan hanya pada variabel sementara.
	*/
	fmt.Println()
	fmt.Println("Latihan 5 — Memperbarui Stok Menggunakan Range")

	fmt.Println("Stok sebelum perubahan:", productStocks)

	for index := range productStocks {
		productStocks[index] += 5
	}

	fmt.Println("Stok sesudah perubahan:", productStocks)

	/*
		Latihan 6 — Validasi Index

		Ketentuan:
		1. Periksa apakah index tersedia.
		2. Jika tersedia, tampilkan nama produk.
		3. Jika tidak tersedia, tampilkan pesan bahwa index tidak tersedia.
		4. Uji program dengan nilai index berikut secara bergantian:
			- 0
			- 2
			- 5
			- -1

		Pastikan program tidak mengalami panic.
	*/
	fmt.Println()
	fmt.Println("Latihan 6 — Validasi Index")

	productNames2 := []string{
		"Laptop",
		"Mouse",
		"Keyboard",
	}

	indexes := []int{0, 2, 5, -1}

	for _, index := range indexes {
		if index >= 0 && index < len(productNames2) {
			fmt.Printf("Index %d tersedia: %s\n", index, productNames2[index])
		} else {
			fmt.Printf("Index %d tidak tersedia \n", index)
		}
	}

	/*
		Latihan 7 — Studi Kasus POS/Inventory

		Ketentuan:
		1. Tampilkan seluruh produk beserta stoknya.
		2. Tampilkan produk pertama beserta stoknya.
		3. Tampilkan produk terakhir beserta stoknya.
		4. Ubah stok Mouse menjadi 40.
		5. Ubah stok Monitor menjadi 20.
		6. Tambahkan stok seluruh produk sebanyak 5 menggunakan range.
		7. Tampilkan seluruh produk beserta stok setelah perubahan.

		Catatan: Gunakan index yang sama untuk mengakses productNames dan productStocks, karena kedua Slice tersebut mempunyai hubungan posisi data.
	*/
	fmt.Println()
	fmt.Println("Latihan 7 — Studi Kasus POS/Inventory")

	productNames3 := []string{
		"Laptop",
		"Mouse",
		"Keyboard",
		"Monitor",
		"Printer",
	}

	productStocks3 := []int{
		10,
		25,
		15,
		8,
		30,
	}

	// 1. Tampilkan seluruh produk beserta stoknya.
	for index, name := range productNames3 {
		if index < len(productStocks3) {
			fmt.Printf("Produk: %s - Stok: %d\n", name, productStocks3[index])
		} else {
			fmt.Printf("Produk: %s - Stok: %d\n", name, 0)
		}
	}

	fmt.Println()

	// Tampilkan produk pertama beserta stoknya.
	fmt.Printf("Produk pertama: %s - Stok: %d\n", productNames3[0], productStocks3[0])

	// Tampilkan produk terakhir beserta stoknya.
	if len(productStocks3) >= len(productNames3) {
		fmt.Printf("Produk terakhir: %s - Stok: %d\n", productNames3[len(productNames3)-1], productStocks3[len(productNames3)-1])
	} else {
		fmt.Printf("Produk terakhir: %s - Stok: %d\n", productNames3[len(productNames3)-1], 0)
	}

	// Ubah stok Mouse menjadi 40.
	productStocks3[1] = 40

	// Ubah stok Monitor menjadi 20.
	productStocks3[3] = 20

	// Tambahkan stok seluruh produk sebanyak 5 menggunakan range.
	for productStockIndex := range productStocks3 {
		productStocks3[productStockIndex] += 5
	}

	// Tampilkan seluruh produk beserta stok setelah perubahan.
	fmt.Println()
	fmt.Println("Stok produk setelah perubahan")

	for index, name := range productNames3 {
		if index < len(productStocks3) {
			fmt.Printf("Produk: %s - Stok: %d\n", name, productStocks3[index])
		} else {
			fmt.Printf("Produk: %s - Stok: %d\n", name, 0)
		}
	}
}
