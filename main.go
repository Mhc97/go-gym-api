package main

import (
	"fmt"
	"go-gym-tracker/exercice"
	"go-gym-tracker/seance"
	"time"
	
)

func main(){
	// Création des exercies
	squat := exercice.Squat{
		Nom: "Squat",
		Poids: 100,
		Repetitions: 12,
	}

	dips := exercice.Dips{
	Nom: "Dips",
	Poids: 15,
	Repetitions: 10,
}

tractions := exercice.Tractions{
	Nom:"Tractions",
	Repetition: 8,
}

// Creation de la séance

seance := seance.Seance{
	Nom: "Séance Épaules & Dos",
}

seance.AddExercice(squat)
seance.AddExercice(dips)
seance.AddExercice(tractions)

// Affichage
seance.Afficher()

// Moniteur (goroutin)

stop := make(chan bool)

go func() {
	ticker := time.NewTicker(3 *time.Second)
	defer ticker.Stop()

	for{
		select {
		case <-ticker.C:
			fmt.Printf("⏰ [MONITEUR] Calories : %d\n", seance.TotalCaloies())
		case <-stop:
			fmt.Println("💾 Moniteur arrêté")
			return
		}
	}
}()

fmt.Println("\n🚀 Tapez 'q' pour quitter")
for {
	var input string
	fmt.Print("> ")
	fmt.Scan(&input)

	if input == "q"{
		stop <- true
		time.Sleep(100 * time.Millisecond)
		fmt.Println("👋 À demain !")
		break
	}
}


}







