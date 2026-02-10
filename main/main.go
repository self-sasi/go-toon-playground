package main

import (
	"fmt"

	toon "github.com/toon-format/toon-go"
)

type ScorePointItem struct {
	Score   float32 `toon:"score"`
	Got     float32 `toon:"got"`
	Comment string  `toon:"comment"`
}

type QuestionScore struct {
	QuestionID  string           `toon:"question_id"`
	ScorePoints []ScorePointItem `toon:"score_points,tabular"`
}

type RatingResult struct {
	TotalScore float32         `toon:"total_score"`
	Detail     []QuestionScore `toon:"detail"`
}

func main() {
	simulateRenderPanicExample()
}

func simulateRenderPanicExample() {
	in := RatingResult{
		TotalScore: 75,
		Detail: []QuestionScore{
			{
				QuestionID: "1",
				ScorePoints: []ScorePointItem{
					{
						Score:   2,
						Got:     1,
						Comment: "OK",
					},
					{
						Score:   5,
						Got:     5,
						Comment: "Great",
					},
				},
			},
		},
	}

	// Marshal
	encoded, err := toon.Marshal(in, toon.WithLengthMarkers(true))
	if err != nil {
		panic(err)
	}
	fmt.Println("--- Encoded TOON ---")
	fmt.Println(string(encoded))

	// Unmarshal
	var out RatingResult
	if err := toon.Unmarshal(encoded, &out); err != nil {
		panic(err)
	}

	fmt.Println("\n--- Decoded Struct ---")
	fmt.Printf("Total Score: %v\n", out.TotalScore)
	fmt.Printf("Detail Count: %d\n", len(out.Detail))
}
