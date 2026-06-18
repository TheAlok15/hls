package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/rs/cors"
)

func handler(w http.ResponseWriter, r *http.Request) {

	// limit the file szie
	// r.Body = http.MaxBytesReader(w, r.Body, 10>>40)

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	defer r.MultipartForm.RemoveAll()

	uploadedfile, uploadedfileheader, err := r.FormFile("media")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	defer uploadedfile.Close()

	filepathdir := "/home/aloksingh/hls/storage/media"
	path := filepath.Join(filepathdir, uploadedfileheader.Filename)

	err = os.MkdirAll(filepath.Dir(path), os.ModePerm)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	file, err := os.Create(path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	defer file.Close()

	_, err = io.Copy(file, uploadedfile)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	outputdir := "/home/aloksingh/hls/storage/output"
	err = os.MkdirAll(filepath.Join(outputdir, "720"), os.ModePerm)
	err = os.MkdirAll(filepath.Join(outputdir, "480"), os.ModePerm)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	cmd480 := exec.Command(
		"ffmpeg",
		"-i", path,
		"-vf", "scale=854:480",
		"-c:v", "libx264",
		"-c:a", "aac",
		"-hls_time", "6",
		"-hls_playlist_type", "vod",
		"-hls_segment_filename", filepath.Join(outputdir, "480", "segment_%03d.ts"),
		filepath.Join(outputdir, "480", "index.m3u8"),
	)

	output, err := cmd480.CombinedOutput()
	fmt.Println(string(output))

	if err != nil {
		fmt.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	cmd720 := exec.Command(
		"ffmpeg",
		"-i", path,
		"-vf", "scale=1280:720",
		"-c:v", "libx264",
		"-c:a", "aac",
		"-hls_time", "6",
		"-hls_playlist_type", "vod",
		"-hls_segment_filename", filepath.Join(outputdir, "720", "segment_%03d.ts"),
		filepath.Join(outputdir, "720", "index.m3u8"),
	)

	output2, err := cmd720.CombinedOutput()

	fmt.Println(string(output2))

	if err != nil {
		fmt.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte("upload successfull"))

}

func serveForm(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "form.html")
}

func handleSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	numStr := r.FormValue("number")

	num, err := strconv.Atoi(numStr)
	if err != nil {
		http.Error(w, "Invalid integer value", http.StatusBadRequest)
		return
	}

	cmd := exec.Command(
		"ffmpeg",
		"-y", 
		"-ss", strconv.Itoa(num),
		"-i", "/home/aloksingh/hls/storage/media/dhoom.mp4",
		"-frames:v", "1",
		"/tmp/frame.jpg",
	)

	output, err := cmd.CombinedOutput()

	fmt.Println(string(output))

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Println("Seeking to:", num)

	http.ServeFile(w, r, "/tmp/frame.jpg")
}

func main() {

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5500"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	http.HandleFunc("/upload", handler)
	http.HandleFunc("/submit", handleSubmit)
	http.HandleFunc("/", serveForm)

	fileServer := http.FileServer(http.Dir("./storage/output"))

	http.Handle("/output/", http.StripPrefix("/output/", fileServer))

	handlerWithCors := c.Handler(http.DefaultServeMux)

	http.ListenAndServe(":3000", handlerWithCors)

}
