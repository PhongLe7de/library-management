package library

import (
	"Library/utils"
	"fmt"
)

func AddBook(lib *Library) error {
	title := utils.GetNonEmptyString("Enter the title: ")
	author := utils.GetNonEmptyString("Enter the author: ")
	id := utils.GenerateId()

	err := lib.AddBookStore(&title, &author, &id)
	if err != nil {
		return err
	}

	fmt.Println("Add book successful, Id %s", id)
	fmt.Println(lib.book[id])
	return nil
}

func ListBooks(l *Library) error {
	books, err := l.GetBooks()
	if err != nil {
		return err
	}
	for _, book := range books {
		fmt.Printf("Id: %s, Title: %s, Author: %s, Is Borrowed\n", book.Id, book.Title, book.Author, book.IsBorrowed)
	}
	return nil
}

func AddBorrower(lib *Library) error {
	name := utils.GetNonEmptyString("Enter the username: ")
	email := utils.GetNonEmptyString("Enter the email: ")
	id := utils.GenerateId()

	err := lib.AddBorrower(name, email, id)
	if err != nil {
		return err
	}
	fmt.Printf("user register successful, id: %s \n", id)

	return nil
}

func ListBorrowers(lib *Library) error {
	borrowers, err := lib.GetBorrowers()
	if err != nil {
		return err
	}
	for _, borrower := range borrowers {
		fmt.Printf("Name: %s, Email: %s, Id: %s \n", borrower.Name, borrower.Email, borrower.Id)
	}
	return nil
}

func BorrowBook(lib *Library) error {
	bookId := utils.GetNonEmptyString("Enter the book id: ")
	borrowerId := utils.GetNonEmptyString("Enter the borrower id: ")
	id := utils.GenerateId()

	err := lib.BorrowBook(&id, &bookId, &borrowerId)
	if err != nil {
		return err
	}
	return nil
}

func ListBorrowHistory(lib *Library) error {
	borrowerId := utils.GetNonEmptyString("Enter the borrower id: ")
	history, err := lib.GetBorrowHistory(&borrowerId)
	if err != nil {
		return err
	}
	for _, borrowHis := range history {
		fmt.Printf("BookId: %s, BorrowId: %s, BorrowDate: %s, ReturnDate: %s", borrowHis.BookId, borrowHis.BorrowerId, borrowHis.BorrowDate, borrowHis.ReturnDate)
	}
	return nil
}

func ReturnBook(lib *Library) error {
	bookId := utils.GetNonEmptyString("Enter the returned book id: ")
	err := lib.ReturnBook(&bookId)
	if err != nil {
		return err
	}
	fmt.Printf("Return book successful, id: %s \n", bookId)
	return nil
}

func SearchBook(lib *Library) error {
	bookId := utils.GetNonEmptyString("Enter the book id: ")
	book, err := lib.GetBook(&bookId)
	if err != nil {
		return err
	}
	fmt.Printf("bookId: %s, name: %s, author: %s, status: %s \n", book.Id, book.Title, book.Author, book.IsBorrowed)
	return nil
}
