package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

type Room struct {
	name  string
	x, y  int
	links []string
}

type Farm struct {
	antsCount  int
	rooms      map[string]*Room
	links      [][2]string
	start, end string
}

type SimulationData struct {
	Rooms []struct {
		ID string `json:"id"`
		X  int    `json:"x"`
		Y  int    `json:"y"`
	} `json:"rooms"`
	Links [][2]string         `json:"links"`
	Start string              `json:"start"`
	End   string              `json:"end"`
	Ants  int                 `json:"ants"`
	Steps []map[string]string `json:"steps"`
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run main.go <name.txt>")
		os.Exit(1)
	}
	boba, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal("Ошибка чтения файла:", err)
	}
	fmt.Print(string(boba))

	farm, err := parseFile(boba)
	if err != nil {
		log.Fatal(err)
	}

	paths := findMultiplePaths(farm)
	if len(paths) == 0 {
		log.Fatal("No links!")
	}

	steps := simulate(farm, paths)
	data := prepareSimulationData(farm, steps)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "index.html") })
	http.HandleFunc("/data", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(data)
	})

	fmt.Println()
	fmt.Println()

	for _, step := range steps {
		var line []string
		for i := 1; i <= farm.antsCount; i++ {
			if r, ok := step[i]; ok {
				line = append(line, fmt.Sprintf("L%d-%s", i, r))
			}
		}
		fmt.Println(strings.Join(line, " "))
	}
	fmt.Println()
	fmt.Printf("http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func parseFile(b []byte) (*Farm, error) {
	f := &Farm{rooms: make(map[string]*Room)}
	mode := ""
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || (strings.HasPrefix(l, "#") && l != "##start" && l != "##end") {
			continue
		}
		if l == "##start" || l == "##end" {
			mode = l
			continue
		}
		if f.antsCount == 0 {
			fmt.Sscanf(l, "%d", &f.antsCount)
			continue
		}
		if strings.Contains(l, "-") {
			p := strings.Split(l, "-")
			f.links = append(f.links, [2]string{p[0], p[1]})
			f.rooms[p[0]].links = append(f.rooms[p[0]].links, p[1])
			f.rooms[p[1]].links = append(f.rooms[p[1]].links, p[0])
		} else {
			var name string
			var x, y int
			if _, err := fmt.Sscanf(l, "%s %d %d", &name, &x, &y); err == nil {
				f.rooms[name] = &Room{name, x, y, nil}
				if mode == "##start" {
					f.start = name
				} else if mode == "##end" {
					f.end = name
				}
				mode = ""
			}
		}
	}
	return f, nil
}

func findMultiplePaths(f *Farm) (all [][]string) {
	vis := make(map[string]bool)
	for {
		p := bfs(f, vis)
		if p == nil {
			break
		}
		all = append(all, p)
		for i := 1; i < len(p)-1; i++ {
			vis[p[i]] = true
		}
	}
	return
}

func bfs(f *Farm, glob map[string]bool) []string {
	q := [][]string{{f.start}}
	loc := map[string]bool{f.start: true}
	for len(q) > 0 {
		p := q[0]
		q = q[1:]
		curr := p[len(p)-1]
		if curr == f.end {
			return p
		}
		for _, n := range f.rooms[curr].links {
			if !loc[n] && !glob[n] {
				loc[n] = true
				q = append(q, append(append([]string{}, p...), n))
			}
		}
	}
	return nil
}

func simulate(f *Farm, paths [][]string) (steps []map[int]string) {
	type ant struct {
		pIdx, pos int
		fin       bool
	}
	ants := make([]ant, f.antsCount+1)
	for i := 1; i <= f.antsCount; i++ {
		ants[i] = ant{(i - 1) % len(paths), 0, false}
	}

	for fin := 0; fin < f.antsCount; {
		st, occ, moved := make(map[int]string), make(map[string]bool), false
		for i := 1; i <= f.antsCount; i++ {
			if ants[i].fin {
				continue
			}
			p := paths[ants[i].pIdx]
			tgt := p[ants[i].pos+1]
			if !occ[tgt] || tgt == f.end {
				ants[i].pos++
				st[i] = tgt
				moved = true
				if tgt == f.end {
					ants[i].fin = true
					fin++
				} else {
					occ[tgt] = true
				}
			} else {
				st[i] = p[ants[i].pos]
			}
		}
		if !moved {
			break
		}
		steps = append(steps, st)
	}
	return
}

func prepareSimulationData(f *Farm, st []map[int]string) (d SimulationData) {
	d = SimulationData{Ants: f.antsCount, Start: f.start, End: f.end}
	for _, r := range f.rooms {
		d.Rooms = append(d.Rooms, struct {
			ID string `json:"id"`
			X  int    `json:"x"`
			Y  int    `json:"y"`
		}{ID: r.name, X: r.x, Y: r.y})
	}
	d.Links = f.links
	for _, s := range st {
		js := make(map[string]string)
		for id, r := range s {
			js[fmt.Sprint(id)] = r
		}
		d.Steps = append(d.Steps, js)
	}
	return
}
