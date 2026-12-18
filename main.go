package main

import (
	"fmt"
)

func tentukanZodiak(hari, bulan int) string {
	if bulan == 1 {
		if hari <= 19 {
			return "Capricorn"
		}
		return "Aquarius"
	} else if bulan == 2 {
		if hari <= 18 {
			return "Aquarius"
		}
		return "Pisces"
	} else if bulan == 3 {
		if hari <= 20 {
			return "Pisces"
		}
		return "Aries"
	} else if bulan == 4 {
		if hari <= 19 {
			return "Aries"
		}
		return "Taurus"
	} else if bulan == 5 {
		if hari <= 20 {
			return "Taurus"
		}
		return "Gemini"
	} else if bulan == 6 {
		if hari <= 20 {
			return "Gemini"
		}
		return "Cancer"
	} else if bulan == 7 {
		if hari <= 22 {
			return "Cancer"
		}
		return "Leo"
	} else if bulan == 8 {
		if hari <= 22 {
			return "Leo"
		}
		return "Virgo"
	} else if bulan == 9 {
		if hari <= 22 {
			return "Virgo"
		}
		return "Libra"
	} else if bulan == 10 {
		if hari <= 22 {
			return "Libra"
		}
		return "Scorpio"
	} else if bulan == 11 {
		if hari <= 21 {
			return "Scorpio"
		}
		return "Sagitarius"
	} else if bulan == 12 {
		if hari <= 21 {
			return "Sagitarius"
		}
		return "Capricorn"
	} else {
		return "Bulan tidak valid"
	}
}

func main() {
	var hari, bulan int
	var zodiak string
	var valid bool

	for {
		fmt.Print("Masukkan tanggal lahir (1-31): ")
		fmt.Scan(&hari)

		fmt.Print("Masukkan bulan lahir (1-12): ")
		fmt.Scan(&bulan)

		valid = (bulan >= 1 && bulan <= 12) && (hari >= 1 && hari <= 31)
		if valid {
			break
		}

		fmt.Println("Input tidak valid! Silakan masukkan tanggal (1-31) dan bulan (1-12) yang benar.\n")
	}

	zodiak = tentukanZodiak(hari, bulan)

	fmt.Printf("\nTanggal lahir: %d/%d\n", hari, bulan)
	fmt.Printf("Zodiak Anda: %s\n", zodiak)

	daftarZodiak := []string{
		"Capricorn", "Aquarius", "Pisces", "Aries",
		"Taurus", "Gemini", "Cancer", "Leo",
		"Virgo", "Libra", "Scorpio", "Sagitarius",
	}

	fmt.Println("\nDaftar 12 Zodiak:")
	for i := 0; i < len(daftarZodiak); i++ {
		fmt.Printf("%d. %s\n", i+1, daftarZodiak[i])
	}
}
