# Assignment 1 – Go Basics

One Go module (`github.com/nuraziz/assignment1`) with four packages modeling simple domains behind a single console menu in `main.go`.

## Project Structure

- `main.go` – top-level menu (`1 Library`, `2 Shapes`, `3 Company`, `4 Bank`, `0 Exit`)
- `library/library.go` – Exercise 1: Library Management System (`package library`)
- `shapes/shape.go` – Exercise 2: Shapes & Interfaces (`package shapes`)
- `company/company.go` – Exercise 3: Employee Management System (`package company`)
- `bank/bank.go` – Exercise 4: Bank Account Simulation (`package bank`)
- `DECISIONS.md` – answers to design questions and week 2 checkpoint notes
- `AI_USAGE.md` – record of AI tools used

## How to Run

From the project root directory:

```bash
go run .
```

To check formatting and run static analysis:

```bash
gofmt -l .
go vet ./...
```

## Sample Sessions

### 1. Library (`library/library.go`)

```text
=== Main Menu ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
> 1

--- Library Menu ---
1. Add
2. Borrow
3. Return
4. List available
0. Back
Choose an option: 1
Enter ID: B1
Enter Title: The Go Programming Language
Enter Author: Donovan
Book added successfully.

--- Library Menu ---
1. Add
2. Borrow
3. Return
4. List available
0. Back
Choose an option: 1
Enter ID: B1
Enter Title: Duplicate Book
Enter Author: Author
Error: book with this ID already exists

--- Library Menu ---
1. Add
2. Borrow
3. Return
4. List available
0. Back
Choose an option: 2
Enter Book ID to borrow: B7
Error: book does not exist

--- Library Menu ---
1. Add
2. Borrow
3. Return
4. List available
0. Back
Choose an option: 4
Available books:
- [B1] The Go Programming Language by Donovan

--- Library Menu ---
1. Add
2. Borrow
3. Return
4. List available
0. Back
Choose an option: 0
```

### 2. Shapes (`shapes/shape.go`)

```text
=== Main Menu ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
> 2

=== Shapes ===
Rectangle -> area: 12.00, perimeter: 14.00
Circle -> area: 3.14, perimeter: 6.28
Square -> area: 4.00, perimeter: 8.00
Triangle -> area: 6.00, perimeter: 12.00
```

### 3. Company (`company/company.go`)

```text
=== Main Menu ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
> 3
=== Employee List ===
[FT] ID: 1, Name: Alice, Salary: 5000.00
[PT] ID: 2, Name: Bob, Rate: 20.00, Hours: 100.00, Total: 2000.00
```

### 4. Bank (`bank/bank.go`)

```text
=== Main Menu ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
> 4

=== Bank Account ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
> 1
Amount: 0
Error: amount must be greater than 0

=== Bank Account ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
> 1
Amount: 100
Deposit successful.

=== Bank Account ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
> 2
Amount: 150
Error: insufficient funds

=== Bank Account ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
> 2
Amount: 40
Withdrawal successful.

=== Bank Account ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
> 3
Current Balance: 60.00

=== Bank Account ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
> 4
=== History ===
Deposit: 100.00
Withdrawal: 40.00

=== Bank Account ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
> 0
```
