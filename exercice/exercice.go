package exercice

import "fmt"

// InTERFACE : LE contrat
type Exercice interface {
	GetNom() string
	GetCalories() int
	Executer() string
}

// squat
type Squat struct {
	Nom string
	Poids int
	Repetitions int
}

func (s Squat) GetNom() string{
	return s.Nom
}

func (s Squat) GetCalories() int {
	return (s.Poids * s.Repetitions) / 10 + 5
}
func (s Squat) Executer() string {
	return fmt.Sprintf("🏋️ %s: %d reps à %d kg - %d cal", s.Nom, s.Repetitions, s.Poids, s.GetCalories())
}

// Dips
type Dips struct {
	Nom string
	Poids int
	Repetitions int
}

func (d Dips) GetNom() string {
	return d.Nom
}

func (d Dips) GetCalories() int {
	return (d.Poids * d.Repetitions) / 8 + 4
}

func (d Dips) Executer() string{
	return fmt.Sprintf("💪 %s: %d reps à %d kg - %d cal", d.Nom, d.Repetitions, d.Poids, d.GetCalories())
}

// Traction

type Tractions struct {
	Nom string
	Repetition int

}

func (t Tractions) GetNom() string {
	return t.Nom
}

func (t Tractions) GetCalories() int{
	return t.Repetition * 2
}

func (t Tractions) Executer() string{
	return fmt.Sprintf("🤸 %s: %d reps au poids du corps- %d cal", t.Nom, t.Repetition, t.GetCalories())
}