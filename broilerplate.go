package main

import "fmt"

func timeChecker() {
	time := "9:00am"
	mrIsrael := "10:00am"
	if time == mrIsrael {
		fmt.Println("mrIsrael is on time")
	} else if mrIsrael > time {
		fmt.Println("mrIsrael is early")
	} else {
		fmt.Println("mrIsrael is late")
	}

}

//Task 2

func userRoles() {
	var userRoles [5]string
	userRoles[0] = "Admin"
	userRoles[1] = "Editor"
	userRoles[2] = "Artisan"
	userRoles[3] = "Client"
	userRoles[4] = "Guest"
	fmt.Println(userRoles)
	fmt.Println(userRoles[0], userRoles[3])

	vault := 1000000000.00
	user := "Admin"
	if user == "Admin" {
		fmt.Println("Admin has premium access to the vault")
		fmt.Println("Vault balance:", vault)
	} else {
		fmt.Println("Only admin can have premium access to the vault")
	}
	if user == "Editor" {
		fmt.Println("Editor have access to the vault with a limit of 150,000 dollars")
		fmt.Println("Vault balance:", vault)
	} else {
		fmt.Println("Only Editor can have access to the vault with a limit of 150,000 dollars")
	}
	if user == "Artisan" {
		fmt.Println("Artisan have access to the vault with a limit of 100,000 dollars")
		fmt.Println("Vault balance:", vault)
	} else {
		fmt.Println("Only Artisan can have access to the vault with a limit of 100,000 dollars")
	}
	if user == "Client" {
		fmt.Println("Client has access to the vault with a limit of 10,000 dollars")
		fmt.Println("Vault balance:", vault)
	} else {
		fmt.Println("Only Client can have access to the vault with a limit of 10,000 dollars")
	}
	if user == "Guest" {
		fmt.Println("Guest has no access to the vault")
	} else {
		fmt.Println("Only Guest has no access to the vault")
	}
}

func switchUser(user string, vault float64) {
	switch user {
	case "Admin":
		fmt.Println("Admin has premium access to the vault")
		fmt.Println("Vault balance:", vault)
	case "Editor":
		fmt.Println("Editor have access to the vault with a limit of 150,000 dollars")
		fmt.Println("Vault balance:", vault)
	case "Artisan":
		fmt.Println("Artisan have access to the vault with a limit of 100,000 dollars")
		fmt.Println("Vault balance:", vault)
	case "Client":
		fmt.Println("Client has access to the vault with a limit of 10,000 dollars")
		fmt.Println("Vault balance:", vault)
	case "Guest":
		fmt.Println("Guest has no access to the vault")
	default:
		fmt.Println("user not found")
	}
}
