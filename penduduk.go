package main
import "fmt"
const nmax int = 100
type penduduk struct {
	nama, asal string
	tahun int
}
type tabPenduduk [nmax] penduduk

func data(A *tabPenduduk, n *int) {
	if *n > nmax {
		*n = nmax
	}
	for i:=0; i< *n; i++ {
		fmt.Scan(&A[i].nama, &A[i].tahun, &A[i].asal)
	}
}

func cari(A tabPenduduk, n, x int) {
	count:=0
	var idx int
	for i:=0; i<n; i++ {
		if A[i].tahun == x {
			idx = i
			fmt.Println(A[i].nama)
			fmt.Println(A[i].tahun)
			fmt.Println(A[i].asal)
			count++
		}
	}
	if count == 0 {
		fmt.Println("Data tidak ditemukan")
	} else {
		fmt.Println("ditemukan di index- ", idx)
	}
}

func main() {
	var A tabPenduduk
	var n, x int
	fmt.Scan(&n)
	data(&A, &n)
	fmt.Scan(&x)
	cari(A, n, x)
}