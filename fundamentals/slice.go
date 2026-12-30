package fundamentals

import "fmt"

func Slices() {

	// Latihan 1 — Deklarasi Slice
	productNames := []string{
		"Laptop",
		"Mouse",
		"Keyboard",
		"Monitor",
		"Printer",
	}

	fmt.Println("Latihan 1 — Deklarasi Slice")
	fmt.Println(productNames)

	// Latihan 2 — Nil Slice
	var productCategories []string

	fmt.Println()
	fmt.Println("Latihan 2 — Nil Slice")
	fmt.Println(productCategories)
	fmt.Println("Length:", len(productCategories))
	fmt.Println("Capacity:", cap(productCategories))
	fmt.Println("Is nul:", productCategories == nil)

	// Latihan 3 — Menggunakan make()
	productStocks := make([]int, 3, 8)

	fmt.Println()
	fmt.Println("Latihan 3 — Menggunakan make()")
	fmt.Println(productStocks)
	fmt.Println("Length:", len(productStocks))
	fmt.Println("Capacity:", cap(productStocks))

	// Latihan 4 — Memahami Zero Value
	productPrices := make([]float64, 5, 10)

	fmt.Println()
	fmt.Println("Latihan 4 — Memahami Zero Value")
	fmt.Println(productPrices)

	// Latihan 5 — Analisis Konsep
	// Jawab pertanyaan berikut berdasarkan pemahamanmu:
	// 1. Apa perbedaan utama antara Array dan Slice dalam Go?
	// 2. Mengapa len() dan cap() dapat menghasilkan nilai berbeda?
	// 3. Jika sebuah Slice memiliki len = 3 dan cap = 10, apakah kita dapat langsung mengakses slice[5]? Jelaskan alasannya.
	// 4. Apa perbedaan Nil Slice dengan Slice yang dibuat menggunakan make([]int, 0)?
	// 5. Mengapa Go menyediakan make() jika kita sudah bisa membuat Slice menggunakan []int{}?

	// Jawaban:
	// 1. array: Ukuran tetap, panjang nilai dideklarasikan diawal. slice: Ukuran fleksibel, panjang nilai tidak perlu dideklarasikan diawal.
	// 2. Karena len hanya menampilkan nilai yang terisi pada slice sedangkan cap kapasias yang dimiliki pada slice. contoh: make([]int, 3, 5) len = 3 cap = 5.
	// 3. Tidak bisa, karena index ke 5 belum memiliki nilai.
	// 4. menggunakan make([]int, 0) akan membuat array slice kosong, sedangkan nill slice sama sekali tidak memiliki array.
	// 5. Agar mudah mendefinisikan kapasitas pada slice.
}
