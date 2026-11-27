package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"dtt-assessment/internal/ml"
)

func main() {
	mode := flag.String("mode", "train", "train|predict")
	modelPath := flag.String("model", "data/runtime/admission_model.json", "path to model json")
	history := flag.String("history", "data/balho_2022.csv,data/balho_2023.csv,data/balho_2024.csv", "comma-separated balho csv paths")
	tj := flag.Float64("tj", 70, "TJ score in [0..100]")
	math := flag.Float64("math", 70, "MATH score in [0..100]")
	chem := flag.Float64("chem", 70, "CHEM score in [0..100]")
	phys := flag.Float64("phys", 70, "PHYS score in [0..100]")
	top := flag.Int("top", 5, "top-N recommendations")
	flag.Parse()

	switch strings.ToLower(strings.TrimSpace(*mode)) {
	case "train":
		paths := splitList(*history)
		model, err := ml.TrainAdmissionModel(paths)
		if err != nil {
			fmt.Fprintln(os.Stderr, "train error:", err)
			os.Exit(1)
		}
		if err := model.Save(*modelPath); err != nil {
			fmt.Fprintln(os.Stderr, "save model error:", err)
			os.Exit(1)
		}
		fmt.Println("model trained:", *modelPath)
		fmt.Printf("majors: %d\n", len(model.Majors))
		fmt.Printf("regression: intercept=%.4f, w=[%.4f %.4f %.4f %.4f]\n",
			model.Regression.Intercept,
			model.Regression.WTJ,
			model.Regression.WMATH,
			model.Regression.WCHEM,
			model.Regression.WPHYS,
		)
	case "predict":
		model, err := ml.LoadAdmissionModel(*modelPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "load model error:", err)
			os.Exit(1)
		}
		out := model.PredictTop(ml.ForecastInput{
			TJ:   *tj,
			MATH: *math,
			CHEM: *chem,
			PHYS: *phys,
		}, *top)
		if len(out) == 0 {
			fmt.Println("no recommendations")
			return
		}
		fmt.Printf("input: TJ=%.1f MATH=%.1f CHEM=%.1f PHYS=%.1f\n", *tj, *math, *chem, *phys)
		for i, r := range out {
			fmt.Printf("%d. %s - %s | p=%.2f%%, fit=%.2f%%, profile=%.2f%%, total=%.2f\n",
				i+1, r.MajorCode, r.MajorTitle, r.Probability, r.HistoricalFit, r.ProfileSimilarity, r.PredictedTotal)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown mode:", *mode)
		os.Exit(1)
	}
}

func splitList(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
