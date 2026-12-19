## 1. Why did you use a map instead of a slice for the Library?

I used a map to store books because every book has a unique ID. A map allows me to find a book using its ID. It also helps me check if a book already exists. This makes adding, borrowing, and returning books easier.

## 2. Why does a method need a pointer receiver?

A pointer receiver allows a method to change the original object.Without a pointer receiver, the method would work with a copy of the account. The original balance would not be updated.

## 3. How does Company print different Employee types?

I created an Employee interface with the GetDetails method. Both FullTimeEmployee and PartTimeEmployee have this method. The Company stores employees using the Employee interface. This allows the program to store and display different employee types in one map

## 4. How would you change the Library to list books in the order they were added?

A map does not keep the order in which books were added. I would use a slice to store the book IDs in the order they were added
## 5. Self-check: What did you learn and change?

During this assignment, I learned how to use structs, methods, maps, slices, interfaces, and pointers in Go. I also learned how to work with errors ,.I tested my program by adding books, calculating shapes, adding employees, and making bank transactions. When I found errors, I corrected the code and tested it again.