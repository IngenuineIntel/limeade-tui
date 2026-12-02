// limedb-manager.go

package limedb-manager

import (
	"bufio"
	"os"
	"slices"
	"strconv"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

const DatabasePath string = "/etc/limeade/history"
const LogPath string      = "/etc/limeade/history/limeade-receiver.log"

type DatabaseListing struct {
	// database metadata

	Ts float64
	Hostname string
	Kernelver string
	Distro string
	OriginUser string
	Processor string
	Vendor string
	RamMbs string
	SwapMbs string

	// listing data
	Path string
	ReceiverPid int
}

func acquireListing(path string) (DatabaseListing, error) {
	var ret DatabaseListing
	var s int
	var ms int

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
		&s, &ms, &ret.Hostname, &ret.Kernelver, &ret.Distro,
		&ret.OriginUser, &ret.Processor, &ret.Vendor, &ret.nr_cores,
		&ret.RamMbs, &ret.SwapMBs, &ret.ReceiverPid
	)
	if err != nil {
		return ret, err
	}

	ret.Ts = float64(s) + (float64(ms) / 1000)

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

	// preallocating to 20 for the sake of it
	ret := make([]DatabaseListing, 0, 20)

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

		ret = append(ret, entry)
	}

	// in case we over-allocated
	slices.Clip(ret)
	return ret, nil
}

func LineMatchesPid(line *string, pid int) bool {
	// logs are structured in the following way:
	// [100][2026-12-1 23:23:23][WARN]: Important data
	// TODO make sure this is performant, it geTs called a lot
	arr := []byte(line[1:])
	nr, _, found := bytes.Cut(data, []byte("]"))

	if !found || strconv.Atoi(nr) != pid {
		return false
	}
	return true
}

func GetAllLogsForEntry(entry DatabaseListing) ([]string, error) {
	/* Reads and returns a buffer of all the logs associated with the provided
	 * database entry */

	ret := make([]string, 0, 10)

	file, err := os.Open(LogPath)
	if err != nil {
		return ret, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if LineMatchesPid(&line, entry.receiverPid) {
			ret = append(ret, line)
		}
	}

	slices.Clip(ret)
	return ret, nil
}

func GetLogsForEntryByIndex(entry DatabaseListing, start int, end int) ([]string, error) {
	/* Reads and returns a buffer of all the logs associated with the provided
	 * database entry within certain indexes. This way, logs can be fetched in
	 * a 'page' like manner. */

	goal          := end - start
	countedBefore := 0
	counted       := 0
	ret           := make([]string, 0, goal)

	file, err := os.Open(LogPath)
	if err != nil {
		return ret, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if LineMatchesPid(&line, entry.receiverPid) {
			if countedBefore < start {
				countedBefore++
			} else if counted < goal {
				ret = append(ret, line)
				counted++
			} else {
				break
			}
		}
	}

	return ret, nil
}

type DatabaseCursor struct {
	conn *DB
	Meta Metadata
	receiverPid int
	pageSize int
	logPageSize int
}

type Metadata struct {
	Ts float64
	Hostname string
	Kernelver string
	Distro string
	OriginUser string
	Processor string
	Vendor string
	RamMbs string
	SwapMbs string
}

type Event struct {
	Ts float64
	Pid int
	Syscall string
	Arg1 string
	Arg2 string
	Ret int
}

type Proc struct {
	Pid int
	Ppid int
	Ruid int
	Euid int
	Suid int
	Fsuid int
	Rgid int
	Egid int
	Sgid int
	Fsgid int
	Threads int
	RamKb int
	SwapKb int
	State rune
	CpuUser int
	CpuSys int
}

type Procs struct {
	Ts float64
	Procs *[]Proc
}

type Perf struct {
	Ts float64
	CpuUser float32
	CpuSys float32
	MemFreeKb int
	MemAvailableKb int
	MemCachedKb int
}

func NewDatabaseCursor(path int, pageSize int, logPageSize int) (*DatabaseCursor, error) {
	/* Initializes and returns a database cursor object
	 *
	 * pageSize: size of pages when loading data
	 * logPageSize: sizeof pages when loading log data specifically
	 */

	ret := new(DatabaseCursor)
	var s int
	var ms int


	/*

	try:
		con = sqlite3.connect(path)
	execpt sqlite3.ConnectionError:
		something


	*/

	conn, err := SQL.Open("sqlite3", path)
	if err != nil {
		return ret, err
	}

	ret.conn        = conn
	ret.pageSize    = pageSize
	ret.logPageSize = logPageSize

	err := ret.conn.QueryRow(`
		SELECT ts_s, ts_ms, hostname, kernelver, distro, origin_user,
			processor, vendor, nr_cores, ram_mbs, swap_mbs,
			receiver_proc_pid
		FROM metadata LIMIT 1`
	).Scan(
		&s, &ms, &ret.Meta.Hostname, &ret.Meta.Kernelver,
		&ret.Meta.OriginUser, &ret.Meta.Processor, &ret.Meta.Vendor,
		&ret.Meta.NrCores, &ret.Meta.RamMbs, &ret.Meta.SwapMbs,
		&ret.receiverPid
	)
	if err != nil {
		return ret, err
	}
		
	ret.Meta.Ts = float64(s) + (float64(ms) / 1000)

	return ret, nil
}

func (c *DatabaseCursor) GetMinMaxTs() (int, int, error) {
	/* Retreives the earliest and latest possible times for the data within the
	 * database (in that order) */

	// note: because the events can start a long time before the actual Limeade
	// connection (via sitting in the LCE's KFIFO), the "minTs" must be acquired
	// from metadata.ts_s

	minTs := c.Meta.Ts
	var maxTs int
	
	// alternatively:
	err := c.conn.QueryRow(`SELECT MAX(ts_s) FROM events`).Scan(&maxTs)

	return minTs, maxTs, err
}

func (c *DatabaseCursor) getEvents(query string, preallocation_size int) ([]Event, error) {
	ret := make([]Event, 0 preallocation_size)
	var cur Event
	var s int
	var ms int

	rows, err := c.conn.Query(query)
	if err != nil {
		return ret, err
	}
	defer rows.Close()

	for rows.Next() {
		err := rows.Scan(&s, &ms, &cur.Pid, &cur.Syscall, &cur.Arg1, &cur.Arg2, &cur.Ret)
		if err != nil {
			return ret, err
		}
		cur.Ts = float64(s) + (float64(ms) / 1000)

		ret = append(ret, cur)
	}

	slices.Clip(ret)
	return ret, nil
}

func (c *DatabaseCursor) GetAllEvents() ([]Event, error) {
	/* TODO a totally badass docstring */
	return c.getEvents("SELECT * FROM events", 8192)
}

func (c *DatabaseCursor) GetEventsWithinTs(start int, end int) ([]Event, error) {
	/* TODO a totally badass docstring */
	return c.getEvents(
		fmt.Sprintf("SELECT * FROM events WHERE ts_s > %s AND ts_s < %s", start, end),
		8192
	)
}

func (c *DatabaseCursor) GetAllProcs() ([]Procs, error) {
	// TODO
}

func (c *DatabaseCursor) GetProcsWithinTs(start int, end int) ([]Procs, error) {
	// TODO
}

func (c *DatabaseCursor) GetProcBeforeTs(ts int) (Procs, error) {
	// TODO
}

func (c *DatabaseCursor) GetAllPerfs() ([]Perf, error) {
	// TODO
}

func (c *DatabaseCursor) GetPerfsWithinTs(start int, end int) ([]Perf, error) {
	// TODO
}

func (c *DatabaseCursor) GetPerfBeforeTs(ts int) (Perf, error) {
	// TODO
}

