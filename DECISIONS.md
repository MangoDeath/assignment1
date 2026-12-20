Question 1 — Why use a map in Library and a slice in Bank?
In library.go, I used a map because every book has a unique ID. The map allows me to find books directly by their ID without searching through every book. In bank.go, I used a slice because transactions need to be stored in the order they happened. If I used a slice for books, searching by ID would be slower, and if I used a map for transactions, their order would not be guaranteed.

Question 2 — Why do you need a pointer receiver?
In bank.go, the Deposit() method uses a pointer receiver because it needs to change the original bank account. When money is deposited, the balance of the account must increase. Without a pointer receiver, the method would work with a copy of the account, and the original balance would not change.

The question additionally asks how you checked it. We will test this below, then add your actual result to the answer.
Question 3 — How does Company use an interface?
In company.go, the Employee interface contains the GetDetails() method. Both FullTimeEmployee and PartTimeEmployee implement this method. Because of this, I can store both employee types in the same map. When ListEmployees() calls GetDetails(), Go uses the method of the actual employee type.

Question 4 — How would you list books in insertion order?
I would add a slice called bookOrder with the type []string to the Library struct. When AddBook() successfully adds a new book, I would append its ID to this slice. In ListAvailableBooks(), I would loop through the IDs in the slice and find each book in the map. This would allow me to keep the original map and display books in the order they were added.