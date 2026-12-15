package main

import (
	"fmt"

	"catalogapp/catalog"
)

// B1: Member stores a person's ID and contact details.
type Member struct {
	ID    int
	Name  string
	Email string
}

// I1: A pointer receiver updates the original Shelf.
type Shelf struct {
	titles []string
}

func (s *Shelf) Add(title string) {
	s.titles = append(s.titles, title)
}

// I2: Group books by author. Appending in input order preserves title order.
func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	groups := make(map[string][]catalog.Book)
	for _, book := range books {
		groups[book.Author] = append(groups[book.Author], book)
	}
	return groups
}

// I4: emptyFinder satisfies catalog.Finder and always reports a missing book.
type emptyFinder struct{}

func (emptyFinder) FindByID(int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

func runExercises() {
	fmt.Println("\nBasic exercises")

	// B1: named fields, zero value, then field-by-field assignment.
	member := Member{ID: 1, Name: "Aigerim", Email: "aigerim@example.com"}
	var zeroMember Member
	var filledMember Member
	filledMember.ID = 2
	filledMember.Name = "Daniyar"
	filledMember.Email = "daniyar@example.com"
	fmt.Printf("B1 named fields: %+v\n", member)
	fmt.Printf("B1 zero value:   %+v\n", zeroMember)
	fmt.Printf("B1 field by field: %+v\n", filledMember)

	// B2: appending within capacity shares the backing array; the last append grows it.
	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)
	fmt.Printf("B2 len/cap: s=%d/%d t=%d/%d u=%d/%d\n", len(s), cap(s), len(t), cap(t), len(u), cap(u))

	// B3: the ok result distinguishes a present zero from a missing name.
	scores := map[string]int{"aigerim": 0, "daniyar": 85}
	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		if score, ok := scores[name]; ok {
			fmt.Printf("B3 %s: score %d (present)\n", name, score)
		} else {
			fmt.Printf("B3 %s: no such student\n", name)
		}
	}

	// B4: count books per year, then print the 2022 total.
	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Let's Go Further", Author: "Alex Edwards", Year: 2022},
	}
	countByYear := make(map[int]int)
	for _, book := range books {
		countByYear[book.Year]++
	}
	fmt.Printf("B4 books from 2022: %d\n", countByYear[2022])

	fmt.Println("\nIntermediate exercises")

	// I1: the pointer receiver makes the appended title visible to the caller.
	shelf := Shelf{}
	shelf.Add("Go")
	fmt.Printf("I1 titles: %v (count %d)\n", shelf.titles, len(shelf.titles))

	// I2: print the titles written by one author.
	grouped := byAuthor(books)
	fmt.Print("I2 Alex Edwards: ")
	for _, book := range grouped["Alex Edwards"] {
		fmt.Printf("%q ", book.Title)
	}
	fmt.Println()

	// I3: nums has spare capacity, so append overwrites nums[2].
	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Printf("I3 nums after append: %v\n", nums)

	// I4: an alternate Finder can be passed to show without changing show.
	fmt.Print("I4 ")
	show(emptyFinder{}, 42)
}
