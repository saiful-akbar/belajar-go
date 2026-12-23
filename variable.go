// Tugas:
// Buat program sederhana untuk menyimpan informasi transaksi penjualan dengan ketentuan:
// 1. Nama pelanggan menggunakan string.
// 2. Nomor invoice menggunakan string.
// 3. Total produk menggunakan int.
// 4. Total transaksi menggunakan float64.
// 5. Status pembayaran menggunakan bool.
// 6. Nama aplikasi menggunakan const.

// Contoh output yang diharapkan:
// === SALES INFORMATION ===
// Application: POS System
// Customer: Saiful
// Invoice: INV2612-00001
// Total Products: 3
// Grand Total: 450000
// Payment Status: true

package main

import "fmt"

func belajarVariabel()  {
	const appName string = "POS System"

	customer, invoice, totalProducts, paymentStatus := "Saiful", "INV2612-00001", 3, true
	
	var grandTotal float64 = 450000
	var discount float64 = 50000
	
	netTotal := grandTotal - discount

	paymentStatus = false

	fmt.Println("=== SALES INFORMATION ===")
	fmt.Println("Application:", appName)
	fmt.Println("Customer:", customer)
	fmt.Println("Invoice:", invoice)
	fmt.Println("Total Products:", totalProducts)
	fmt.Println("Grand Total:", grandTotal)
	fmt.Println("Payment Status:", paymentStatus)
	fmt.Println("Discount:", discount)
	fmt.Println("Net Total:", netTotal)
}