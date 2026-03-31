package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	// Menambahkan perizinan CORS (Sangat penting agar React bisa berinteraksi dengan Go)
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Jika ini adalah pre-flight request CORS (OPTIONS), langsung kembalikan OK status
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Pastikan ini adalah request POST
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed. Use POST.", http.StatusMethodNotAllowed)
		return
	}

	// Parsing multipart form dengan batas memori maksimum 10MB
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Gagal membaca form data", http.StatusBadRequest)
		return
	}

	// Mengambil file dari request berdasarkan "key" form-nya.
	// Di sini kita anggap key-nya adalah "file"
	file, handler, err := r.FormFile("file")
	if err != nil {
		fmt.Println("Error saat mengambil file dari form:")
		fmt.Println(err)
		http.Error(w, "Gagal mengambil file, pastikan nama key adalah 'file'", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Membuat folder perantara dengan nama "uploads" untuk menyimpan file jika belum ada
	uploadDir := filepath.Join(".", "uploads")
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		http.Error(w, "Gagal membuat folder tujuan", http.StatusInternalServerError)
		return
	}

	// Membuat file kosong baru di dalam folder "uploads" dengan nama file aslinya
	filePath := filepath.Join(uploadDir, handler.Filename)
	dst, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "Gagal membuat file baru untuk disimpan", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// Menyalin semua isi (bytes) dari file yang di-upload ke file kosong yang baru saja dibuat
	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "Gagal menyalin isi file ke dalam folder tujuan", http.StatusInternalServerError)
		return
	}

	// Cetak informasi di terminal server
	fmt.Printf("Uploaded File: %s\n", handler.Filename)
	fmt.Printf("File Size: %d bytes\n", handler.Size)

	// Kembalikan respons berhasil ke klien
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf("Yeay! Berhasil mengunggah file %s", handler.Filename)))
}

func main() {
	// Endpoint API yang menerima file
	http.HandleFunc("/upload", uploadHandler)

	fmt.Println("============ SERVER UPLOAD ==============")
	fmt.Println("Server sedang berjalan di http://localhost:8081")
	fmt.Println(" Endpoint: POST http://localhost:8081/upload")
	fmt.Println(" Jangan lupa gunakan key 'file' saat mengirim file")
	fmt.Println("=========================================")

	// Menjalankan server di port 8080
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatal("Terjadi kesalahan pada server: ", err)
	}
}
