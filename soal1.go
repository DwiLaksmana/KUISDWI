package main

import "fmt"

func rataRata(nilai [5]int, i int) float64 {
	if i == len(nilai) {
		return 0
	}
	return (float64(nilai[i]) / float64(len(nilai))) + rataRata(nilai, i+1)
}

func jumlahRemedial(nilai [5]int, i int) int {
	if i == len(nilai) {
		return 0
	}
	if nilai[i] < 65 {
		return 1 + jumlahRemedial(nilai, i+1)
	}
	return jumlahRemedial(nilai, i+1)
}

func main() {
	P := 7
	nilai := [5]int{70, 55, 80, 60, 90 + P}

	fmt.Printf("Rata-rata nilai kelas: %.2f\n", rataRata(nilai, 0))
	fmt.Println("Banyaknya mahasiswa remedial:", jumlahRemedial(nilai, 0))
	fmt.Println("Daftar mahasiswa yang harus remedial:")

	for i := 0; i < len(nilai); i++ {
		if nilai[i] < 65 {
			fmt.Printf("- Mahasiswa ke-%d dengan nilai: %d\n", i+1, nilai[i])
		}
	}
}

