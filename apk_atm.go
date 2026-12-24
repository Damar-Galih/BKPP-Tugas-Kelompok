// Aplikasi Simulasi Transaksi Perbankan melalui ATM
// Nama  : Damar Galih Arundaya
// Kelas : BS1IT-50-REG 04
// NIM   : 103032600135
// Hanya memakai perulangan "for" sebagai pengecekan kondisi (tanpa if/else).
package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	minSetor    = 50000
	maksSetor   = 10000000
	minTarik    = 50000
	minTransfer = 10000
	batasTarik  = 2500000
	batasKirim  = 5000000
	batasOTP    = 500000
	batasDiam   = 45 * time.Second
)

type Bank struct {
	nama    string
	digit   int
	pemilik string
}

var daftarBank = []Bank{
	{"BCA", 10, "Budi Santoso"}, {"BNI", 10, "Siti Aminah"},
	{"BSI", 10, "Ahmad Fauzi"}, {"Danamon", 10, "Rina Kartika"},
	{"Muamalat", 10, "Hasan Basri"}, {"OCBC", 12, "Maya Lestari"},
	{"Mandiri", 13, "Andi Wijaya"}, {"CIMB Niaga", 13, "Dewi Anggraini"},
	{"BRI", 15, "Joko Prasetyo"}, {"BTN", 16, "Sri Wahyuni"},
}

var (
	pinAktif  = "123456"
	saldo     = 5000000
	totalTarik, totalKirim int
	mutasi    []string
	input     = bufio.NewScanner(os.Stdin)
)

// ---------- Fungsi bantu ----------

func baca(pesan string) string {
	fmt.Print(pesan)
	mulai := time.Now()
	for !input.Scan() {
		os.Exit(0)
	}
	for time.Since(mulai) > batasDiam {
		fmt.Println("Waktu habis. Kartu dikeluarkan demi keamanan.")
		os.Exit(0)
	}
	return strings.TrimSpace(input.Text())
}

// Mengembalikan -1 jika bukan angka yang valid.
func bacaAngka(pesan string) int {
	n, err := strconv.Atoi(baca(pesan))
	for err != nil {
		return -1
	}
	return n
}

func hanyaAngka(s string) bool {
	for _, c := range s {
		for c < '0' || c > '9' {
			return false
		}
	}
	return s != ""
}

// Program berhenti jika PIN salah 3 kali.
func cekPIN() {
	for i := 1; i <= 3; i++ {
		pin := baca(fmt.Sprintf("Masukkan PIN (percobaan %d dari 3): ", i))
		for pin == pinAktif {
			return
		}
		fmt.Println("PIN salah.")
	}
	fmt.Println("PIN salah 3 kali. Kartu diblokir.")
	os.Exit(0)
}

func cekOTP() bool {
	kode := fmt.Sprintf("%06d", rand.Intn(1000000))
	kirim := time.Now()
	fmt.Println("\n[SMS] Kode OTP Anda:", kode, "(berlaku 60 detik)")
	for i := 1; i <= 3; i++ {
		isi := baca("Masukkan OTP: ")
		for time.Since(kirim) > 60*time.Second {
			fmt.Println("OTP kedaluwarsa. Transaksi dibatalkan.")
			return false
		}
		for isi == kode {
			return true
		}
		fmt.Println("OTP salah.")
	}
	fmt.Println("Transaksi dibatalkan.")
	return false
}

func setuju(pesan string) bool {
	return strings.ToLower(baca(pesan+" (y/n): ")) == "y"
}

func catat(keterangan string, perubahan int) {
	saldo += perubahan
	mutasi = append(mutasi, time.Now().Format("15:04")+" "+keterangan)
	fmt.Println("Berhasil:", keterangan)
	fmt.Println("[SMS] Saldo Anda sekarang Rp", saldo)
}

// Memeriksa saldo dan batas harian.
func bolehKeluar(nominal, terpakai, batas int) bool {
	for nominal > saldo {
		fmt.Println("Saldo tidak cukup.")
		return false
	}
	for terpakai+nominal > batas {
		fmt.Println("Melewati batas harian. Sisa batas: Rp", batas-terpakai)
		return false
	}
	return true
}

// ---------- Transaksi ----------

func tarikTunai() {
	pilihan := []int{50000, 100000, 300000, 500000, 1000000}
	fmt.Println("\n--- Tarik Tunai (minimal Rp 50000) ---")
	for i, n := range pilihan {
		fmt.Printf("%d. Rp %d\n", i+1, n)
	}
	fmt.Println("6. Nominal lain\n0. Batal")
	p := bacaAngka("Pilih: ")
	nominal := 0
	for p >= 1 && p <= 5 {
		nominal = pilihan[p-1]
		break
	}
	for p == 6 {
		nominal = bacaAngka("Nominal (kelipatan 50000): ")
		break
	}
	for p == 0 {
		return
	}
	for nominal < minTarik || nominal%50000 != 0 {
		fmt.Println("Pilihan atau nominal tidak valid.")
		return
	}
	for !bolehKeluar(nominal, totalTarik, batasTarik) || !setuju(fmt.Sprintf("Tarik Rp %d?", nominal)) {
		return
	}
	cekPIN()
	for nominal > batasOTP && !cekOTP() {
		return
	}
	fmt.Println("Mesin menghitung uang...")
	time.Sleep(2 * time.Second)
	totalTarik += nominal
	catat(fmt.Sprintf("Tarik tunai Rp %d", nominal), -nominal)
	fmt.Println("Silakan ambil uang dan kartu Anda.")
}

func setorTunai() {
	fmt.Println("\n--- Setor Tunai ---")
	fmt.Println("Minimal Rp 50000, maksimal Rp 10000000, kelipatan 50000.")
	nominal := bacaAngka("Nominal setoran (0 = batal): ")
	for nominal == 0 {
		return
	}
	for nominal < minSetor || nominal > maksSetor || nominal%50000 != 0 {
		fmt.Println("Nominal setoran tidak valid.")
		return
	}
	for setuju(fmt.Sprintf("Setor Rp %d?", nominal)) {
		catat(fmt.Sprintf("Setor tunai Rp %d", nominal), nominal)
		return
	}
}

func contohRekening(digit int) string {
	return "1234567890123456"[:digit]
}

func transfer() {
	fmt.Println("\n--- Transfer ---")
	for i, b := range daftarBank {
		fmt.Printf("%2d. %-11s (%d digit)\n", i+1, b.nama, b.digit)
	}
	p := bacaAngka("Pilih bank (0 = batal): ")
	for p < 1 || p > len(daftarBank) {
		return
	}
	bank := daftarBank[p-1]
	fmt.Println("Contoh rekening terdaftar:", contohRekening(bank.digit))
	rek := baca("Nomor rekening tujuan: ")
	for !hanyaAngka(rek) || len(rek) != bank.digit {
		fmt.Printf("Rekening %s harus %d digit angka.\n", bank.nama, bank.digit)
		return
	}
	for rek != contohRekening(bank.digit) {
		fmt.Println("Rekening tidak terdaftar.")
		return
	}
	fmt.Println("Nama penerima:", bank.pemilik)
	nominal := bacaAngka("Nominal transfer (minimal 10000, 0 = batal): ")
	for nominal < minTransfer {
		fmt.Println("Transfer dibatalkan atau nominal di bawah minimum.")
		return
	}
	for !bolehKeluar(nominal, totalKirim, batasKirim) || !setuju(fmt.Sprintf("Kirim Rp %d ke %s?", nominal, bank.pemilik)) {
		return
	}
	cekPIN()
	for !cekOTP() {
		return
	}
	totalKirim += nominal
	catat(fmt.Sprintf("Transfer Rp %d ke %s (%s)", nominal, bank.pemilik, bank.nama), -nominal)
}

// Dipakai untuk bayar listrik dan isi pulsa.
func bayar(jenis, label string) {
	id := baca(label + " (0 = batal): ")
	for id == "0" {
		return
	}
	for !hanyaAngka(id) || len(id) < 10 || len(id) > 13 {
		fmt.Println("Nomor harus 10-13 digit angka.")
		return
	}
	nominal := bacaAngka("Nominal (minimal 10000): ")
	for nominal < minTransfer {
		fmt.Println("Nominal tidak valid.")
		return
	}
	for !bolehKeluar(nominal, totalKirim, batasKirim) || !setuju(fmt.Sprintf("Bayar %s Rp %d?", jenis, nominal)) {
		return
	}
	cekPIN()
	totalKirim += nominal
	catat(fmt.Sprintf("%s %s Rp %d", jenis, id, nominal), -nominal)
}

func pinLemah(pin string) bool {
	return len(pin) != 6 || !hanyaAngka(pin) || pin == pinAktif ||
		strings.Count(pin, pin[:1]) == 6 ||
		strings.Contains("01234567890", pin) || strings.Contains("09876543210", pin)
}

func gantiPIN() {
	cekPIN()
	for !cekOTP() {
		return
	}
	baru := baca("PIN baru (6 digit): ")
	for pinLemah(baru) {
		fmt.Println("PIN terlalu mudah, sama dengan PIN lama, atau bukan 6 digit.")
		return
	}
	for baca("Ulangi PIN baru: ") != baru {
		fmt.Println("PIN tidak sama.")
		return
	}
	pinAktif = baru
	fmt.Println("PIN berhasil diganti.")
}

func lihatMutasi() {
	fmt.Println("\n--- Mutasi ---")
	for len(mutasi) == 0 {
		fmt.Println("Belum ada transaksi.")
		return
	}
	for _, m := range mutasi {
		fmt.Println(m)
	}
}

func infoBank() {
	fmt.Println("\nMinimal setor tunai : Rp", minSetor)
	fmt.Println("Minimal tarik tunai : Rp", minTarik)
	fmt.Println("Minimal transfer    : Rp", minTransfer)
	fmt.Println("\nDigit rekening per bank:")
	for _, b := range daftarBank {
		fmt.Printf("%-11s %d digit\n", b.nama, b.digit)
	}
}

func main() {
	fmt.Println("=== ATM NUSANTARA (simulasi) ===")
	fmt.Println("PIN awal: 123456")
	cekPIN()

	menu := -1
	for menu != 0 {
		fmt.Println("\n===== MENU ATM =====")
		fmt.Println("1. Cek Saldo        6. Isi Pulsa")
		fmt.Println("2. Tarik Tunai      7. Mutasi")
		fmt.Println("3. Setor Tunai      8. Ganti PIN")
		fmt.Println("4. Transfer         9. Info Bank & Minimal")
		fmt.Println("5. Bayar Listrik    0. Keluar")
		menu = bacaAngka("Pilih menu: ")

		for menu < 0 || menu > 9 {
			fmt.Println("Pilihan tidak tersedia.")
			break
		}
		for menu == 1 {
			fmt.Println("Saldo Anda: Rp", saldo)
			break
		}
		for menu == 2 {
			tarikTunai()
			break
		}
		for menu == 3 {
			setorTunai()
			break
		}
		for menu == 4 {
			transfer()
			break
		}
		for menu == 5 {
			bayar("Listrik", "ID pelanggan PLN")
			break
		}
		for menu == 6 {
			bayar("Pulsa", "Nomor ponsel")
			break
		}
		for menu == 7 {
			lihatMutasi()
			break
		}
		for menu == 8 {
			gantiPIN()
			break
		}
		for menu == 9 {
			infoBank()
			break
		}
	}
	fmt.Println("Terima kasih. Silakan ambil kartu Anda.")
}
