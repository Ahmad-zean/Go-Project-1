package main
import "fmt"

func main() {
	var waktuMasuk, lama, biaya, pilih int
	
	for {
		menu()
		fmt.Scan(&pilih)
		switch pilih {
			case 1: masuk()
			case 2: keluar()
			case 3: biayaParkir()
			case 4: cetakUang()
			case 5: break
		}
		
	}
}

func menu() {
	fmt.Println("------------------------")
	fmt.Println("          Menu")
	fmt.Println("------------------------")
	fmt.Println("1. Input kendaraan masuk")
	fmt.Println("2. Input kendaraan keluar")
	fmt.Println("3. Hitung biaya parkir")
	fmt.Println("4. Cetak total Uang")
	fmt.Println("5. Exit")
	fmt.Println("------------------------")
	fmt.Print("Your Choice (1/2/3/4/5)? ")
}

func masuk(waktuMasuk *int, kendaraan *string) {
		var kendaraan string
		var waktuMasuk int
		fmt.Print("Kendaraan? mobil/motor")
		fmt.Scan(&kendaraan)
		fmt.Print("Masukkan jam masuk: ")
		fmt.Scan(&waktu)
		
}

func keluar(waktuMasuk int, lama *int) {
		var waktuKeluar int
		fmt.Print("Masukkan jam keluar: ")
		fmt.Scan(&waktuKeluar)
		*lama = waktuMasuk - waktuKeluar
		if lama <= 0{
			fmt.Print("tidak valid")
			*lama == 0
		}
		
}

func biayaParkir(lama int, kendaraan string, biaya *int) {
	if kendaraan == "mobil" && lama <= 1 {
		*biaya= 5000
	} else if kendaraan == "mobil" && lama >= 1 {
		*biaya= 5000 +(lama-1)* 3000
	} else if kendaraan == "motor" && lama <= 1 {
		*biaya= 2000
	} else if kendaraan == "motor" && lama >= 1 {
		*biaya= 2000 +(lama-1)* 1000
	}
}

func cetakUang( biaya int) {
	fmt.Print("Biaya parkir :", biaya)
}