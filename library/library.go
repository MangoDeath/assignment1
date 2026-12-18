package library

import "fmt"

type Book struct {
	ID         string	
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil

}
func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]

	if !exists {
		return fmt.Errorf("book not found")
	}

	if book.IsBorrowed {
		return fmt.Errorf("book is already borrowed")
	}
	book.IsBorrowed = true
	l.books[id] = book

	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]

	if !exists {
		return fmt.Errorf("book not found")
	}

	if !book.IsBorrowed {
		return fmt.Errorf("book is not borrowed")
	}

	book.IsBorrowed = false
	l.books[id] = book

	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var availableBooks []Book

	for _, book := range l.books {
		if !book.IsBorrowed {
			availableBooks = append(availableBooks, book)
		}
	}

	return availableBooks
}

func LibraryMenu(lib *Library) {

	lib := NewLibrary()

	for {
		fmt.Println("===========LIBRARY MENU===========")
		fmt.Println("1. Add Book   2. Borrow   3. Return    4. List Available   0. Back")
		var choice int
		fmt.Println("Chose an option: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:

			var id string
			var title string
			var author string

			fmt.Println("Enter id for your book")
			fmt.Scan(&id)
			fmt.Println("Title: ")
			fmt.Scan(&title)
			fmt.Println("Author: ")
			fmt.Scan(&author)

			book := Book{ID: id, Title: title, Author: author, IsBorrowed: false}
			lib.AddBook(book)
			
			err := lib.AddBook(book)

			if err != nil {
				fmt.Println("Error", err)
			} else {
				fmt.Println("Book addes succesfully!")
			}
		case 2:
			var id string
			fmt.Println("Enter book id")
			fmt.Scan(&id)

			err := lib.BorrowBook(id)

			if err != nil {
				fmt.Println("error", err)
			} else {
				fmt.Println("Book was borrowed succesfully")
			}

		case 3:
			var id string
			fmt.Println("Enter Book id ")
			fmt.Scan(&id)

			err := lib.ReturnBook(id)
			if err != nil {
				fmt.Println("error", err)
			} else {
				fmt.Println("Book was returned  succesfully")
			}
		
		case 4:
			books := lib.ListAvailableBooks()
			if len(books) == 0{
				fmt.Println("No available books")

			}else{
				for _, book := range books{
					var available string 

					if book.IsBorrowed {
						available = "YES"
					}else{
						available = "NO"
					}
					fmt.Println("====================")
					fmt.Println("ID:", book.ID)
					fmt.Println("Title: ", book.Title)
					fmt.Println("Author: ", book.Author)
					fmt.Println("Is available: ",available)
				}
			}
		case 0:
			fmt.Println("Returning to the main menu...")
			return

		default: fmt.Println("Invalid choice !")

		}

	}

}
