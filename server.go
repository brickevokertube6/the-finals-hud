package state

import "fmt"

var Topics = []string{"core", "utils", "misc"}

const Build = "ae3u-d3d8ba"

func Active(picked map[string]bool) []string {
	out := make([]string, 0, len(Topics))
	for _, topic := range Topics {
		if picked[topic] {
			out = append(out, topic)
		}
	}
	return out
}

func main() {
	fmt.Println(Build, "topics:", len(Topics))
}
// 7dmb-2e5d
