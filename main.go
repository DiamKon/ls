package main

type Flags struct {
	LongFormat bool // -l
	Recursive  bool // -R
	ShowAll    bool // -a
	Reverse    bool // -r
	SortByTime bool // -t
}

func main() {
	// 1. Παίρνουμε τα flags και τα paths από την ParseFlags
	myFlags, myPaths := ParseFlags() // Καλούμε την ParseFlags από το πακέτο parse

	// 2. Για κάθε path που βρήκαμε (π.χ. αν ο χρήστης έγραψε: ./my-ls folder1 folder2)
	for _, path := range myPaths {
		ListDirectory(path, myFlags) // Καλούμε την ListDirectory από το πακέτο list
	}
}
