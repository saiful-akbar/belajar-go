package fundamentals

/*
	Belajar menghapus slice.
*/

import "fmt"

func remove(slices []string, index int) []string  {
	if (index < 0 || index >= len(slices)) {
		return slices;
	}

	return append(slices[:index], slices[index+1:]...)
}

func SliceRemove() {

	/*
		Level 1 — Basic: Menghapus Elemen Berdasarkan Index
	*/
	fmt.Println("Level 1 — Basic: Menghapus Elemen Berdasarkan Index")

	/*
		Latihan 1 — Menghapus Produk Pertama

		Ketentuan:
		1. Tampilkan seluruh produk sebelum penghapusan.
		2. Hapus produk pada index 0.
		3. Tampilkan seluruh produk setelah penghapusan.
		4. Tampilkan panjang Slice sebelum dan sesudah penghapusan.
	*/
	fmt.Println()
	fmt.Println("Latihan 1 — Menghapus Produk Pertama")

	products := []string{
		"Laptop",
		"Mouse",
		"Keyboard",
		"Monitor",
		"Printer",
	}

	fmt.Println("Produk sebelum dihapus:", products)

	index := 3

	if index >= 0 && index < len(products) {
		products = remove(products, index)

		fmt.Println("Produk setelah dihapus:", products)
	} else {
		fmt.Println("Index tidak tersedia pada slice products!")
	}
}
