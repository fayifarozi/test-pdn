package person

import (
	"context"
	"errors"
	"log"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgconn"
)

type Store interface {
	Insert(context.Context, *Person) error
}

func Create(store Store, provinces map[string]string) fiber.Handler {
	return func(c fiber.Ctx) error {
		var req struct {
			Data string `json:"data"`
		}
		if err := c.Bind().JSON(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Kirim JSON dengan field data berupa teks."})
		}
		p, err := Parse(req.Data)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		p.format(provinces)
		if err := store.Insert(c.Context(), &p); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				log.Printf("persons: insert failed SQLSTATE=%s table=%q column=%q constraint=%q", pgErr.Code, pgErr.TableName, pgErr.ColumnName, pgErr.ConstraintName)
			} else {
				log.Printf("persons: insert failed (%T)", err)
			}
			return c.Status(500).JSON(fiber.Map{"error": "Gagal menyimpan data."})
		}
		p.Name = strings.TrimRight(p.Name, " ")
		p.Age = strings.TrimRight(p.Age, " ")
		p.City = strings.TrimRight(p.City, " ")
		return c.Status(201).JSON(p)
	}
}

const (
	cityField = iota
	ageField
	nameField
)

func isSuffix(word string) bool {
	switch word {
	case "NUHAT", "NUHAT ", "NHT", "NHT ", "HT", "HT ":
		return true
	}
	return false
}

// Parse membaca teks dari kanan ke kiri, satu kali untuk setiap karakter.
// Saat membaca input, fungsi ini memakai lima variabel lokal: f, word, stage, r, dan size.
func Parse(s string) (Person, error) {
	var f [3][]rune // penampung kota, umur, dan nama dalam urutan karakter terbalik.
	var word []rune // Menahan kata di sebelah kanan umur untuk memeriksa apakah itu TAHUN, THN, atau TH.
	var stage, size int
	var r rune

	for ; len(s) > 0; s = s[:len(s)-size] {
		r, size = utf8.DecodeLastRuneInString(s)
		r = unicode.ToUpper(r)

		if unicode.IsSpace(r) {
			r = ' '
		}

		if stage == cityField && unicode.IsDigit(r) {
			if !isSuffix(string(word)) {
				f[cityField] = append(f[cityField], word...)
			}
			stage = ageField
		} else if stage == ageField && !unicode.IsDigit(r) {
			stage = nameField
		}

		switch {
		case stage == cityField && r == ' ':
			if len(word) > 0 && word[len(word)-1] != ' ' {
				word = append(word, ' ')
			}
		case stage == cityField:
			if len(word) > 0 && word[len(word)-1] == ' ' {
				f[cityField] = append(f[cityField], word...)
				word = word[:0]
			}
			word = append(word, r)
		case stage == nameField && unicode.IsDigit(r):
			return Person{}, errors.New("name must not contain digits, and age must be one number")
		case r != ' ' || (len(f[stage]) > 0 && f[stage][len(f[stage])-1] != ' '):
			f[stage] = append(f[stage], r)
		}
	}

	for stage = range f {
		slices.Reverse(f[stage])
	}

	// Variabel keenam memisahkan hasil akhir dari buffer terbalik agar
	// validasi memeriksa nilai yang dikembalikan tanpa membaca ulang input.
	p := Person{
		Name: strings.TrimSpace(string(f[nameField])),
		Age:  string(f[ageField]),
		City: strings.TrimSpace(string(f[cityField])),
	}
	if p.Name == "" || len(f[ageField]) == 0 || p.City == "" || len(f[ageField]) > 3 {
		return Person{}, errors.New("use the format NAME AGE CITY, with an age of 1-3 digits")
	}
	if strings.IndexFunc(p.Age, func(d rune) bool { return d < '0' || d > '9' }) >= 0 {
		return Person{}, errors.New("Umur harus berupa angka 0–9")
	}

	return p, nil
}
