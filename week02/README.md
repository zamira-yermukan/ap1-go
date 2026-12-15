# Week 2: Go catalog

This project models a small book catalog with a slice and a map. The slice keeps books in the order they were added, and the map finds a book's position by ID quickly. The map stores positions instead of book copies so the catalog has one source of book data. Methods use a pointer receiver when they need to update the catalog, and `All` returns a copy so callers cannot change the catalog's slice accidentally.

The Basic and Intermediate exercises from the practice sheet run after the catalog example with `go run .`.
