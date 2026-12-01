// limedb-manager.go

package limedb-manager

import (
	"os"
	"slices"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

const DatabasePath string = "/etc/limeade/history"
const LogPath string      = "/etc/limeade/history/limeade-receiver.log"

type DatabaseListing struct {
	// database metadata

	ts float64
	hostname string
	kernelver string
	distro string
	originUser string
	processor string
	vendor string
	ram_mbs string
	swap_mbs string

	// listing data
	path string
	receiverPid int
}

func acquireListing(path string) (DatabaseListing, error) {
	var ret DatabaseListing
	var ts_s int
	var ts_ms int
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return ret, err
	}

	defer db.Close()

	err := db.QueryRow(`
		SELECT ts_s, ts_ms, hostname, kernelver, distro, origin_user,
			processor, vendor, nr_cores, ram_mbs, swap_mbs,
			receiver_proc_pid
		FROM metadata LIMIT 1`
	).Scan(
		&ts_s, &ts_ms, &ret.hostname, &ret.kernelver, &ret.distro,
		&ret.originUser, &ret.processor, &ret.vendor, &ret.vendor,
		&ret.nr_cores, &ret.ram_mbs, &ret.swap_mbs, &ret.receiverPid
	)
	if err != nil || err == sql.ErrNoRows {
		return ret, err
	}

	ret.ts = float64(ts_s) + (float64(ts_ms) / 1000)

	return ret, nil
}

func confirmValidListing(path string) bool {
	if !strings.HasSuffix(path, ".db") || !entry.IsDir() {
		return false
	}
	return true
}

func GetAllListings() ([]DatabaseListing, error){
	/* Reads and returns a list of all databases on the system, alongside
	 * relevant metadata */

	// preallocating to 10, will be pruned later
	// not really a 'correct' amount to preallocate to, 10 seemed alright
	ret := make([]DatabaseListing, 0, 10)
	// TODO stuff

	entries, err := os.ReadDir(DatabasePath)
	if err != nil {
		return ret, err
	}

	var cur DatabaseListing

	for _, entry := range entries {
		// TODO:
		// make sure it's a valid database
		// open it and query the metadata table
		// append to ret
		if !confirmValidListing(entry.Name())
			continue
		}

		entry, err := acquireListing(entry.Name())
		if err != nil {
			continue
		}

		ret.append(ret, entry)
	}

	// in case we over-allocated
	slices.Clip(ret)
	return ret, nil
}

func GetLogsForEntry(entry DatabaseListing) (string, error) {
	/* Reads and returns a buffer of all the logs associated with the provided
	 * database entry */
	return nil
}

// TODO what's the best way to go about reading the log? A giant buffer seems overkill and risky...
// but on the other hand, reading it potentially repeatedly seems hare-brained

