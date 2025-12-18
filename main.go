package main


import (

    "fmt"
    "github.com/bekasyl00/Assignment1/Wallet"
    "github.com/bekasyl00/Assignment1/Hotel"
    "github.com/bekasyl00/Assignment1/Employee"
    "github.com/bekasyl00/Assignment1/Gym"
)



func main() {
fmt.Println("Assignment 1 – Go Basics")


// Task 1: Hotel
h := Hotel.NewHotel()
h.AddRoom("101", "Single", 50)
h.AddRoom("102", "Double", 80)
h.CheckIn("101")
fmt.Println("Vacant rooms:")
h.ListVacantRooms()
h.CheckOut("101")


// Task 2: Employees
emps := []Employee.Employee{
Employee.NewFullTime(3000, 0.1),
Employee.NewPartTime(15, 120),
Employee.NewContractor(500, 3),
Employee.NewIntern(20, 15),
}
fmt.Println("Employees:")
for _, e := range emps {
fmt.Printf("Salary: %.2f, Hours: %d\n", e.CalculateSalary(), e.GetWorkHours())
}


// Task 3: Gym
g := Gym.NewGym()
g.AddMember(1, Gym.NewBasicMember("Alex"))
g.AddMember(2, Gym.NewPremiumMember("Maria"))
fmt.Println("Gym members:")
g.ListMembers()


// Task 4: Wallet
w := Wallet.NewWallet()
w.AddMoney(100)
w.SpendMoney(30)
fmt.Println("Wallet balance:", w.GetBalance())
}