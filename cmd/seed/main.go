package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

type SeedQuestion struct {
	SubjectCode string `json:"subject_code"`
	Text        string `json:"text"`
	OptionA     string `json:"option_a"`
	OptionB     string `json:"option_b"`
	OptionC     string `json:"option_c"`
	OptionD     string `json:"option_d"`
	Correct     string `json:"correct_option"`
	Difficulty  int    `json:"difficulty"`
}

func main() {
	loadEnvFiles()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL is required")
		os.Exit(1)
	}

	data, err := os.ReadFile("data/sample/questions_seed.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, "read seed file:", err)
		os.Exit(1)
	}
	var items []SeedQuestion
	if err := json.Unmarshal(data, &items); err != nil {
		fmt.Fprintln(os.Stderr, "parse json:", err)
		os.Exit(1)
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "db open:", err)
		os.Exit(1)
	}
	defer db.Close()

	inserted := 0
	for _, q := range items {
		if q.SubjectCode == "" || q.Text == "" {
			continue
		}
		_, err := db.Exec(
			`INSERT INTO questions (subject_id, text, option_a, option_b, option_c, option_d, correct_option, difficulty)
			 SELECT s.id, $2, $3, $4, $5, $6, $7, $8
			 FROM subjects s WHERE s.code = $1`,
			q.SubjectCode, q.Text, q.OptionA, q.OptionB, q.OptionC, q.OptionD, q.Correct, q.Difficulty,
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "insert %s: %v\n", q.SubjectCode, err)
			os.Exit(1)
		}
		inserted++
	}

	fmt.Println("inserted", inserted, "questions")
}

func loadEnvFiles() {
	files := []string{"cmd/.env", ".env"}
	for _, f := range files {
		envMap, err := godotenv.Read(f)
		if err != nil {
			continue
		}
		for k, v := range envMap {
			if os.Getenv(k) == "" {
				_ = os.Setenv(k, v)
			}
		}
	}
}
