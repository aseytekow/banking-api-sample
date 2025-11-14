package actions

import (
	"fmt"
	"time"

	"github.com/aseytekow/banking-api-sample/db"
	"github.com/aseytekow/banking-api-sample/models"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var dbc = db.DBConnect()

func CreateAccount(c *gin.Context) {
	query := fmt.Sprintf("INSERT INTO ACCOUNTS(BALANCE, CREATED_AT) VALUES(%v, '%v')", 0.0, time.DateTime)

	if result := dbc.QueryRow(query); result.Err() != nil {
		logrus.Fatalf("Failed to create account! Error: %v", result.Err())
	}

	c.JSON(200, gin.H{
		"status": "OK",
	})
}

func GetAllAccounts(c *gin.Context) {
	var accounts []models.Account

	query := "SELECT ID, BALANCE, CREATED_AT, DELETED_AT FROM ACCOUNTS"
	result, err := dbc.Query(query)

	if err != nil {
		logrus.Fatalf("Failed to select accounts! Error: %v", err.Error())
	}

	for result.Next() {
		var account models.Account
		result.Scan(&account.ID, &account.Balance, &account.Created, &account.Deleted)
		accounts = append(accounts, account)
	}

	c.JSON(200, gin.H{
		"status":   "OK",
		"accounts": accounts,
	})
}

func GetAccount(c *gin.Context) {
	var id = c.Param("id")
	var account models.Account

	query := fmt.Sprintf("SELECT ID, BALANCE, CREATED_AT, DELETED_AT FROM ACCOUNTS WHERE ID = '%v'", id)
	result := dbc.QueryRow(query)

	if result.Err() != nil {
		logrus.Fatalf("Failed to select account! Error: %v", result.Err())
	}

	result.Scan(&account.ID, &account.Balance, &account.Created, &account.Deleted)

	c.JSON(200, gin.H{
		"status":  "OK",
		"account": account,
	})
}

func Deposit(c *gin.Context) {
	var id = c.Param("id")
	var balance = c.Param("balance")

	query := fmt.Sprintf("UPDATE ACCOUNTS SET BALANCE = BALANCE + %v WHERE ID = '%v'", balance, id)
	tquery := fmt.Sprintf("INSERT INTO TRANSACTIONS(ACC_ID, BALANCE, TYPE, TRANSACTION_DATE) VALUES(%v, %v, 'Deposit', '%v')", id, balance, time.DateTime)

	if result := dbc.QueryRow(query); result.Err() != nil {
		logrus.Fatalf("Failed to deposit money to your account! Error: %v", result.Err())
	}

	if tresult := dbc.QueryRow(tquery); tresult.Err() != nil {
		logrus.Fatalf("Failed to deposit money to your account! Error: %v", tresult.Err())
	}

	c.JSON(200, gin.H{
		"status": "OK",
	})
}

func Withdraw(c *gin.Context) {
	var id = c.Param("id")
	var balance = c.Param("balance")

	query := fmt.Sprintf("UPDATE ACCOUNTS SET BALANCE = BALANCE - %v WHERE ID = '%v'", balance, id)
	tquery := fmt.Sprintf("INSERT INTO TRANSACTIONS(ACC_ID, BALANCE, TYPE, TRANSACTION_DATE) VALUES(%v, %v, 'Withdraw', '%v')", id, balance, time.DateTime)

	if result := dbc.QueryRow(query); result.Err() != nil {
		logrus.Fatalf("Failed to withdraw money from your account! Error: %v", result.Err())
	}

	if tresult := dbc.QueryRow(tquery); tresult.Err() != nil {
		logrus.Fatalf("Failed to withdraw money from your account! Error: %v", tresult.Err())
	}

	c.JSON(200, gin.H{
		"status": "OK",
	})
}

func Transfer(c *gin.Context) {
	var fid = c.Param("from_id")
	var tid = c.Param("to_id")
	var balance = c.Param("balance")

	query1 := fmt.Sprintf("UPDATE ACCOUNTS SET BALANCE = BALANCE - %v WHERE ID = '%v'", balance, fid)
	query2 := fmt.Sprintf("UPDATE ACCOUNTS SET BALANCE = BALANCE + %v WHERE ID = '%v'", balance, tid)
	tquery := fmt.Sprintf("INSERT INTO TRANSACTIONS(ACC_ID, TO_ACC_ID, BALANCE, TYPE, TRANSACTION_DATE) VALUES(%v, %v, %v, 'Transfer', '%v')", fid, tid, balance, time.DateTime)

	if result1 := dbc.QueryRow(query1); result1.Err() != nil {
		logrus.Fatalf("Failed to withdraw money from account: %v! Error: %v", fid, result1.Err())
	}

	if result2 := dbc.QueryRow(query2); result2.Err() != nil {
		logrus.Fatalf("Failed to deposit money to account: %v! Error: %v", tid, result2.Err())
	}

	if tresult := dbc.QueryRow(tquery); tresult.Err() != nil {
		logrus.Fatalf("Transaction failed! Error: %v", tresult.Err())
	}

	c.JSON(200, gin.H{
		"status": "OK",
	})
}

func Transactions(c *gin.Context) {
	var id = c.Param("id")
	var transactions []models.Transaction
	var query string

	if id != "" {
		query = fmt.Sprintf("SELECT ID, ACC_ID, TO_ACC_ID, BALANCE, TYPE, TRANSACTION_DATE FROM TRANSACTIONS WHERE ACC_ID = %v", id)
	} else {
		query = "SELECT ID, ACC_ID, TO_ACC_ID, BALANCE, TYPE, TRANSACTION_DATE FROM TRANSACTIONS"
	}

	result, err := dbc.Query(query)

	if err != nil {
		logrus.Fatalf("Failed to fetch data from TRANSACTIONS table! Error: %v", err.Error())
	}

	for result.Next() {
		var transaction models.Transaction
		result.Scan(&transaction.ID, &transaction.AccID, &transaction.ToAccID, &transaction.Balance, &transaction.Type, &transaction.TransactionDate)
		transactions = append(transactions, transaction)
	}

	c.JSON(200, gin.H{
		"status":       "OK",
		"transactions": transactions,
	})
}
