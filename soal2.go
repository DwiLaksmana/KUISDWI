package main

import "fmt"

func totalToko(penjualan [3]int, hari int) int {
	if hari == len(penjualan) {
		return 0
	}
	return penjualan[hari] + totalToko(penjualan, hari+1)
}

func main() {
	P := 7
	data := [3][3]int{
		{5, 7, 6},     
		{8, 4, 9},      
		{3, 10 + P, 5}, 
	}
 
	tokoTerbaik := 1
	maxPenjualan := totalToko(data[0], 0)

	for i := 0; i < len(data); i++ {
		total := totalToko(data[i], 0)
		status := "Baik"
		if total < 20 {
			status = "Perlu Evaluasi"
		}

		fmt.Printf("Toko %d -> Total: %d | Status: %s\n", i+1, total, status)

		if total > maxPenjualan {
			maxPenjualan = total
			tokoTerbaik = i + 1
		}
	}

	fmt.Printf("\nPenerima penghargaan: Toko %d (Total penjualan: %d)\n", tokoTerbaik, maxPenjualan)
}
