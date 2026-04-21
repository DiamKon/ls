package main

import (
	"fmt"
	"os"
)

// Αντικαθιστά το filepath.Join
func joinPath(dir, file string) string {
	if len(dir) == 0 {
		return file
	}
	// Αν ο φάκελος δεν τελειώνει ήδη σε /, το προσθέτουμε
	if dir[len(dir)-1] == '/' {
		return dir + file
	}
	return dir + "/" + file
}

// Δικός μας Bubble Sort για να αντικαταστήσει το package sort
func sortEntries(entries []os.DirEntry, sortByTime bool) {
	n := len(entries)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			shouldSwap := false

			if sortByTime {
				infoI, _ := entries[j].Info()
				infoJ, _ := entries[j+1].Info()
				// Αν ο χρόνος του J είναι μεταγενέστερος του I, αλλάζουμε (νεότερα πρώτα)
				if infoI.ModTime().Before(infoJ.ModTime()) {
					shouldSwap = true
				}
			} else {
				// Αλφαβητική ταξινόμηση (A-Z)
				if entries[j].Name() > entries[j+1].Name() {
					shouldSwap = true
				}
			}

			if shouldSwap {
				entries[j], entries[j+1] = entries[j+1], entries[j]
			}
		}
	}
}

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

	// 2. Ταξινόμηση (Πάντα αλφαβητικά, ή κατά χρόνο αν υπάρχει το -t)
	sortEntries(filtered, f.SortByTime)

	// 3. Αντιστροφή σειράς (-r)
	if f.Reverse {
		for i, j := 0, len(filtered)-1; i < j; i, j = i+1, j-1 {
			filtered[i], filtered[j] = filtered[j], filtered[i]
		}
	}

	// 4. Εκτύπωση
	if f.Recursive {
		fmt.Printf("%s:\n", path)
	}

	for _, entry := range filtered {
		// Εδώ θα μπει η λογική για το -l αργότερα
		fmt.Print(entry.Name(), "  ")
	}
	fmt.Println()

	// 5. Αναδρομή (-R)
	if f.Recursive {
		for _, entry := range filtered {
			if entry.IsDir() {
				newPath := joinPath(path, entry.Name())
				fmt.Println() 
				ListDirectory(newPath, f)
			}
		}
	}
}

