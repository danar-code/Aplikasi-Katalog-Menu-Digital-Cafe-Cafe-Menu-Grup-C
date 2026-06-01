\# Aplikasi Katalog Menu Digital Cafe (Cafe-Menu)



Aplikasi Katalog Menu Digital Cafe atau \*\*Cafe-Menu\*\* adalah aplikasi desktop sederhana berbasis \*\*Golang\*\* dengan GUI menggunakan \*\*Fyne\*\*. Aplikasi ini dibuat untuk mengelola data menu makanan dan minuman pada cafe secara digital, mulai dari data menu, kategori, harga, komposisi bahan, status ketersediaan, pencarian, pengurutan, statistik, hingga penyimpanan data menggunakan file CSV.



\## Deskripsi Aplikasi



Cafe-Menu digunakan untuk membantu admin cafe dalam mengelola daftar menu makanan dan minuman. Data menu yang dikelola meliputi nama menu, kategori menu, harga, komposisi bahan, dan status ketersediaan. Aplikasi ini juga menyediakan fitur pencarian berdasarkan kategori serta pengurutan berdasarkan harga.



Data menu disimpan menggunakan file `menu.csv`, sehingga data yang sudah ditambahkan, diubah, atau dihapus tetap tersimpan meskipun aplikasi ditutup.



\## Fitur Aplikasi



\* Menambahkan data menu baru

\* Mengubah data menu yang sudah ada

\* Menghapus data menu

\* Menampilkan daftar menu cafe

\* Menyimpan data menu ke file CSV

\* Mencari menu berdasarkan kategori menggunakan:



&#x20; \* Sequential Search

&#x20; \* Binary Search

\* Mengurutkan menu berdasarkan harga dari termurah ke termahal menggunakan:



&#x20; \* Selection Sort

&#x20; \* Insertion Sort

\* Menampilkan statistik jumlah menu per kategori

\* Menampilkan rata-rata harga menu

\* GUI desktop menggunakan Fyne



\## Teknologi yang Digunakan



\* Golang

\* Fyne GUI Toolkit

\* CSV sebagai penyimpanan data

\* Git dan GitHub untuk version control



\## Struktur File



```text

.

├── main.go

├── go.mod

├── go.sum

├── menu.csv

├── cafe-menu.exe

└── README.md

```



\## Cara Menjalankan Aplikasi



\### 1. Menjalankan dari file executable



Jalankan file berikut:



```bash

cafe-menu.exe

```



\### 2. Menjalankan dari source code



Pastikan Golang dan dependency Fyne sudah terpasang, lalu jalankan:



```bash

go run .

```



\### 3. Build ulang aplikasi



Untuk membuat file executable baru, jalankan:



```bash

go build -v -o cafe-menu.exe

```



\## Data Penyimpanan



Data menu disimpan pada file:



```text

menu.csv

```



File ini digunakan untuk menyimpan data menu secara permanen. Jika file ini dihapus, data menu yang tersimpan dapat hilang atau kembali ke data awal.



\## Anggota Kelompok



| Nama                  | NIM          |

| --------------------- | ------------ |

| DANAR ALKAUSAR        | 109082500172 |

| MUHAMMAD MIZANUL FAIQ | 109082500065 |

| ARSYAGHALI NAFIRAS    | 109082500068 |



\## Mata Kuliah



Algoritma dan Pemrograman 2



\## Catatan



Aplikasi ini dibuat sebagai tugas besar dengan penerapan konsep CRUD, file handling, searching, sorting, dan GUI menggunakan bahasa pemrograman Golang.



