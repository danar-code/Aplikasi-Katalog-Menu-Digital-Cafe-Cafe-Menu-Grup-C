package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

const namaFile = "menu.csv"

type Menu struct {
	Nama      string
	Kategori  string
	Harga     int
	Komposisi string
	Tersedia  bool
}

func statusMenu(tersedia bool) string {
	if tersedia {
		return "Tersedia"
	}
	return "Tidak"
}

func dataAwal() []Menu {
	return []Menu{
		{"Americano", "coffee", 18000, "Espresso dan air panas", true},
		{"Cafe Latte", "coffee", 25000, "Espresso dan susu", true},
		{"Lemon Tea", "non-coffee", 15000, "Teh dan lemon", true},
		{"Matcha Latte", "non-coffee", 23000, "Matcha dan susu", false},
		{"French Fries", "snack", 17000, "Kentang dan bumbu", true},
	}
}

func simpanData(data []Menu) {
	file, err := os.Create(namaFile)
	if err != nil {
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	for _, menu := range data {
		baris := []string{
			menu.Nama,
			menu.Kategori,
			strconv.Itoa(menu.Harga),
			menu.Komposisi,
			strconv.FormatBool(menu.Tersedia),
		}

		writer.Write(baris)
	}
}

func muatData() []Menu {
	file, err := os.Open(namaFile)
	if err != nil {
		data := dataAwal()
		simpanData(data)
		return data
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil || len(records) == 0 {
		data := dataAwal()
		simpanData(data)
		return data
	}

	var data []Menu

	for _, record := range records {
		if len(record) < 5 {
			continue
		}

		harga, _ := strconv.Atoi(record[2])
		tersedia, _ := strconv.ParseBool(record[4])

		menu := Menu{
			Nama:      record[0],
			Kategori:  record[1],
			Harga:     harga,
			Komposisi: record[3],
			Tersedia:  tersedia,
		}

		data = append(data, menu)
	}

	if len(data) == 0 {
		data = dataAwal()
		simpanData(data)
	}

	return data
}

func formatDaftarMenu(data []Menu) string {
	if len(data) == 0 {
		return "Belum ada data menu."
	}

	var hasil strings.Builder

	hasil.WriteString("No | Nama Menu      | Kategori    | Harga   | Status\n")
	hasil.WriteString("--------------------------------------------------------\n")

	for i, menu := range data {
		hasil.WriteString(fmt.Sprintf(
			"%-2d | %-14s | %-11s | %-7d | %s\n",
			i+1,
			menu.Nama,
			menu.Kategori,
			menu.Harga,
			statusMenu(menu.Tersedia),
		))
	}

	return hasil.String()
}

func formatStatistik(data []Menu) string {
	if len(data) == 0 {
		return "Statistik:\nBelum ada data menu."
	}

	jumlahKategori := make(map[string]int)
	totalHarga := 0

	for _, menu := range data {
		kategori := strings.ToLower(menu.Kategori)
		jumlahKategori[kategori]++
		totalHarga += menu.Harga
	}

	var daftarKategori []string
	for kategori := range jumlahKategori {
		daftarKategori = append(daftarKategori, kategori)
	}
	sort.Strings(daftarKategori)

	rataRata := float64(totalHarga) / float64(len(data))

	var hasil strings.Builder
	hasil.WriteString("Statistik:\n")

	for _, kategori := range daftarKategori {
		hasil.WriteString(fmt.Sprintf("Jumlah menu %s: %d\n", kategori, jumlahKategori[kategori]))
	}

	hasil.WriteString(fmt.Sprintf("Rata-rata harga: Rp %.2f", rataRata))

	return hasil.String()
}

func sequentialSearchKategori(data []Menu, kategori string) []Menu {
	var hasil []Menu
	target := strings.ToLower(kategori)

	for i := 0; i < len(data); i++ {
		if strings.ToLower(data[i].Kategori) == target {
			hasil = append(hasil, data[i])
		}
	}

	return hasil
}

func sortKategoriUntukBinary(data []Menu) []Menu {
	hasil := make([]Menu, len(data))
	copy(hasil, data)

	for i := 1; i < len(hasil); i++ {
		temp := hasil[i]
		j := i - 1

		for j >= 0 && strings.ToLower(hasil[j].Kategori) > strings.ToLower(temp.Kategori) {
			hasil[j+1] = hasil[j]
			j--
		}

		hasil[j+1] = temp
	}

	return hasil
}

func binarySearchKategori(data []Menu, kategori string) []Menu {
	dataUrut := sortKategoriUntukBinary(data)
	target := strings.ToLower(kategori)

	kiri := 0
	kanan := len(dataUrut) - 1
	posisi := -1

	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		kategoriTengah := strings.ToLower(dataUrut[tengah].Kategori)

		if kategoriTengah == target {
			posisi = tengah
			break
		} else if kategoriTengah < target {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	var hasil []Menu

	if posisi == -1 {
		return hasil
	}

	i := posisi
	for i >= 0 && strings.ToLower(dataUrut[i].Kategori) == target {
		i--
	}

	i++

	for i < len(dataUrut) && strings.ToLower(dataUrut[i].Kategori) == target {
		hasil = append(hasil, dataUrut[i])
		i++
	}

	return hasil
}

func selectionSortHarga(data []Menu) []Menu {
	hasil := make([]Menu, len(data))
	copy(hasil, data)

	for i := 0; i < len(hasil)-1; i++ {
		idxMin := i

		for j := i + 1; j < len(hasil); j++ {
			if hasil[j].Harga < hasil[idxMin].Harga {
				idxMin = j
			}
		}

		hasil[i], hasil[idxMin] = hasil[idxMin], hasil[i]
	}

	return hasil
}

func insertionSortHarga(data []Menu) []Menu {
	hasil := make([]Menu, len(data))
	copy(hasil, data)

	for i := 1; i < len(hasil); i++ {
		temp := hasil[i]
		j := i - 1

		for j >= 0 && hasil[j].Harga > temp.Harga {
			hasil[j+1] = hasil[j]
			j--
		}

		hasil[j+1] = temp
	}

	return hasil
}

func main() {
	a := app.New()
	w := a.NewWindow("Aplikasi Katalog Menu Digital Cafe")
	w.Resize(fyne.NewSize(950, 650))

	dataMenu := muatData()

	judul := widget.NewLabel("APLIKASI KATALOG MENU DIGITAL CAFE")
	judul.TextStyle = fyne.TextStyle{Bold: true}

	inputNomor := widget.NewEntry()
	inputNomor.SetPlaceHolder("Nomor menu untuk ubah/hapus")

	inputNama := widget.NewEntry()
	inputNama.SetPlaceHolder("Masukkan nama menu")

	inputKategori := widget.NewEntry()
	inputKategori.SetPlaceHolder("Contoh: coffee / non-coffee / snack")

	inputHarga := widget.NewEntry()
	inputHarga.SetPlaceHolder("Masukkan harga")

	inputKomposisi := widget.NewEntry()
	inputKomposisi.SetPlaceHolder("Masukkan komposisi bahan")

	cekTersedia := widget.NewCheck("Tersedia", nil)
	cekTersedia.SetChecked(true)

	daftarMenu := widget.NewLabel("")
	daftarMenu.TextStyle = fyne.TextStyle{Monospace: true}

	statistik := widget.NewLabel("")

	refreshTampilan := func() {
		daftarMenu.SetText(formatDaftarMenu(dataMenu))
		statistik.SetText(formatStatistik(dataMenu))
	}

	refreshTampilan()

	kosongkanInput := func() {
		inputNomor.SetText("")
		inputNama.SetText("")
		inputKategori.SetText("")
		inputHarga.SetText("")
		inputKomposisi.SetText("")
		cekTersedia.SetChecked(true)
	}

	formInput := widget.NewForm(
		widget.NewFormItem("Nomor Menu", inputNomor),
		widget.NewFormItem("Nama Menu", inputNama),
		widget.NewFormItem("Kategori", inputKategori),
		widget.NewFormItem("Harga", inputHarga),
		widget.NewFormItem("Komposisi", inputKomposisi),
	)

	btnTambah := widget.NewButton("Tambah Menu", func() {
		nama := strings.TrimSpace(inputNama.Text)
		kategori := strings.TrimSpace(inputKategori.Text)
		hargaText := strings.TrimSpace(inputHarga.Text)
		komposisi := strings.TrimSpace(inputKomposisi.Text)

		if nama == "" || kategori == "" || hargaText == "" {
			dialog.ShowInformation("Peringatan", "Nama, kategori, dan harga wajib diisi.", w)
			return
		}

		harga, err := strconv.Atoi(hargaText)
		if err != nil {
			dialog.ShowInformation("Peringatan", "Harga harus berupa angka.", w)
			return
		}

		menuBaru := Menu{
			Nama:      nama,
			Kategori:  kategori,
			Harga:     harga,
			Komposisi: komposisi,
			Tersedia:  cekTersedia.Checked,
		}

		dataMenu = append(dataMenu, menuBaru)
		simpanData(dataMenu)

		kosongkanInput()
		refreshTampilan()

		dialog.ShowInformation("Berhasil", "Menu berhasil ditambahkan dan disimpan.", w)
	})

	btnUbah := widget.NewButton("Ubah Menu", func() {
	nomorText := strings.TrimSpace(inputNomor.Text)
	nama := strings.TrimSpace(inputNama.Text)
	kategori := strings.TrimSpace(inputKategori.Text)
	hargaText := strings.TrimSpace(inputHarga.Text)
	komposisi := strings.TrimSpace(inputKomposisi.Text)

	if nomorText == "" {
		dialog.ShowInformation("Peringatan", "Isi nomor menu yang ingin diubah.", w)
		return
	}

	nomor, err := strconv.Atoi(nomorText)
	if err != nil {
		dialog.ShowInformation("Peringatan", "Nomor menu harus berupa angka.", w)
		return
	}

	if nomor < 1 || nomor > len(dataMenu) {
		dialog.ShowInformation("Peringatan", "Nomor menu tidak valid.", w)
		return
	}

	if nama == "" || kategori == "" || hargaText == "" {
		dialog.ShowInformation("Peringatan", "Nama, kategori, dan harga wajib diisi.", w)
		return
	}

	harga, err := strconv.Atoi(hargaText)
	if err != nil {
		dialog.ShowInformation("Peringatan", "Harga harus berupa angka.", w)
		return
	}

	index := nomor - 1

	dataMenu[index] = Menu{
		Nama:      nama,
		Kategori:  kategori,
		Harga:     harga,
		Komposisi: komposisi,
		Tersedia:  cekTersedia.Checked,
	}

	simpanData(dataMenu)
	kosongkanInput()
	refreshTampilan()

	dialog.ShowInformation("Berhasil", "Data menu berhasil diubah dan disimpan.", w)
})

	btnHapus := widget.NewButton("Hapus Menu", func() {
		nomorText := strings.TrimSpace(inputNomor.Text)

		if nomorText == "" {
			dialog.ShowInformation("Peringatan", "Isi nomor menu yang ingin dihapus.", w)
			return
		}

		nomor, err := strconv.Atoi(nomorText)
		if err != nil {
			dialog.ShowInformation("Peringatan", "Nomor menu harus berupa angka.", w)
			return
		}

		if nomor < 1 || nomor > len(dataMenu) {
			dialog.ShowInformation("Peringatan", "Nomor menu tidak valid.", w)
			return
		}

		index := nomor - 1
		namaDihapus := dataMenu[index].Nama

		dataMenu = append(dataMenu[:index], dataMenu[index+1:]...)
		simpanData(dataMenu)

		kosongkanInput()
		refreshTampilan()

		dialog.ShowInformation("Berhasil", "Menu "+namaDihapus+" berhasil dihapus.", w)
	})

	tombolCRUD := container.NewGridWithColumns(3, btnTambah, btnUbah, btnHapus)

	inputCari := widget.NewEntry()
	inputCari.SetPlaceHolder("Masukkan kategori yang dicari")

	pilihSearch := widget.NewSelect([]string{"Sequential Search", "Binary Search"}, nil)
	pilihSearch.SetSelected("Sequential Search")

	btnCari := widget.NewButton("Cari Kategori", func() {
	kategori := strings.TrimSpace(inputCari.Text)

	if kategori == "" {
		dialog.ShowInformation("Peringatan", "Masukkan kategori yang ingin dicari.", w)
		return
	}

	var hasil []Menu

	if pilihSearch.Selected == "Sequential Search" {
		hasil = sequentialSearchKategori(dataMenu, kategori)
	} else {
		hasil = binarySearchKategori(dataMenu, kategori)
	}

	if len(hasil) == 0 {
		daftarMenu.SetText("Menu dengan kategori " + kategori + " tidak ditemukan.")
		statistik.SetText("Statistik:\nTidak ada data yang ditampilkan.")
		dialog.ShowInformation("Hasil", "Menu dengan kategori tersebut tidak ditemukan.", w)
		return
	}

	daftarMenu.SetText("Hasil pencarian kategori: " + kategori + "\nMetode: " + pilihSearch.Selected + "\n\n" + formatDaftarMenu(hasil))
	statistik.SetText(formatStatistik(hasil))
})

btnTampilSemua := widget.NewButton("Tampilkan Semua Menu", func() {
	inputCari.SetText("")
	refreshTampilan()
})

	bagianCari := container.NewVBox(
	widget.NewLabel("Cari Menu Berdasarkan Kategori"),
	inputCari,
	pilihSearch,
	btnCari,
	btnTampilSemua,
)

	pilihSort := widget.NewSelect([]string{"Selection Sort", "Insertion Sort"}, nil)
	pilihSort.SetSelected("Selection Sort")

	btnUrut := widget.NewButton("Urutkan Harga", func() {
	if len(dataMenu) == 0 {
		dialog.ShowInformation("Peringatan", "Belum ada data menu.", w)
		return
	}

	var hasil []Menu

	if pilihSort.Selected == "Selection Sort" {
		hasil = selectionSortHarga(dataMenu)
	} else {
		hasil = insertionSortHarga(dataMenu)
	}

	daftarMenu.SetText("Hasil pengurutan harga termurah ke termahal\nMetode: " + pilihSort.Selected + "\n\n" + formatDaftarMenu(hasil))
	statistik.SetText(formatStatistik(hasil))
})

	bagianSort := container.NewVBox(
		widget.NewLabel("Urutkan Menu Berdasarkan Harga"),
		pilihSort,
		btnUrut,
	)

	kiri := container.NewVBox(
		judul,
		formInput,
		cekTersedia,
		tombolCRUD,
		widget.NewSeparator(),
		bagianCari,
		widget.NewSeparator(),
		bagianSort,
	)

	scrollKiri := container.NewVScroll(kiri)
	scrollKiri.SetMinSize(fyne.NewSize(360, 600))

	scrollDaftar := container.NewVScroll(daftarMenu)
	scrollDaftar.SetMinSize(fyne.NewSize(520, 350))

	kanan := container.NewVBox(
		widget.NewLabel("Daftar Menu"),
		scrollDaftar,
		widget.NewSeparator(),
		statistik,
	)

	konten := container.NewHSplit(scrollKiri, kanan)
	konten.SetOffset(0.40)

	w.SetContent(konten)
	w.ShowAndRun()
}