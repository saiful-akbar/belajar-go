/*
	Latihan

	Studi kasus: Sistem Penjualan POS

	Buat program dengan ketentuan:
	Variabel -- Nilai
	productPrice -- 200000
	quantity -- 4
	stock -- 10
	discount -- 100000
	isLoggedIn -- true
	hasPermission -- true

	Ketentuan pengerjaan:
	1. Hitung grandTotal menggunakan operator perkalian.
	2. Hitung netTotal menggunakan operator pengurangan.
	3. Buat isStockAvailable untuk memeriksa apakah stok mencukupi.
	4. Buat canCreateSale menggunakan operator logika AND (&&).
	5. Buat remainingStock untuk menghitung sisa stok setelah transaksi.
	6. Tampilkan seluruh informasi transaksi.

	Hasil yang diharapkan:
	=== SALES INFORMATION ===
	Product Price: 200000
	Quantity: 4
	Stock: 10
	Discount: 100000
	Grand Total: 800000
	Net Total: 700000
	Stock Available: true
	Can Create Sale: true
	Remaining Stock: 6
*/

package fundamentals

import "fmt"

func OperatorAritmatika() {
	productPrice := 200000
	quantity := 4
	stock := 10
	discount := 100000
	isLoggedIn := true
	hasPermission := true

	// Hitung Total
	grandTotal := productPrice * quantity
	netTotal := grandTotal - discount

	// Periksa ketersediaan stok
	isStockAvailable := stock >= quantity

	// Periksa izin pembuatan penjualan
	canCreateSale := isLoggedIn && hasPermission && isStockAvailable

	// Hitung sisa stok
	remainingStock := stock - quantity

	fmt.Println("=== SALES INFORMATION ===")
	fmt.Println("Product Price:", productPrice)
	fmt.Println("Quantity:", quantity)
	fmt.Println("Stock:", stock)
	fmt.Println("Discount:", discount)
	fmt.Println("Grand Total:", grandTotal)
	fmt.Println("Net Total:", netTotal)
	fmt.Println("Stock Available:", isStockAvailable)
	fmt.Println("Can Create Sale:", canCreateSale)
	fmt.Println("Remaining Stock:", remainingStock)
}
