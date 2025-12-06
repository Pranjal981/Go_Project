package main

import (
	"fmt"
	"strings"
)

const conferenceTickets int = 50

var remainingTickets uint = 50

type Person struct {
	firstName   string
	lastName    string
	email       string
	noOfTickets uint
}

func main() {
	fmt.Println("Welcome to Go Conference booking application\n")

	for remainingTickets > 0 {
		fmt.Println("We have total of ", conferenceTickets, " tickets and ", remainingTickets, " are still available.\n")
		var user Person

		fmt.Print("Enter your first name: ")
		fmt.Scan(&user.firstName)

		fmt.Print("Enter your Last name: ")
		fmt.Scan(&user.lastName)

		fmt.Print("Enter your email: ")
		fmt.Scan(&user.email)

		fmt.Print("Enter no. of tickets: ")
		fmt.Scan(&user.noOfTickets)

		isValidName := len(user.firstName) >= 2 && len(user.lastName) >= 2
		isValidEmail := strings.Contains(user.email, "@")
		isValidTicketNumber := user.noOfTickets > 0 && user.noOfTickets <= remainingTickets

		if isValidName && isValidEmail && isValidTicketNumber {
			remainingTickets -= user.noOfTickets

			if user.noOfTickets > remainingTickets {
				fmt.Printf("We only have %v tickets remaining, so you can't book %v tickets\n", remainingTickets, user.noOfTickets)
			}

			fmt.Println("################")
			fmt.Printf("Thank you %v %v for booking %v tickets.\n", user.firstName, user.lastName, user.noOfTickets)
			fmt.Println("################")

			if remainingTickets == 0 {
				fmt.Println("Our conference is booked out. Come back next year.")
			}
		} else {
			if !isValidName {
				fmt.Println("Your name is too short.")
			}
			if !isValidEmail {
				fmt.Println("Your email address is invalid.")
			}
			if !isValidTicketNumber {
				fmt.Println("The number of tickets you entered is invalid.")
			}
		}
	}
}
