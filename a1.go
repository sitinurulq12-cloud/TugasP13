package main

import "fmt"

func main() {
	M := [3][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	for i := 0; i < len(M); i++ {
		for j := 0; j < len(M[i]); j++ {
			fmt.Printf("%d ", M[i][j])
		}
		fmt.Println()
	}

	for j := 0; j < len(M[0]); j++ {
		total := 0
		for i := 0; i < len(M); i++ {
			total += M[i][j]
		}
		fmt.Println("Total:", total)
	}

	maks, min := M[0][0], M[0][0]
	for i := 0; i < len(M); i++ {
		for j := 0; j < len(M[i]); j++ {
			if M[i][j] > maks {
				maks = M[i][j]
			}
			if M[i][j] < min {
				min = M[i][j]
			}
		}
	}
	fmt.Println("Max:", maks)
	fmt.Println("Min:", min)

	a := [2][2]int{{1, 2}, {3, 4}}
	b := [2][2]int{{5, 6}, {7, 8}}
	var c [2][2]int
	for i := range a {
		for j := range a[i] {
			c[i][j] = a[i][j] + b[i][j]
		}
	}
	fmt.Println("C:", c)

	A := [3][3]int{{80, 75, 90}, {85, 88, 92}, {90, 82, 85}}
	for i := 0; i < len(A); i++ {
		for j := 0; j < len(A[i]); j++ {
			fmt.Printf("%d ", A[i][j])
		}
		fmt.Println()

	}

	total := 0
	for i := 0; i < len(A); i++ {
		for j := 0; j < len(A[i]); j++ {
			total += A[i][j]
		}
	}
	fmt.Println("Total:", total)

	maks, min = A[0][0], A[0][0]
	for i := 0; i < len(A); i++ {
		for j := 0; j < len(A[i]); j++ {
			if A[i][j] > maks {
				maks = A[i][j]
			}
			if A[i][j] < min {
				min = A[i][j]
			}
		}
	}
	fmt.Println("Max:", maks)
	fmt.Println("Min:", min)
}
