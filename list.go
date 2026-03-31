package main

import (
	"fmt"
	"os"
	"path/filepath" // Χρήσιμο για να ενώνουμε paths
	"sort"
)

func ListDirectory(path string, f Flags) {
	entries, err := os.ReadDir(path)
	if err != nil {
		fmt.Printf("my-ls: %s: No such file or directory\n", path)
		return
	}

	var filtered []os.DirEntry

	// 1. Φιλτράρισμα (ShowAll)
	for _, entry := range entries {
		if !f.ShowAll && entry.Name()[0] == '.' {
			continue
		}
		filtered = append(filtered, entry)
	}

	// 2. Ταξινόμηση κατά χρόνο (-t)
	if f.SortByTime {
		sort.Slice(filtered, func(i, j int) bool {
			infoI, _ := filtered[i].Info()
			infoJ, _ := filtered[j].Info()
			return infoI.ModTime().After(infoJ.ModTime())
		})
	}

	// 3. Αντιστροφή σειράς (-r)
	if f.Reverse {
		for i, j := 0, len(filtered)-1; i < j; i, j = i+1, j-1 {
			filtered[i], filtered[j] = filtered[j], filtered[i]
		}
	}

	// 4. Εκτύπωση (Εδώ θα μπει αργότερα το -l)
	if f.Recursive {
		fmt.Printf("%s:\n", path) // Το ls -R γράφει το όνομα του φακέλου πριν τα αρχεία
	}

	for _, entry := range filtered {
		fmt.Print(entry.Name(), "  ")
	}
	fmt.Println()

	// 5. Αναδρομή (-R)
	if f.Recursive {
		for _, entry := range filtered {
			if entry.IsDir() {
				// Φτιάχνουμε το νέο μονοπάτι, π.χ. "folder/subfolder"
				newPath := filepath.Join(path, entry.Name())
				fmt.Println() // Κενή γραμμή πριν τον επόμενο φάκελο
				ListDirectory(newPath, f)
			}
		}
	}
}
