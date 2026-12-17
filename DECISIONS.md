1. Library keeps books in a map, and BankAccount keeps transactions in a slice. Why does each collection fit its job? What would get worse if you swapped them?

   The Library uses a map[string]Book because books are uniquely identified by their ID, and we need fast
   O
   (
   1
   )
   O(1) lookups for operations like BorrowBook and ReturnBook. The BankAccount uses a []Transaction slice because transactions are chronological records where the insertion order matters, and we mostly just append new records. If swapped, the library would require slow
   O
   (
   N
   )
   O(N) linear searches to find a book by ID, and the bank would lose the chronological order of transactions since maps in Go are unordered.
2. Name one of your methods that must have a pointer receiver. What exactly goes wrong with a value receiver, and how did you check it?

   The Deposit(amount float64) error method in the BankAccount struct must have a pointer receiver (*BankAccount). If it used a value receiver, Go would create a copy of the struct, meaning the Balance field would be updated on the copy instead of the original account, making the deposit fail silently. I checked this during development by calling Deposit(100) followed by GetBalance(); with a value receiver, the balance remained 0.00, but with a pointer receiver, it correctly updated to 100.
3.  Company keeps two kinds of employees in one map. How does ListEmployees print the right details for each kind without knowing the concrete type?

    The Company struct stores employees in a map[uint64]Employee, where Employee is an interface. Both FullTimeEmployee and PartTimeEmployee implement this interface by providing their own specific GetDetails() string method. When ListEmployees() iterates over the map and calls emp.GetDetails(), Go uses dynamic dispatch to automatically invoke the correct concrete implementation based on the underlying struct, without needing to know the exact type at compile time.
4. Change request (describe, do not implement): the library must list available books in the order they were added. What do you change in your types and methods, and why?

   To preserve the insertion order, I would add a []string slice named bookOrder to the Library struct to keep track of the sequence of added book IDs. In the AddBook method, I would append the new book's ID to this slice whenever a book is successfully added. Then, in ListAvailableBooks, instead of iterating over the unordered map, I would iterate over the bookOrder slice, look up each ID in the map, and append it to the result only if IsBorrowed is false.
