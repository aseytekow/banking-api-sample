package main

import (
	"os"

	"github.com/aseytekow/banking-api-sample/actions"
	"github.com/aseytekow/banking-api-sample/db"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func main() {
	if err := godotenv.Load(); err != nil {
		logrus.Fatalf("Failed to load .env file! Error: %v", err.Error())
	}

	db := db.DBConnect()

	if result := db.QueryRow("CREATE TABLE IF NOT EXISTS ACCOUNTS(ID SERIAL PRIMARY KEY, BALANCE DECIMAL, CREATED_AT TEXT, DELETED_AT TEXT)"); result.Err() != nil {
		logrus.Fatalf("Failed to create ACCOUNTS table! Error: %v", result.Err())
	}

	if result := db.QueryRow("CREATE TABLE IF NOT EXISTS TRANSACTIONS(ID SERIAL PRIMARY KEY, ACC_ID INT, TO_ACC_ID INT, BALANCE DECIMAL, TYPE VARCHAR(20), TRANSACTION_DATE TEXT)"); result.Err() != nil {
		logrus.Fatalf("Failed to create TRANSACTIONS table! Error: %v", result.Err())
	}

	server := gin.Default()

	server.POST("/api/accounts", actions.CreateAccount)
	server.GET("/api/accounts", actions.GetAllAccounts)
	server.GET("/api/accounts/:id", actions.GetAccount)
	server.PUT("/api/accounts/deposit/:id/:balance", actions.Deposit)
	server.PUT("/api/accounts/withdraw/:id/:balance", actions.Withdraw)
	server.PUT("/api/accounts/transfer/:from_id/:to_id/:balance", actions.Transfer)
	server.GET("/api/accounts/transactions", actions.Transactions)
	server.GET("/api/accounts/transactions/:id", actions.Transactions)

	server.Run(os.Getenv("PORT"))
}
