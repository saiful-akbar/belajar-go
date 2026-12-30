package fundamentals

import "fmt"

func SliceAppend() {

	/*
		Latihan 1 — Menambahkan satu produk

		1. Tambahkan "Monitor" menggunakan append().
		2. Cetak seluruh produk.
		3. Cetak jumlah produk menggunakan len().
	*/
	products := []string{
		"Laptop",
		"Mouse",
		"Keyboard",
	}

	products = append(products, "Monitor")

	fmt.Println("Latihan 1 — Menambahkan satu produk")
	fmt.Println(products)
	fmt.Println("Jumlah produk:", len(products))

	/*
		Latihan 2 — Menambahkan beberapa produk
		tambahkan seluruh produk tersebut ke products menggunakan satu pemanggilan append().
		Cetak hasil akhirnya.
	*/
	newProducts := []string{"Printer", "Scanner", "Webcam"}

	products = append(products, newProducts...)

	fmt.Println()
	fmt.Println("Latihan 2 — Menambahkan beberapa produk")
	fmt.Println("New Produk:", newProducts)
	fmt.Println("Produk:", products)

	/*
		Latihan 3 — Menggabungkan dua Slice
	*/
	warehouseA := []string{"Laptop", "Mouse"}
	warehouseB := []string{"Keyboard", "Monitor", "Printer"}

	allProducts := append(warehouseA, warehouseB...)

	fmt.Println()
	fmt.Println("Latihan 3 — Menggabungkan dua Slice")
	fmt.Println(allProducts)

	/*
		Latihan 4 — Memahami length dan capacity
	*/
	products4 := make([]string, 2, 5)

	products4[0] = "Laptop"
	products4[1] = "Mouse"

	fmt.Println()
	fmt.Println("Latihan 4 — Memahami length dan capacity")

	products4 = append(products4, "Keyboard")

	fmt.Println("Isi slice:", products4)
	fmt.Println("Jumlah produk:", len(products4))
	fmt.Println("Kapasitas produk:", cap(products4))

	products4 = append(products4, "Monitor")

	fmt.Println("Isi slice:", products4)
	fmt.Println("Jumlah produk:", len(products4))
	fmt.Println("Kapasitas produk:", cap(products4))

	products4 = append(products4, "Printer")

	fmt.Println("Isi slice:", products4)
	fmt.Println("Jumlah produk:", len(products4))
	fmt.Println("Kapasitas produk:", cap(products4))

	products4 = append(products4, "Mousepad")

	fmt.Println("Isi slice:", products4)
	fmt.Println("Jumlah produk:", len(products4))
	fmt.Println("Kapasitas produk:", cap(products4))

	/*
		Pertanyaan: Apakah capacity berubah setiap kali kita menambahkan elemen?
		Jawaban: Capacity tidak berubah selama jumlah elemen yang akan ditambahkan masih dapat ditampung oleh capacity saat ini. Jika jumlah elemen melebihi capacity yang tersedia, Go akan mengalokasikan underlying array baru dengan capacity yang mencukupi.
	*/

	/*
		Latihan 5 — Memahami underlying array
	*/
	fmt.Println()
	fmt.Println("Latihan 5 — Memahami underlying array")

	products5 := make([]string, 2, 5)
	products5[0] = "Laptop"
	products5[1] = "Mouse"

	fmt.Println("Produk:", products5)
	fmt.Println("Jumlah produk:", len(products5))

	otherProducts := products5
	otherProducts[0] = "Monitor"

	fmt.Println()
	fmt.Println("Produk:", products5)
	fmt.Println("Jumlah produk:", len(products5))
	fmt.Println("Produk lainnya:", otherProducts)

	otherProducts = append(otherProducts, "Keyboard")

	fmt.Println()
	fmt.Println("Produk:", products5)
	fmt.Println("Jumlah produk:", len(products5))
	fmt.Println("Produk lainnya:", otherProducts)
	fmt.Println("Jumlah produk lainnya:", len(otherProducts))

	otherProducts[1] = "Printer"

	fmt.Println()
	fmt.Println("Produk:", products5)
	fmt.Println("Produk lainnya:", otherProducts)

	/*
		Pertanyaan analisis:
		1. Mengapa perubahan elemen pertama terlihat pada kedua Slice?
		2. Mengapa penambahan elemen tidak mengubah len() pada products5?
		3. Mengapa perubahan elemen kedua setelah append() masih dapat terlihat pada products5?

		Jawaban:
		1. Saat membuat slice dari array atau slice lain GO tidak menyalin datanya. GO merujuk ke underlaying yang sama, sehingga perubahan lewat index bisa terlihat pada slice lain.
		2. Karena len() adalah properti slice header (descriptor) milik masing-masing variabel, bukan properti dari underlying array.
		3. Karena perubahan lewat index bisa terlihat pada slice lain dengan underlaying yang sama.
	*/
}
