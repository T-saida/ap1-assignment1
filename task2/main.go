package main

import (
	"errors"
	"fmt"
	"sort"

	"github.com/T-saida/ap1-assignment1/task2/catalog"
)

func printList(books []catalog.Book) {
	fmt.Println("list:")
	for _, b := range books {
		status := "available"
		if !b.Available {
			status = "borrowed"
		}
		fmt.Printf("#%d %-24s %-10s %d %s %v\n", b.ID, b.Title, b.Author, b.Year, status, b.Tags)
	}
}

func add(store catalog.Store, b catalog.Book) {
	id, err := store.Add(b)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("added", id, b.Title)
}

func main() {
	var store catalog.Store = catalog.NewMemoryStore()

	tags := []string{"go", "beginner"}
	add(store, catalog.Book{Title: "The Gopher's Handbook", Author: "A. Gopher", Year: 2026, Tags: tags})
	add(store, catalog.Book{Title: "Web Apps with Gin", Author: "D. Coder", Year: 2024, Tags: []string{"go", "web"}})
	add(store, catalog.Book{Title: "", Author: "Nobody", Year: 2020})
	add(store, catalog.Book{Title: "Concurrency in Practice", Author: "A. Gopher", Year: 2019, Tags: []string{"go", "concurrency"}})
	add(store, catalog.Book{Title: "SQL for Everyone", Author: "B. Data", Year: 2021, Tags: []string{"databases"}})

	tags[0] = "CHANGED"

	printList(store.List())

	fmt.Println(`search "gopher":`)
	for _, b := range catalog.Search(store, "gopher") {
		fmt.Printf("#%d %-24s %-10s %d %v\n", b.ID, b.Title, b.Author, b.Year, b.Tags)
	}

	index := catalog.TagIndex(store)
	keys := make([]string, 0, len(index))
	for k := range index {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("tag %-12s %v\n", k, index[k])
	}

	fmt.Println("borrow 2:", catalog.Borrow(store, 2))
	fmt.Println("borrow 2:", catalog.Borrow(store, 2))
	fmt.Println("return 2:", catalog.Return(store, 2))
	fmt.Println("delete 4:", store.Delete(4))

	_, err := store.Get(4)
	fmt.Printf("get 4: %v | in ErrNotFound: %v\n", err, errors.Is(err, catalog.ErrNotFound))
	fmt.Println("borrow 9:", catalog.Borrow(store, 9))

	printList(store.List())
}
