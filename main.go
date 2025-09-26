package main

import (
    "fmt"
    "math"
)

func main() {
    // Initial Amount: a
    var a float64 = 5000
    // Mounthly Payout: b
    var b float64 = 1500
    // Interest rate: c
    var c float64 = 15.0
    // Total Months: d
    var d float64 = 24

    MoneyInOneMounth := b * d
    totalContributions := a + MoneyInOneMounth

    monthlyRate := c / (100 * 12)

    CompoundInitial := a * math.Pow(1+monthlyRate, d)

    ContributionEffect := b * (math.Pow(1+monthlyRate, d) - 1) / monthlyRate

    finalAmount := CompoundInitial + ContributionEffect

    interest := finalAmount - totalContributions

    // USD convertation
    usdFinalAmount := finalAmount / 38.5
    usdInterestRateandfinal := finalAmount / 38.5

    fmt.Println("=== Dream Fund Calculator ===")
    fmt.Println("Initial Data:")
    fmt.Println("Initial amount: ", a," UAH")
    fmt.Println("Monthly Income: ", b," UAH")
    fmt.Println("Interest rate: ", c, "%")
    fmt.Println("Term: 2 years(", d," months)")
    fmt.Println(" ")
    fmt.Println("Results:")
    fmt.Println("Entire sum of money: ", finalAmount," UAH")
    fmt.Println("Counted up interest: ", interest," UAH")
    fmt.Println("Total: ", finalAmount + interest," UAH")
    fmt.Println("In USD")
    fmt.Println("Entire sum of money: ", usdFinalAmount)
    fmt.Println("Final amount: ", usdInterestRateandfinal," USD")
}

// Since I made a lot of mistakes and my original code was a mess I asked AI to correct my calculations
// The code above is what the AI send back, only the calculations vary the rest was done by me
// The code below is my original code with mistakes in notes type

//package main

//import (
//	"fmt"
//	"math"
//)

//func main() {
	// Initial Amount: a
//	var a float64 = 5000
	// Mounthly Payout: b
//	var b float64 = 1500
	// Interest rate: c
//	var c float64 = 15.0
	// Total Months: d
//	var d float64 = 24

//	MoneyInOneMounth := b * d
//	totalContributions := a + MoneyInOneMounth
	
	// CompoundInitial
//	ratespart1 := 1+c
//	ratespart2 := a * ratespart1
//	ratespart3 := math.Pow(ratespart2, d)
//	CompoundInitial := ratespart3
	// ContributionEffect
//	ratespart4 := ratespart3 - 1
//	ratespart5 := ratespart4 / c

//	ContributionEffect := ratespart5

//	finalAmount := CompoundInitial + ContributionEffect

//	interest := finalAmount - totalContributions

	// USD convertation
//	usdFinalAmount := finalAmount / 38.5
//	finalandinterest := finalAmount + interest
//	usdInterestRateandfinal := finalandinterest / 38.5
	
	
//	fmt.Println("=== Dream Fund Calculator ===")
//	fmt.Println("Initial Data:")
//	fmt.Println("Initial amount: ", a," UAH")
//	fmt.Println("Monthly Income: ", b," UAH")
//	fmt.Println("Interest rate: ", c, "%")
//	fmt.Println("Term: 2 years(", d," months)")
//	fmt.Println(" ")
//	fmt.Println("Results:")
//	fmt.Println("Entire sum of money: ", finalAmount," UAH")
//	fmt.Println("Counted up interest: ", interest," UAH")
//	fmt.Println("Total: ", finalAmount + interest," UAH")
//	fmt.Println("In USD")
//	fmt.Println("Entire sum of money: ", usdFinalAmount)
//	fmt.Println("Final amount: ", usdInterestRateandfinal," USD")

//}

