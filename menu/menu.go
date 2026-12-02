package main

import "fmt"

func main() {
	var pilihan int
	var username, password string
	fmt.Println("====================================")

	fmt.Println("NGAWI LANG BANKING SYSTEM")

	fmt.Println("====================================")

	fmt.Println("1.Login Administrator")
	fmt.Println("2.Login teller")
	fmt.Println("3.Login Nasabah")
	fmt.Println("4.Login Registrasi Nasabah")
	fmt.Println("5.Keluar")

	fmt.Println("Masukan Pilihan")
	fmt.Scan(&pilihan)

	if pilihan == 1 {
		fmt.Println("DASBOARD LOGIN ADMIN")
		fmt.Print("MASUKAN USERNAME")
		fmt.Scan(&username)
		fmt.Print("Masukan password")
		fmt.Scan(&password)
	} else if pilihan == 2 {
		fmt.Println("DASBOARD LOGIN TELLER")
		fmt.Print("MASUKAN USERNAME")
		fmt.Scan(&username)
		fmt.Print("Masukan password")
		fmt.Scan(&password)
	} else if pilihan == 3 {
		fmt.Println("DASBOARD LOGIN NASABAH")
		fmt.Print("MASUKAN USERNAME")
		fmt.Scan(&username)
		fmt.Print("Masukan password")
		fmt.Scan(&password)
	} else if pilihan == 4 {
		fmt.Println("FROM LOGIN REGISTRASI NASABAH")
		fmt.Print("MASUKAN USERNAME")
		fmt.Scan(&username)
		fmt.Print("Masukan password")
		fmt.Scan(&password)
	} else {
		fmt.Println("Terima kasih Telah menggunakan NGAWI LANG BANKING SYSTEM")
	}
}
