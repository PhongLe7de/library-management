package library

import (
	"Library/models"
	"fmt"
	"net/mail"
	"time"
)

type Library struct {
	book        map[string]models.Book
	borrower    map[string]models.Borrower
	transaction map[string]models.Transaction
}

// Construtor
func NewLibrary() *Library {
	return &Library{
		book:        make(map[string]models.Book),
		borrower:    make(map[string]models.Borrower),
		transaction: make(map[string]models.Transaction),
	}
}

func (l *Library) AddBookStore(title, author, id *string) error {
	if err := l.ValidateBook(title); err != nil {
		return err
	}

	l.book[*id] = models.Book{
		Title:  *title,
		Author: *author,
		Id:     *id,
	}
	return nil
}

// b450e240-e2f7-4fba-9890-103b6cfc99ca, dbbf03ae-cbb2-4851-a60b-81355d547f1d
func (l *Library) GetBook(bookId *string) (*models.Book, error) {
	book, ok := l.book[*bookId]
	if !ok {
		return &models.Book{}, fmt.Errorf("BookId is invalid")
	}
	return &book, nil
}

func (l *Library) GetBooks() ([]models.Book, error) {
	if len(l.book) == 0 {
		return nil, fmt.Errorf("Book list is empty")
	}

	books := make([]models.Book, 0, len(l.book))
	for _, b := range l.book {
		books = append(books, b)
	}

	return books, nil
}

func (l *Library) AddBorrower(name, email, id string) error {
	err := ValidateUserRegister(&email)
	if err != nil {
		return err
	}

	l.borrower[id] = models.Borrower{
		Name:  name,
		Email: email,
		Id:    id,
	}
	return nil
}

func (l *Library) GetBorrower(borrowerId *string) (models.Borrower, error) {
	borrower, ok := l.borrower[*borrowerId]
	if !ok {
		return models.Borrower{}, fmt.Errorf("Borrower id is invalid")
	}
	return borrower, nil
}

func (l *Library) GetBorrowers() ([]models.Borrower, error) {
	if len(l.borrower) == 0 {
		return nil, fmt.Errorf("user list is empty")
	}
	users := make([]models.Borrower, 0, len(l.borrower))
	for _, b := range l.borrower {
		users = append(users, b)
	}
	return users, nil
}

func (l *Library) BorrowBook(id, bookId, borrowerId *string) error {
	book, err1 := l.GetBook(bookId)
	if err1 != nil {
		return err1
	}

	if book.IsBorrowed == true {
		return fmt.Errorf("Book is already borrowed")
	}

	if _, transactionExit := l.transaction[*bookId]; transactionExit {
		return fmt.Errorf("Transaction is already borrowed")
	}

	_, err2 := l.GetBorrower(borrowerId)
	if err2 != nil {
		return err2
	}

	l.transaction[*id] = models.Transaction{
		Id:         *id,
		BookId:     *bookId,
		BorrowerId: *borrowerId,
		BorrowDate: time.Now(),
	}

	book.IsBorrowed = true
	l.book[*bookId] = *book

	return nil
}

func (l *Library) GetBorrowHistory(borrowerId *string) ([]models.Transaction, error) {
	borrower, err := l.GetBorrower(borrowerId)

	if err != nil {
		return nil, err
	}

	if len(l.transaction) == 0 {
		return nil, fmt.Errorf("Transaction list is empty")
	}

	borrowHistory := make([]models.Transaction, 0, len(l.transaction))
	for _, t := range l.transaction {
		if t.BorrowerId == borrower.Id {
			borrowHistory = append(borrowHistory, t)
		}
	}
	return borrowHistory, nil
}

func (l *Library) ReturnBook(bookId *string) error {
	book, err1 := l.GetBook(bookId)
	if err1 != nil {
		return err1
	}
	book.IsBorrowed = false
	l.book[*bookId] = *book

	bookTransaction := l.transaction[*bookId]
	bookTransaction.ReturnDate = time.Now()
	l.transaction[*bookId] = bookTransaction
	return nil
}

func (l *Library) ValidateBook(title *string) error {
	for _, b := range l.book {
		if b.Title == *title {
			return fmt.Errorf("book title %v is exists", b.Title)
		}
	}
	return nil
}

func ValidateUserRegister(email *string) error {
	_, err := mail.ParseAddress(*email)
	if err != nil {
		return fmt.Errorf("invalid email")
	}
	return nil
}
