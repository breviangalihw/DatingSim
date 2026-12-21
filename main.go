package main

import "fmt"

func main() {

	// Deklarasi variabel
	var hari, kegiatan, gombal_gagal_berturut int
	var marah, senang, illfeel, suka, sedih int
	var aksi string
	var rank string
	var game_over, menang, isMad bool

	// Inisialisasi nilai awal
	hari = 1
	marah = 0
	senang = 60
	illfeel = 0
	suka = 30
	sedih = 0
	gombal_gagal_berturut = 0
	game_over = false
	menang = false
	isMad = false

	// Perulangan permainan selama 7 hari
	for hari = 1; hari <= 7; hari++ {

		if game_over == false && menang == false {

			fmt.Println("\n=== HARI KE-", hari, "===")

			// Setiap hari memiliki 3 kegiatan
			for kegiatan = 1; kegiatan <= 3; kegiatan++ {

				if game_over == false && menang == false {

					fmt.Println("\nKegiatan ke-", kegiatan, "dari 3")

					fmt.Println("Status -> Suka:", suka,
						"| Senang:", senang,
						"| Illfeel:", illfeel,
						"| Marah:", marah,
						"| Sedih:", sedih)

					// Pengecekan kondisi karakter sedang marah
					if isMad == true {
						fmt.Println("PERINGATAN: Dia lagi marah banget (Marah > 60)! Kamu tidak bisa 'gombal' atau 'cium'!")
					}

					fmt.Println("Pilih aksi (gombal / talk / cerita / cium):")
					fmt.Scan(&aksi)

					// Meminta input ulang jika karakter sedang marah
					for isMad == true {

						if aksi == "gombal" || aksi == "cium" {

							fmt.Println("Dia lagi marah! Tidak bisa melakukan aksi '", aksi, "'. Coba tenangkan dengan 'talk' atau 'cerita'!")
							fmt.Println("Pilih ulang aksi (talk / cerita):")
							fmt.Scan(&aksi)

						} else {

							isMad = false
						}
					}

					// Percabangan pilihan aksi
					if aksi == "gombal" {

						if suka >= 50 {

							suka = suka + 15
							senang = senang + 10
							illfeel = illfeel - 5
							marah = marah - 5
							sedih = sedih - 5

							gombal_gagal_berturut = 0

							fmt.Println("Wahh, Gombalannya manis banget!")

						} else {

							suka = suka - 10
							illfeel = illfeel + 15
							senang = senang - 5

							gombal_gagal_berturut++

							fmt.Println("Ewwwwww, Apasih?")

							if gombal_gagal_berturut >= 3 {

								marah = marah + 25

								fmt.Println("Dia mulai muak karena kamu gombal gagal terus!")
							}
						}

					} else if aksi == "talk" {

						gombal_gagal_berturut = 0

						suka = suka + 5
						senang = senang + 5
						illfeel = illfeel - 3
						marah = marah - 3
						sedih = sedih - 5

						fmt.Println("Wahh kamu orangnya asik banget diajak ngobrol!")

					} else if aksi == "cerita" {

						gombal_gagal_berturut = 0

						if suka > 20 {

							suka = suka + 10
							senang = senang + 8
							illfeel = illfeel - 5
							marah = marah - 5
							sedih = sedih - 8

							fmt.Println("Dia serius dengerin cerita kamu, makin deket nih!")

						} else {

							suka = suka - 5
							illfeel = illfeel + 5

							fmt.Println("Dia kelihatan kurang tertarik dengerin cerita kamu...")
						}

					} else if aksi == "cium" {

						gombal_gagal_berturut = 0

						if suka == 100 {

							senang = 100
							illfeel = 0
							marah = 0
							sedih = 0

							menang = true

							fmt.Println("Kamu berhasil menciumnya! Dia menerima perasaanmu!")

						} else {

							suka = suka - 35
							marah = marah + 40
							illfeel = illfeel + 20
							senang = senang - 20

							fmt.Println("PLAK!! Berani-beraninya kamu sebelum dia beneran suka!")
						}

					} else {

						fmt.Println("Pilihan tidak valid, kegiatan terbuang sia-sia!")
					}

					// Membatasi nilai status maksimal 100 dan minimal 0
					if suka > 100 {
						suka = 100
					}
					if suka < 0 {
						suka = 0
					}

					if senang > 100 {
						senang = 100
					}
					if senang < 0 {
						senang = 0
					}

					if illfeel > 100 {
						illfeel = 100
					}
					if illfeel < 0 {
						illfeel = 0
					}

					if marah > 100 {
						marah = 100
					}
					if marah < 0 {
						marah = 0
					}

					if sedih > 100 {
						sedih = 100
					}
					if sedih < 0 {
						sedih = 0
					}

					// Pengecekan kondisi karakter marah
					if marah > 60 {
						isMad = true
					} else {
						isMad = false
					}

					// Pengecekan Game Over
					if illfeel >= 100 || marah >= 100 {

						game_over = true

						fmt.Println("Dia sudah terlalu ilfeel/marah dan memblokir kontakmu!")
					}
				}
			}
		}
	}

	// Evaluasi akhir permainan
	fmt.Println("\n========================")
	fmt.Println("      HASIL AKHIR")
	fmt.Println("========================")

	if menang == true {

		rank = "S"

		fmt.Println("GOOD ENDING: Selamat! Kalian resmi jadian!")

	} else if suka == 100 && game_over == false {

		rank = "A"

		fmt.Println("GOOD ENDING: Suka dia sudah 100 di akhir hari ke-7, kalian jadian!")

	} else if suka >= 50 && game_over == false {

		rank = "B"

		fmt.Println("FRIENDZONE ENDING: Waktu habis, kalian cuma dianggap teman dekat.")

	} else {

		rank = "F"

		fmt.Println("BAD ENDING: Waktu habis atau dia sudah ilfeel/marah duluan. Coba lagi!")
	}

	fmt.Println("\nPeringkat Akhir Kamu:", rank)

	fmt.Println("========================")
	fmt.Println("       GAME SELESAI")
	fmt.Println("========================")
}
