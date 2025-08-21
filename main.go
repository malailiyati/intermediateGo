package main

import (
	"fmt"

	"github.com/malailiyati/intermediateGo/intermediate"
)

func main() {
	intermediate.OpenRead("file.txt")
	intermediate.OpenRead("filee.txt")
	intermediate.OpenRead("panic.txt")

	intermediate.User()
	user := intermediate.NewPerson("Putra", "jl indah", "082318680")
	user.Greet()
	user.UpdateName("Candra")
	user.Greet()

	bri := intermediate.Bank{}
	gopay := intermediate.Online{}

	listHarga := []int{5000, 4000, 1000, 10000}
	total := intermediate.TotalHarga(listHarga)
	intermediate.UniversalPayment("PAID", &bri, total)
	intermediate.UniversalPayment("UNPAID", &gopay, total)

	var history []int
	fiktif := &intermediate.Fiktif{PaymentHistory: &history}
	intermediate.UniversalPayment("PAID", fiktif, total)
	fmt.Println("History pembayaran:", history)
}
