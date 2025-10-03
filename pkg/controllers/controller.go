package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/ayushrathi250/bankTransaction/pkg/models"
	"github.com/ayushrathi250/bankTransaction/pkg/config"
	"github.com/gorilla/mux"
)

// Create Customer
func CreateCustomer(w http.ResponseWriter, r *http.Request) {
	var customer models.Customer
	json.NewDecoder(r.Body).Decode(&customer)
	config.DB.Create(&customer)
	json.NewEncoder(w).Encode(customer)
}

// Open Account
func OpenAccount(w http.ResponseWriter, r *http.Request) {
	var account models.Account
	json.NewDecoder(r.Body).Decode(&account)
	account.Balance = 0 // new account starts with 0 balance
	config.DB.Create(&account)
	json.NewEncoder(w).Encode(account)
}

// Deposit
func Deposit(w http.ResponseWriter, r *http.Request) {
    var txn models.Transaction
    if err := json.NewDecoder(r.Body).Decode(&txn); err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    var account models.Account
    // Look up account using account_no instead of ID
    result := config.DB.Where("account_no = ?", txn.ToAccID).First(&account)
    if result.Error != nil {
        http.Error(w, "Account not found", http.StatusNotFound)
        return
    }

    // Increment balance
    account.Balance += txn.Amount
    config.DB.Save(&account)

    // Log the transaction
    txn.Type = "deposit"
    config.DB.Create(&txn)

    // Return updated account info
    json.NewEncoder(w).Encode(account)
}


// Withdraw
func Withdraw(w http.ResponseWriter, r *http.Request) {
	var txn models.Transaction
	json.NewDecoder(r.Body).Decode(&txn)

	var account models.Account
	config.DB.First(&account, txn.FromAccID)
	if account.Balance < txn.Amount {
		http.Error(w, "Insufficient balance", http.StatusBadRequest)
		return
	}
	account.Balance -= txn.Amount
	config.DB.Save(&account)

	txn.Type = "withdraw"
	config.DB.Create(&txn)

	json.NewEncoder(w).Encode(account)
}

// Transfer
func Transfer(w http.ResponseWriter, r *http.Request) {
	var txn models.Transaction
	json.NewDecoder(r.Body).Decode(&txn)

	var fromAcc, toAcc models.Account
	config.DB.First(&fromAcc, txn.FromAccID)
	config.DB.First(&toAcc, txn.ToAccID)

	if fromAcc.Balance < txn.Amount {
		http.Error(w, "Insufficient balance", http.StatusBadRequest)
		return
	}

	fromAcc.Balance -= txn.Amount
	toAcc.Balance += txn.Amount

	config.DB.Save(&fromAcc)
	config.DB.Save(&toAcc)

	txn.Type = "transfer"
	config.DB.Create(&txn)

	json.NewEncoder(w).Encode(txn)
}

// Last 10 Transactions
func GetLastTransactions(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	accID, _ := strconv.Atoi(params["accountId"])

	var txns []models.Transaction
	config.DB.Where("from_acc_id = ? OR to_acc_id = ?", accID, accID).
		Order("created_at desc").Limit(10).Find(&txns)

	json.NewEncoder(w).Encode(txns)
}
