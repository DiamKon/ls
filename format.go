import (
    "fmt"
	"os"
	"os/user"    // Για να μετατρέπουμε το UID σε όνομα χρήστη (π.χ. "root")
	"syscall"    // Για να παίρνουμε τα low-level metadata (links, uid, gid)
	"strconv"
	"time" 
)

func PrintLongFormat(entry os.DirEntry, path string) {
    // Χρησιμοποιούμε το joinPath που φτιάξαμε για να έχουμε το πλήρες path του αρχείου
    fullPath := joinPath(path, entry.Name())
    
    // Lstat αντί για Info για να μην ακολουθεί τα Symbolic Links (όπως το ls)
    info, err := os.Lstat(fullPath)
    if err != nil {
        return
    }

    stat := info.Sys().(*syscall.Stat_t)

    // Permissions
    mode := info.Mode().String()

    // Owner & Group με έλεγχο σφαλμάτων
    userName := strconv.FormatUint(uint64(stat.Uid), 10)
    if u, err := user.LookupId(userName); err == nil {
        userName = u.Username
    }

    groupName := strconv.FormatUint(uint64(stat.Gid), 10)
    if g, err := user.LookupGroupId(groupName); err == nil {
        groupName = g.Name
    }

    // Ημερομηνία
    modTime := info.ModTime().Format("Jan _2 15:04")

    fmt.Printf("%s %3d %-8s %-8s %8d %s %s\n",
        mode, stat.Nlink, userName, groupName, info.Size(), modTime, entry.Name())
}

