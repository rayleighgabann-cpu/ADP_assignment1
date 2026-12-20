1. Library keeps books in a map, and BankAccount keeps transactions in a slice. Why does each collection fit its job? What would get worse if you swapped them?

   In `library/library.go`, `Library` uses a `map[string]Book` because books are uniquely identified by their ID, and we need fast O(1) lookups for operations like `BorrowBook` and `ReturnBook`. In `bank/bank.go`, `BankAccount` uses a `[]Transaction` slice because transactions are chronological records where the insertion order matters, and we mostly just append new records. If swapped, the library would require slow O(N) linear searches to find a book by ID, and the bank would lose the chronological order of transactions since maps in Go are unordered.
2. Name one of your methods that must have a pointer receiver. What exactly goes wrong with a value receiver, and how did you check it?

   The `Deposit(amount float64) error` method on the `BankAccount` struct in `bank/bank.go` must have a pointer receiver (`*BankAccount`). If it used a value receiver, Go would create a copy of the struct, meaning the `Balance` field would be updated on the copy instead of the original account, making the deposit fail silently. I checked this during development by calling `Deposit(100)` followed by `GetBalance()`; with a value receiver, the balance remained `0.00`, but with a pointer receiver, it correctly updated to `100`.
3. Company keeps two kinds of employees in one map. How does ListEmployees print the right details for each kind without knowing the concrete type?

   In `company/company.go`, the `Company` struct stores employees in a `map[uint64]Employee`, where `Employee` is an interface. Both `FullTimeEmployee` and `PartTimeEmployee` implement this interface by providing their own specific `GetDetails() string` method. When `ListEmployees()` iterates over the map and calls `emp.GetDetails()`, Go uses dynamic dispatch to automatically invoke the correct concrete implementation based on the underlying struct, without needing to know the exact type at compile time.
4. Change request (describe, do not implement): the library must list available books in the order they were added. What do you change in your types and methods, and why?

   In `library/library.go`, to preserve the insertion order, I would add a `[]string` slice named `bookOrder` to the `Library` struct to keep track of the sequence of added book IDs. In the `AddBook` method, I would append the new book's ID to this slice whenever a book is successfully added. Then, in `ListAvailableBooks`, instead of iterating over the unordered map, I would iterate over the `bookOrder` slice, look up each ID in the map, and append it to the result only if `IsBorrowed` is `false`.
5. Checkpoint – week 2 practice, 20.12.2026

Nuraziz, SE-2536. Reviewer: Nodir.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 0:56, 0 hint(s) – Circle confusion.
- Change race: Employees in order – 3/3 tests in 0:06.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: GetBalance returns the current balance
- The least clear name, and why: nothing to ask every name is clean

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                          | Req. | Topic                 | Result | My prediction                        | Did what A1 asks |
| ----------------------------- | ---- | --------------------- | ------ | ------------------------------------ | ---------------- |
| The star that does not matter | L3   | Pointer receivers     | ✓      | –                                    | yes              |
| Zero and minus                | B2   | Errors and edge cases | ✓      | Error: amount must be greater than 0 | yes              |
| Same ID twice                 | L3   | Errors and edge cases | ✓      | ASDDF                                | –                |

### Recall – my code from memory

| Question                                                                       | My answer                   | Actual code in repo                                           | Result |
| ------------------------------------------------------------------------------ | --------------------------- | ------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transactions | `Transactions []Transaction` (`bank/bank.go`)                 | ✓      |
| The exact error message when you borrow a book that does not exist.            | BOOK DOESNT EXIST           | `"book does not exist"` (`library/library.go`)                | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | WITHDRAW DEPOSIT GETBALANCE | `Deposit`, `Withdraw`, `GetBalance` (`bank/bank.go`)          | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | SHAPES                      | `strings.TrimPrefix(fmt.Sprintf("%T", s), "shapes.")`         | ✓      |
| Key type and value type of the map in Company.                                 | map[uint64]eNPLOYEE         | `map[uint64]Employee` (`company/company.go`)                  | ✓      |

### To revise before the Defence Quiz

- Review exact field names, type casing, and error message strings listed in the Recall table above.

### What I changed after the checkpoint

No Go source code changes were needed after the checkpoint because all functional checks and `go vet ./...` passed during review. Afterwards, I added the missing required `README.md` (with run instructions and sample sessions for all four exercises) and `AI_USAGE.md`, and updated `DECISIONS.md` to fix formatting, include exact file paths (`library/library.go`, `bank/bank.go`, `company/company.go`), and note the exact code details alongside my checkpoint recall table.
