package intermediate

import (
	"fmt"
)

type Bank struct {
	isPaid bool
}

func (b *Bank) Paid(total int) {
	b.isPaid = true
	fmt.Println("Pembayaran Bank berhasil dilakukan sebesar", total)
}

func (b *Bank) UnPaid(total int) {
	b.isPaid = false
	fmt.Println("Pembayaran Bank belum dilakukan sebesar", total)
}

type Online struct {
	isPaid bool
}

func (b *Online) Paid(total int) {
	b.isPaid = true
	fmt.Println("Pembayaran Online berhasil dilakukan sebesar", total)
}

func (b *Online) UnPaid(total int) {
	b.isPaid = false
	fmt.Println("Pembayaran Online belum dilakukan sebesar", total)
}

type Payment interface {
	Paid(total int)
	UnPaid(total int)
}

// pembayaran fiktif
type Fiktif struct {
	IsPaid         bool
	PaymentHistory *[]int
}

func TotalHarga(harga []int) int {
	total := 0
	for _, v := range harga {
		total += v
	}
	return total
}

func (f *Fiktif) Paid(total int) {
	if total <= 0 {
		return
	}
	f.IsPaid = true
	*(f.PaymentHistory) = append(*(f.PaymentHistory), total)
}

func (f *Fiktif) UnPaid(total int) {
	if total <= 0 {
		return
	}
	f.IsPaid = false
}

func UniversalPayment(intruction string, Payment Payment, total int) {
	switch intruction {
	case "PAID":
		Payment.Paid(total)
	case "UNPAID":
		Payment.UnPaid(total)
	}
}
