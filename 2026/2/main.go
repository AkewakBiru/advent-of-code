package main

import (
	"fmt"
	"strings"
)

const anchor = "roygbv"

func rearrange(input []byte) string {
	var output []byte = []byte{}
	max := 6
	curPos := 0
	for len(input) > 0 {
		for i := 0; i < len(input); i++ {
			idx := strings.IndexRune(anchor, rune(input[i]))
			dist := idx - curPos
			if idx <= curPos {
				dist = len(anchor) - (curPos - idx)
			}
			if dist >= max {
				max = dist
				output = append(output, input[i])
				input = append(input[:i], input[i+1:]...)
				i -= 1
			} else if dist < max && i == len(input)-1 {
				max--
				break
			}
		}
	}
	return string(output)
}

func calcDist(input string) int {
	curPos := 0
	dist := 0
	for _, v := range input {
		idx := strings.IndexRune(anchor, v)
		if idx <= curPos {
			dist += len(anchor) - (curPos - idx)
		} else {
			dist += idx - curPos
		}
		curPos = idx
	}
	return dist
}

// start is always r
func main() {
	input := "gogvbvbrgbbrrovogvgovgoboobbooogrvogoovbgvvrbbgbgoovrbbvgobgrgbgrvorbovvbbbbbvobgrovoggbvogbgvggggorovbggbogovrrrogvbroovgvoobbgbgoobbggvbgoooggooboobgoorrrovobgbrvogvoggrbogrbovboooborvggvovrbobvooobvbgorobrbgvgobbogbbvvbooobooggobggobovoogvogobobbggbbbbobbbvboovrobrrvgovgrggobvvobrbvvvorbobvoboovrgrobvvoobvbrrbobvooobobovobrovobvvrbbbgvbbrvrovbobgrgvovoobrovrboogggvbboobbvgbbobrvvvorgooogbbggbbrggovgbrrvvrboggbbrbrrvovrbggogvvvvooogobovvggvrboggrgbrbogrvggbbbbbrroogobbgbovrbovovbboggboborbvrvrbgoobbbbobrbvvvgvrbvrvrgbvoobvvvvvbgvbbvbobvgbgvoroborrborrbrbgvobgobrborogbovrorgvgobogvrbvgvbbvgbvorogvobbggbrogooboobrgrbovvbbovgbbrrbgogoorrgbvovvogovogvbggggbbbvogobbgoorbvgvbvrvbbrgggbbrgvoovvgobbbvbogbvbovrgooboogvvbrbovoggrbooogrorgogbrgorrrorvovoovovoogrbgbgvbbbvrvgvobbbvrbgobboovrgvbooooovgboorogbbbbrrvgvgovbogroggbooorvvooovbboobrbbvoobrgbobovvvobooboogbrvvbbbrogrbobrggvborbbogboovoovbovrrobgovgbbbbrbvgrroobovbbrrboorvogobvoovrbbobbgbovbogbgovbrobrgooogrgrbrvvvgobbggorggvrobvgbbvvooogoovrbbvoogvooorv"
	lst := rearrange([]byte(input))
	fmt.Printf("rearranged: %s, distance: %d\n", lst, calcDist(string(lst)))
}
