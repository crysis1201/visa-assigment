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
		return model.Transaction{}, ErrInvalidOpType
	}
	if err != nil {
		return model.Transaction{}, err
	}

	// Enforce sign: purchases (1,2) and withdrawals (3) must be negative, credit voucher (4) must be positive
	switch opTypeID {
	case 1, 2, 3:
		if amount > 0 {
			amount = -amount
		}
	case 4:
		if amount < 0 {
			amount = -amount
		}
	}

	now := time.Now().UTC()
	res, err := s.db.Exec(
		"INSERT INTO transactions (account_id, operation_type_id, amount, event_date) VALUES (?, ?, ?, ?)",
		accountID, opTypeID, amount, now.Format(time.RFC3339Nano),
	)
	if err != nil {
		return model.Transaction{}, err
	}
	id, _ := res.LastInsertId()
	return model.Transaction{
		TransactionID:   id,
		AccountID:       accountID,
		OperationTypeID: opTypeID,
		Amount:          amount,
		EventDate:       now,
	}, nil
}
