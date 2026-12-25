package roles

import (
	_ "embed"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"
)

//go:embed level-table.json
var levelData []byte

type Levels struct{ fit *Table }

func LoadLevels() (*Levels, error) {
	var f file
	if err := json.Unmarshal(levelData, &f); err != nil {
		return nil, err
	}
	rules := strings.Fields(`l_director+ l_entry l_intern l_lead/staff l_manager l_mid l_none l_principal l_senior
		y0 y1 y10 y11 y12 y2 y3 y4 y5 y6 y7 y8 y9 y?`)
	fit, err := decodeFit(f, levelData, strings.Fields("entry intern lead mid senior"), rules)
	if err != nil {
		return nil, err
	}
	return &Levels{fit}, nil
}

func (l *Levels) Predict(vector []byte, title string, skills []string, minimum *int, seniority *string) (float64, error) {
	years, rule := "y?", "l_none"
	if minimum != nil {
		years = "y" + strconv.Itoa(min(*minimum, 12))
	}
	if seniority != nil && *seniority != "" {
		rule = "l_" + *seniority
	}
	scores, err := l.fit.scores(vector, title, skills, []string{years, rule})
	if err != nil {
		return 0, err
	}
	best := slices.Max(scores)
	var total, weighted float64
	// Fitted column order is entry, intern, lead, mid, senior.
	for i, level := range [...]float64{1, 0, 4, 2, 3} {
		weight := math.Exp(6 * (scores[i] - best))
		total += weight
		weighted += level * weight
	}
	return weighted / total, nil
}
