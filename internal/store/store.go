package store

import (
	"database/sql"
	"errors"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"github.com/eazhilamuthan/visa-assesment/internal/model"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrAccountNotFound = errors.New("account not found")
	ErrInvalidOpType   = errors.New("invalid operation type")
)

// Add the op-type id constants
// const (

// )

type Store struct {
	db *sql.DB
}

func New(dataSourceName string) (*Store, error) {
	db, err := sql.Open("sqlite3", dataSourceName)
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS accounts (
		account_id INTEGER PRIMARY KEY AUTOINCREMENT,
		document_number TEXT NOT NULL UNIQUE
	);

	CREATE TABLE IF NOT EXISTS operation_types (
		operation_type_id INTEGER PRIMARY KEY,
		description TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS transactions (
		transaction_id INTEGER PRIMARY KEY AUTOINCREMENT,
		account_id INTEGER NOT NULL,
		operation_type_id INTEGER NOT NULL,
		amount REAL NOT NULL,
		balance REAL NOT NULL,
		event_date TEXT NOT NULL,
		FOREIGN KEY (account_id) REFERENCES accounts(account_id),
		FOREIGN KEY (operation_type_id) REFERENCES operation_types(operation_type_id)
	);

	INSERT OR IGNORE INTO operation_types (operation_type_id, description) VALUES
		(1, 'Normal Purchase'),
		(2, 'Purchase with installments'),
		(3, 'Withdrawal'),
		(4, 'Credit Voucher');
	`
	_, err := s.db.Exec(schema)
	return err
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) CreateAccount(documentNumber string) (model.Account, error) {
	res, err := s.db.Exec("INSERT INTO accounts (document_number) VALUES (?)", documentNumber)
	if err != nil {
		return model.Account{}, err
	}
	id, _ := res.LastInsertId()
	return model.Account{AccountID: id, DocumentNumber: documentNumber}, nil
}

func (s *Store) GetAccount(id int64) (model.Account, error) {
	var a model.Account
	err := s.db.QueryRow("SELECT account_id, document_number FROM accounts WHERE account_id = ?", id).
		Scan(&a.AccountID, &a.DocumentNumber)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNotFound
	}
	return a, err
}

func (s *Store) CreateTransaction(accountID int64, opTypeID int, amount float64) (model.Transaction, error) {
	// Verify account exists
	if _, err := s.GetAccount(accountID); err != nil {
		if errors.Is(err, ErrNotFound) {
			return model.Transaction{}, ErrAccountNotFound
		}
		return model.Transaction{}, err
	}

	// Verify operation type exists
	var exists bool
	err := s.db.QueryRow("SELECT 1 FROM operation_types WHERE operation_type_id = ?", opTypeID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		println(err.Error())
		return model.Transaction{}, ErrInvalidOpType
	}
	if err != nil {
		println(err.Error())
		return model.Transaction{}, err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return model.Transaction{}, err
	}
	defer tx.Rollback()

	var transactions []model.Transaction
	rows, err := tx.Query("SELECT transaction_id, account_id, operation_type_id, amount, balance from transactions WHERE account_id = ? AND balance < 0 AND operation_type_id != 4 ORDER BY transaction_id ASC", accountID)
	if err != nil {
		return model.Transaction{}, err
	}
	for rows.Next() {
		var transaction model.Transaction
		if err := rows.Scan(&transaction.TransactionID, &transaction.AccountID, &transaction.OperationTypeID, &transaction.Amount, &transaction.Balance); err != nil {
			rows.Close()
			return model.Transaction{}, err
		}
		transactions = append(transactions, transaction)
	}
	rows.Close()

	balance := amount
	if opTypeID == 4 {
		values := map[int]float64{}
		for i := 0; i < len(transactions); i++ {
			tempBalance := transactions[i].Balance + balance
			if tempBalance >= 0 {
				balance = tempBalance
				values[int(transactions[i].TransactionID)] = 0
			} else {
				balance = 0
				values[int(transactions[i].TransactionID)] = tempBalance
			}
		}

		for txID, newBalance := range values {
			if _, err := tx.Exec("Update transactions SET balance = ? where transaction_id = ?", newBalance, txID); err != nil {
				return model.Transaction{}, err
			}
		}
	}

	// Enforce sign: purchases (1,2) and withdrawals (3) must be negative, credit voucher (4) must be positive
	switch opTypeID {
	case 1, 2, 3:
		if balance > 0 {
			amount = -amount
			balance = -balance
		}
	case 4:
		if balance < 0 {
			amount = -amount
			balance = -balance
		}
	}

	now := time.Now().UTC()
	res, err := tx.Exec(
		"INSERT INTO transactions (account_id, operation_type_id, amount, balance, event_date) VALUES (?, ?, ?, ?, ?)",
		accountID, opTypeID, amount, balance, now.Format(time.RFC3339Nano),
	)
	if err != nil {
		return model.Transaction{}, err
	}
	id, _ := res.LastInsertId()

	if err := tx.Commit(); err != nil {
		return model.Transaction{}, err
	}

	return model.Transaction{
		TransactionID:   id,
		AccountID:       accountID,
		OperationTypeID: opTypeID,
		Amount:          amount,
		Balance:         balance,
		EventDate:       now,
	}, nil
}
