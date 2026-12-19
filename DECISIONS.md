# DECISIONS

## 1. Why the library uses a map and the bank uses a slice

In `library/library.go`, books are stored in a `map[string]Book` with the book ID as the key. This lets `BorrowBook` find a book by its ID, while a slice would need to check the books one by one. In `bank/bank.go`, the `Transactions` slice stores deposits as positive numbers and withdrawals as negative numbers. Each successful transaction is added to the end with `append`, so the slice keeps the order of the operations. A map would need a separate way to keep track of that order.

## 2. Why Deposit needs a pointer receiver

In `bank/bank.go`, `Deposit` uses a `*BankAccount` receiver because it changes the balance and updates the transaction history on the original account. A value receiver would change a copy of the struct, so the original balance and the length of the original history would stay the same. I checked this by depositing into a copy and confirming that the original account still had a balance of `0` and an empty history. After depositing into the original account, its balance was `100` and its history was `[100]`.

## 3. How Company lists different kinds of employees

In `company/company.go`, both kinds of employees are stored in one `map[uint64]Employee`. `ListEmployees` goes through the map and calls `GetDetails()` for each employee. Go calls the method for the actual type stored in that entry. A `FullTimeEmployee` returns the monthly salary, and a `PartTimeEmployee` returns the hourly rate and the hours worked.

## 4. How to list available books in the order they were added

I would add a field called `bookIDs []string` to the `Library` struct alongside the `books` map. In `AddBook`, I would append an ID to that slice after the book is successfully added, so duplicate IDs stay out of the slice. `ListAvailableBooks` would go through the IDs in order, look up each book in the map, and include only books that are available. This keeps the lookup by ID and gives the list the same order in which the books were added.

## 5. Self-check results

I did a self-check by running `go run .`, checking the main menu, and confirming that `go vet ./...` finished without reporting any issues. The library rejected a duplicate ID and a request to borrow a missing book, and the 3–4–5 triangle showed an area of `6.00` and a perimeter of `12.00`. The bank rejected a deposit of `0` and a withdrawal above the balance, and its history contained only the successful operations `[100 -30]`. The clearest name is `BorrowBook` because it tells me what the method does. The least clear name is `l` because I have to read the method declaration to see that it stands for the library. I kept the code as it was after the self-check because all the actions I checked worked.
