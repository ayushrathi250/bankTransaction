package routes

import (
	"github.com/gorilla/mux"
	"github.com/ayushrathi250/bankTransaction/pkg/controllers"
)

func RegisterBankRoutes(router *mux.Router) {
	router.HandleFunc("/customer", controllers.CreateCustomer).Methods("POST")
	router.HandleFunc("/account", controllers.OpenAccount).Methods("POST")
	router.HandleFunc("/deposit", controllers.Deposit).Methods("POST")
	router.HandleFunc("/withdraw", controllers.Withdraw).Methods("POST")
	router.HandleFunc("/transfer", controllers.Transfer).Methods("POST")
	router.HandleFunc("/transactions/{accountId}", controllers.GetLastTransactions).Methods("GET")
}
