package main

import "fmt"

const maxPetugas = 100
const maxTransaksi = 100

type Petugas struct {
	id       string
	nama     string
	password string
}

type Transaksi struct {
	nomorPolisi string
	jenis       string
	durasi      int
	biaya       int
}

type DataPetugas [maxPetugas]Petugas
type DataTransaksi [maxTransaksi]Transaksi

var dataPetugas DataPetugas
var dataTransaksi DataTransaksi

func tambahAdmin(id string, password string, jumPetugas *int) {
	if *jumPetugas < maxPetugas {
		dataPetugas[*jumPetugas] = Petugas{id, "Admin", password}
		*jumPetugas++
	}
}

func tambahPetugas(id string, nama string, password string, jumPetugas *int) {
	if *jumPetugas < maxPetugas {
		dataPetugas[*jumPetugas] = Petugas{id, nama, password}
		*jumPetugas++
		fmt.Println("Petugas berhasil ditambahkan.")
	} else {
		fmt.Println("Data petugas penuh.")
	}
}

func cariPetugas(id string, jumPetugas int) int {
	var idx, i int
	idx = -1
	i = 0
	for i < jumPetugas && idx == -1 {
		if dataPetugas[i].id == id {
			return i
		}
		i++
	}
	return idx
}

func editPetugas(jumPetugas int) {
	var id string
	fmt.Print("Masukkan ID Petugas yang akan diedit: ")
	fmt.Scanln(&id)
	idx := cariPetugas(id, jumPetugas)
	if idx != -1 {
		fmt.Print("Nama baru: ")
		fmt.Scanln(&dataPetugas[idx].nama)
		fmt.Print("Password baru: ")
		fmt.Scanln(&dataPetugas[idx].password)
		fmt.Println("Data berhasil diubah.")
	} else {
		fmt.Println("Petugas tidak ditemukan.")
	}
}

func hapusPetugas(jumPetugas *int) {
	var id string
	fmt.Print("Masukkan ID Petugas yang akan dihapus: ")
	fmt.Scanln(&id)
	idx := cariPetugas(id, *jumPetugas)
	if idx != -1 {
		for i := idx; i < *jumPetugas-1; i++ {
			dataPetugas[i] = dataPetugas[i+1]
		}
		*jumPetugas--
		fmt.Println("Petugas berhasil dihapus.")
	} else {
		fmt.Println("Petugas tidak ditemukan.")
	}
}

func loginAdmin(id, password string, jumPetugas int) bool {
	for i := 0; i < jumPetugas; i++ {
		if dataPetugas[i].id == id && dataPetugas[i].password == password && dataPetugas[i].nama == "Admin" {
			return true
		}
	}
	return false
}

func loginPetugas(id, password string, jumPetugas int) bool {
	for i := 0; i < jumPetugas; i++ {
		if dataPetugas[i].id == id && dataPetugas[i].password == password && dataPetugas[i].nama != "Admin" {
			return true
		}
	}
	return false
}

func tampilkanPetugas(jumPetugas int) {
	var ascending string
	fmt.Print("Tampilkan petugas secara ascending? (ya/tidak): ")
	fmt.Scanln(&ascending)
	asc := ascending == "ya"

	var temp Petugas
	var i, pass int

	for pass = 1; pass < jumPetugas; pass++ {
		temp = dataPetugas[pass]
		i = pass
		for i > 0 && ((asc && dataPetugas[i-1].id > temp.id) || (!asc && dataPetugas[i-1].id < temp.id)) {
			dataPetugas[i] = dataPetugas[i-1]
			i--
		}
		dataPetugas[i] = temp
	}

	for i := 0; i < jumPetugas; i++ {
		if dataPetugas[i].nama != "Admin" {
			fmt.Println(dataPetugas[i].id, dataPetugas[i].nama)
		}
	}
}

func menuAdmin(jumPetugas *int) {
	var selesai bool
	for selesai != true {
		fmt.Println("--- Menu Admin ---")
		fmt.Println("1. Tambah Petugas")
		fmt.Println("2. Edit Petugas")
		fmt.Println("3. Hapus Petugas")
		fmt.Println("4. Lihat Semua Petugas")
		fmt.Println("5. Logout")

		var pilihan int
		fmt.Print("Pilih: ")
		fmt.Scanln(&pilihan)

		if pilihan == 1 {
			var id, nama, pass string
			fmt.Print("ID: ")
			fmt.Scanln(&id)
			fmt.Print("Nama: ")
			fmt.Scanln(&nama)
			fmt.Print("Password: ")
			fmt.Scanln(&pass)
			tambahPetugas(id, nama, pass, jumPetugas)
		} else if pilihan == 2 {
			editPetugas(*jumPetugas)
		} else if pilihan == 3 {
			hapusPetugas(jumPetugas)
		} else if pilihan == 4 {
			tampilkanPetugas(*jumPetugas)
		} else if pilihan == 5 {
			selesai = true
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func tambahTransaksi(jumTransaksi *int) {
	var A Transaksi
	fmt.Print("Nomor Polisi: ")
	fmt.Scanln(&A.nomorPolisi)
	fmt.Print("Jenis (mobil/motor): ")
	fmt.Scanln(&A.jenis)
	fmt.Print("Durasi (jam): ")
	fmt.Scanln(&A.durasi)

	if A.jenis == "mobil" {
		A.biaya = A.durasi * 5000
	} else if A.jenis == "motor" {
		A.biaya = A.durasi * 2000
	} else {
		fmt.Println("Jenis tidak valid.")
		return
	}

	if *jumTransaksi < maxTransaksi {
		dataTransaksi[*jumTransaksi] = A
		*jumTransaksi++
		fmt.Println("Transaksi berhasil ditambahkan.")
	} else {
		fmt.Println("Data transaksi penuh.")
	}
}

func cariTransaksi(nopol string, jumTransaksi int) int {
	var left, right, mid, idx int
	idx = -1
	left = 0
	right = jumTransaksi - 1
	for left <= right && idx == -1 {
		mid = (left + right) / 2
		if dataTransaksi[mid].nomorPolisi == nopol {
			idx = mid
		} else if dataTransaksi[mid].nomorPolisi < nopol {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return idx
}

func editTransaksi(jumTransaksi int) {
	var nopol string
	fmt.Print("Nomor Polisi: ")
	fmt.Scanln(&nopol)
	idx := cariTransaksi(nopol, jumTransaksi)
	if idx != -1 {
		fmt.Print("Durasi baru (jam): ")
		fmt.Scanln(&dataTransaksi[idx].durasi)
		if dataTransaksi[idx].jenis == "mobil" {
			dataTransaksi[idx].biaya = dataTransaksi[idx].durasi * 5000
		} else {
			dataTransaksi[idx].biaya = dataTransaksi[idx].durasi * 2000
		}
		fmt.Println("Transaksi berhasil diubah.")
	} else {
		fmt.Println("Transaksi tidak ditemukan.")
	}
}

func hapusTransaksi(jumTransaksi *int) {
	var nopol string
	fmt.Print("Nomor Polisi: ")
	fmt.Scanln(&nopol)
	idx := cariTransaksi(nopol, *jumTransaksi)
	if idx != -1 {
		for i := idx; i < *jumTransaksi-1; i++ {
			dataTransaksi[i] = dataTransaksi[i+1]
		}
		*jumTransaksi--
		fmt.Println("Transaksi berhasil dihapus.")
	} else {
		fmt.Println("Transaksi tidak ditemukan.")
	}
}

func tampilkanTransaksi(jumTransaksi int) {
	var kriteria string
	fmt.Print("Urutkan berdasarkan kriteria (nopol/durasi/biaya): ")
	fmt.Scanln(&kriteria)

	var ascending string
	fmt.Print("Ascending? (ya/tidak): ")
	fmt.Scanln(&ascending)
	asc := ascending == "ya"

	var temp Transaksi
	var i, pass, idx int

	for pass = 1; pass < jumTransaksi; pass++ {
		idx = pass - 1
		for i = pass; i < jumTransaksi; i++ {
			if kriteria == "durasi" {
				if (asc && dataTransaksi[i].durasi < dataTransaksi[idx].durasi) || (!asc && dataTransaksi[i].durasi > dataTransaksi[idx].durasi) {
					idx = i
				}
			} else if kriteria == "biaya" {
				if (asc && dataTransaksi[i].biaya < dataTransaksi[idx].biaya) || (!asc && dataTransaksi[i].biaya > dataTransaksi[idx].biaya) {
					idx = i
				}
			} else if kriteria == "nopol" {
				if (asc && dataTransaksi[i].nomorPolisi < dataTransaksi[idx].nomorPolisi) || (!asc && dataTransaksi[i].nomorPolisi > dataTransaksi[idx].nomorPolisi) {
					idx = i
				}
			}
		}
		temp = dataTransaksi[idx]
		dataTransaksi[idx] = dataTransaksi[pass-1]
		dataTransaksi[pass-1] = temp
	}

	var total int
	for i = 0; i < jumTransaksi; i++ {
		fmt.Println(dataTransaksi[i].biaya, dataTransaksi[i].durasi, dataTransaksi[i].jenis, dataTransaksi[i].nomorPolisi)
		total += dataTransaksi[i].biaya
	}
	fmt.Println("Total uang parkir: Rp", total)
}

func menuPetugas(jumPetugas *int) {
	var selesai bool
	for selesai != true {
		fmt.Println("--- Menu Petugas ---")
		fmt.Println("1. Tambah Transaksi")
		fmt.Println("2. Edit Transaksi")
		fmt.Println("3. Hapus Transaksi")
		fmt.Println("4. Tampilkan Transaksi")
		fmt.Println("5. Logout")

		var pilihan int
		fmt.Print("Pilih: ")
		fmt.Scanln(&pilihan)

		if pilihan == 1 {
			tambahTransaksi(jumPetugas)
		} else if pilihan == 2 {
			editTransaksi(*jumPetugas)
		} else if pilihan == 3 {
			hapusTransaksi(jumPetugas)
		} else if pilihan == 4 {
			tampilkanTransaksi(*jumPetugas)
		} else if pilihan == 5 {
			selesai = true
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func main() {
	var jumlahPetugas int
	var jumlahTransaksi int

	tambahAdmin("admin", "admin123", &jumlahPetugas)

	var ulang string
	for ulang != "tidak" {
		var role, id, pass string

		fmt.Println("LOGIN")
		fmt.Print("Login sebagai (admin/petugas): ")
		fmt.Scanln(&role)
		fmt.Print("ID: ")
		fmt.Scanln(&id)
		fmt.Print("Password: ")
		fmt.Scanln(&pass)

		if role == "admin" && loginAdmin(id, pass, jumlahPetugas) {
			menuAdmin(&jumlahPetugas)
		} else if role == "petugas" && loginPetugas(id, pass, jumlahPetugas) {
			menuPetugas(&jumlahTransaksi)
		} else {
			fmt.Println("Login gagal.")
		}

		fmt.Print("Ingin login ulang? (ya/tidak): ")
		fmt.Scanln(&ulang)
	}
}
