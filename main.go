package main

import (
	"Library/library"
	"Library/utils"
	"fmt"
)

func main() {
	lib := library.NewLibrary() //Pointer

	for {

		fmt.Println("📚 CHUONG TRINH QUAN LY THU VIEN")
		fmt.Println("1. Them sach")
		fmt.Println("2. Xem danh sach sach")
		fmt.Println("3. Them nguoi muon")
		fmt.Println("4. Xem danh sach nguoi muon")
		fmt.Println("5. Muon sach")
		fmt.Println("6. Xem lich su muon")
		fmt.Println("7. Tra sach")
		fmt.Println("8. Tim kiem sach")
		fmt.Println("9. Thoat")
		choice := utils.GetPostiveInt("👉 Chon chuc nang: ")
		utils.ClearScreen()

		switch choice {
		case 1:
			fmt.Println("-=-=-=-=- Add Book -=-=-=-=-")
			if err := library.AddBook(lib); err != nil {
				fmt.Println("❌ Failed to add book:", err)
			}

		case 2:
			fmt.Println("-=-=-=-=- View Book List -=-=-=-=-")
			if err := library.ListBooks(lib); err != nil {
				fmt.Println("❌ Failed to list books:", err)
			}

		case 3:
			fmt.Println("-=-=-=-=- Add Borrower -=-=-=-=-")
			if err := library.AddBorrower(lib); err != nil {
				fmt.Println("❌ Failed to add borrower:", err)
			}
		case 4:
			fmt.Println("-=-=-=-=- View Borrower List -=-=-=-=-")
			if err := library.ListBorrowers(lib); err != nil {
				fmt.Println("❌ Failed to list borrowers:", err)
			}
		case 5:
			fmt.Println("-=-=-=-=- Borrow Book -=-=-=-=-")
			if err := library.BorrowBook(lib); err != nil {
				fmt.Println("❌ Failed to borrow book:", err)
			}
		case 6:
			fmt.Println("-=-=-=-=- View Borrowing History -=-=-=-=-")
			if err := library.ListBorrowHistory(lib); err != nil {
				fmt.Println("❌ Failed to retrieve borrowing history:", err)
			}
		case 7:
			fmt.Println("-=-=-=-=- Return Book -=-=-=-=-")
			if err := library.ReturnBook(lib); err != nil {
				fmt.Println("❌ Failed to return book:", err)
			}
		case 8:
			fmt.Println("-=-=-=-=- Search Book -=-=-=-=-")
			if err := library.SearchBook(lib); err != nil {
				fmt.Println("❌ Failed to search book:", err)
			}
		case 9:
			return
		default:
			fmt.Println("❌ Invalid choice!")
		}

		utils.ReadInput("Press enter to continue...")
	}
}
