package main

import "fmt"

func main() {
	println("Hey!")
	var name string
	name = "Amos"
	println(name,
		"is an intern working on go lang")
	newClassmodule()
	indexing()
	timeChecker()
	userRoles()

}

type paymentPlatformProfile struct {
	userProfile    string
	authentication string
}

// List
func newClassmodule() {
	boardMembers := []string{"Amos", "samuel", "don", "Mayor"}
	// cannot use list as a local database
	sampleArray := map[string]int{"Amos": 1, "samuel": 2, "don": 3, "Mayor": 4}
	fmt.Println(boardMembers, sampleArray)
	// conditions
	Passmark := 40
	Samuel := 35
	if Samuel > Passmark {
		fmt.Println("Samuel passed the exam")
	} else if Samuel == Passmark {
		fmt.Println("Samuel is on trial")
	} else {
		fmt.Println("Samuel failed the exam")
	}
	activeOrders := false
	if activeOrders == true {
		fmt.Println("Package is being processed")
	} else {
		fmt.Println("all orders required processing")
	}

}

func indexing() {
	var classData []string
	classData = []string{"Amos", "samuel", "don", "Mayor"}
	fmt.Println(classData[3])
}
