package main

import "fmt"

func tabungan(n int) (int, int) {

	if n <= 0 {
		return 0, 0
	}
	if n == 1 {
		return 1, 0
	}

	ganjilSebelumnya, genapSebelumnya := tabungan(n - 1)

	if n%2 != 0 {
		return n + ganjilSebelumnya, genapSebelumnya
	}
	return ganjilSebelumnya, (2 * n) + genapSebelumnya
}

func main() {
	P := 0
	n := 5 + P

	totalGanjil, totalGenap := tabungan(n)
	totalKeseluruhan := totalGanjil + totalGenap

	fmt.Printf("Rincian tabungan Dina selama %d hari:\n", n)
	fmt.Printf("- Total tabungan hari ganjil : %d koin\n", totalGanjil)
	fmt.Printf("- Total tabungan hari genap  : %d koin\n", totalGenap)
	fmt.Printf("- Total seluruh koin         : %d koin\n", totalKeseluruhan)
}
