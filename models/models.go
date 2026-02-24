package models

import "time"

type Book struct {
	Title      string `json:"title"`
	Author     string `json:"author"`
	Id         string `json:"id"`
	IsBorrowed bool   `json:"isBorrowed"`
}

type Borrower struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Id    string `json:"id"`
}

type Transaction struct {
	Id         string    `json:"id"`
	BookId     string    `json:"book_id"`
	BorrowerId string    `json:"borrower_id"`
	BorrowDate time.Time `json:"borrow_date"`
	ReturnDate time.Time `json:"return_date"`
}
