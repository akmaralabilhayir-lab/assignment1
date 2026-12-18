## Checkpoint – week 2 practice, 18.12.2026

Akmaral, SE - 2518. Reviewer: Aldina.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 2.
- Sabotage: found the bug in 0:45, 0 hint(s) – Deposit loses its star.
- Change race: Employees in order – 3/3 tests in 5:05.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: ListAvailableBooks is the clearest name because it clearly describes that the function returns books that are currently available.
- The least clear name, and why: lib is the least clear name because it is an abbreviation; library would be easier to understand.

#### Requirements sweep

| ID  | Requirement                                                                       | Result  | Note                                                                     |
| --- | --------------------------------------------------------------------------------- | ------- | ------------------------------------------------------------------------ |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK      | –                                                                        |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK      | –                                                                        |
| L3  | AddBook refuses a duplicate ID                                                    | OK      | –                                                                        |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK      | –                                                                        |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK      | –                                                                        |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK      | –                                                                        |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK      | –                                                                        |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK      | –                                                                        |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK      | –                                                                        |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK      | –                                                                        |
| C1  | Employee interface with GetDetails() string                                       | OK      | –                                                                        |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK      | –                                                                        |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK      | –                                                                        |
| C4  | AddEmployee refuses a duplicate ID                                                | OK      | –                                                                        |
| C5  | ListEmployees prints the details of every employee                                | OK      | –                                                                        |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK      | –                                                                        |
| B2  | Deposit refuses 0 and negative amounts                                            | Problem | Deposit accepted 0 because it checked amount < 0 instead of amount <= 0. |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK      | –                                                                        |
| B4  | GetBalance() returns the balance                                                  | OK      | –                                                                        |
| B5  | Only successful operations go into the history                                    | OK      | –                                                                        |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK      | –                                                                        |

Not tried in class: P1, P2.

### Fix before Sunday 23:59

- [ ] B2 – Deposit accepted 0 because the condition used amount < 0 instead of amount <= 0. I changed it to amount <= 0. _(Sabotage hunt)_
- [ ] B2 – Deposit accepted 0 because it checked amount < 0 instead of amount <= 0. _(Official check by Aldina)_

### Ping-pong cards I answered

| Card             | Req. | Topic      | Result | My prediction                        | Did what A1 asks |
| ---------------- | ---- | ---------- | ------ | ------------------------------------ | ---------------- |
| 3-4-5            | S2   | Interfaces | ✓      | Triangle area: 6.00 perimeter: 12.00 | yes              |
| Same list twice? | L6   | Maps       | ✓      | B1, B2, B3, B4                       | yes              |
| Forget make      | L2   | Maps       | ✓      | –                                    | –                |

### Recall – my code from memory

| Question                                                                       | My answer                                                                              | Result |
| ------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | transactions []string                                                                  | ✓      |
| The exact error message when you borrow a book that does not exist.            | book with ID X9 not found                                                              | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw, GetBalance, and GetTransactions use *BankAccount pointer receivers. | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | The loop calls shapeName, which uses a type switch on shape.(type).                    | ✓      |
| Key type and value type of the map in Company.                                 | Key type: uint64. Value type: Employee.                                                | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint


- Updated `ListEmployees` to sort employee IDs before printing, so employees are always listed in ID order.
- Restored the `Deposit` validation to use `amount <= 0`, so zero and negative deposits are refused.
- Ran `go test ./...` and `go vet ./...`; both completed successfully.

# My Decisions

## 1. Map and slice

The `Library` in `library/library.go` keeps books in a `map[string]Book` because every book has a unique ID. The map allows methods such as `BorrowBook` and `ReturnBook` to find a book directly by its ID. `BankAccount` in `bank/bank.go` keeps transactions in a slice because their order is important. If I swapped them, finding books would be less convenient and transaction history would not reliably preserve its order.

## 2. Pointer receiver

The `Deposit` method in `bank/bank.go` must use a `*BankAccount` pointer receiver. The method changes the account balance and appends a transaction to its history. With a value receiver, it would change only a copy of the account, and the original balance would stay unchanged. I checked this during the checkpoint by removing the pointer and observing that the deposit was not saved.

## 3. Employee interface

The `Company` in `company/company.go` stores values of type `Employee` in a `map[uint64]Employee`. Both `FullTimeEmployee` and `PartTimeEmployee` implement the `GetDetails()` method. `ListEmployees` calls `GetDetails()` through the interface. Go automatically runs the method belonging to the concrete employee type stored in the map.

## 4. Books in insertion order

I would add a `bookOrder []string` field to the `Library` struct. `AddBook` would append the ID of every successfully added book to this slice. `ListAvailableBooks` would loop through `bookOrder`, use each ID to get the book from the map, and return only books that are not borrowed. I would keep the map because it is still useful for quickly finding a book by ID.

## 5. Checkpoint

I completed the checkpoint as a self-check and ran the required Library, Shapes and Bank scenarios. The check showed that `Deposit` must use `amount <= 0`, otherwise a zero deposit is accepted. I also confirmed that the 3-4-5 triangle prints area `6.00` and perimeter `12.00`. After the checkpoint, I updated `ListEmployees` to sort employee IDs before printing, so the output order is consistent.