package seance

import(
	"fmt"
	"go-gym-tracker/exercice"
)



type Seance struct{
	Nom string
	Exercices []exercice.Exercice
}

func (s *Seance) AddExercice(e exercice.Exercice){
	s.Exercices = append(s.Exercices, e)
}

func (s *Seance) TotalCaloies() int {
	total := 0
	for _, e := range s.Exercices {
		total += e.GetCalories()
	}
	return  total
}

func (s *Seance) Afficher(){
	fmt.Printf("\n 🏋️‍♂️ SÉANCE: %s\n", s.Nom)
	fmt.Println("=========================")
	for i, e := range s.Exercices{
		fmt.Printf("%d. %s\n", i+1, e.Executer())
	}
	fmt.Printf("📊 TOTAL CALORIES : %d\n", s.TotalCaloies())
}