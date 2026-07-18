package main
import "fmt"
const nmax int = 300
type peserta struct {
	nama, regu string
	poin int
}
type arr [nmax] peserta

func data(A *arr, n *int) {
	*n=0
	for *n < nmax {
		fmt.Scan(&A[*n].nama, &A[*n].regu, &A[*n].poin)
		if A[*n].nama == "none" && A[*n].regu == "none" && A[*n].poin == -1 {
			break
		}
		*n= *n + 1
	}
}

func decend(A *arr, n int) {
	for i:=0; i<n; i++ {
		idxMin:= i
		for j:= i+1; j<n; j++ {
			if A[j].poin > A[idxMin].poin {
				idxMin = j
			}
		}
		temp:= A[i]
		A[i]= A[idxMin]
		A[idxMin]= temp
	}
}

func cetak(A arr, n int) {
	for i:=0; i<n; i++ {
		if A[i].poin == 0 {
			fmt.Println(A[i].nama, A[i].regu, " ")
		}
	}
	for i:=0; i<n; i++ {
		fmt.Println(A[i].nama," ", A[i].regu," ", A[i].poin)
	}
}

func main() {
	var A arr
	var n int
	data(&A, &n)
	decend(&A, n)
	cetak(A, n)
}