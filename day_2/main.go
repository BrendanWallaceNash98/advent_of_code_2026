package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type station struct {
	stop string
	next *station
}

func newStation(stop string) station {
	return station{stop: stop, next: nil}
}

type circularList struct {
	head *station
}

func (cl *circularList) addSation(st station) {
	if cl.head == nil {
		cl.head = &st
		cl.head.next = &st
	} else {
		last := cl.head
		cl.head = &st
		cl.head.next = last.next
		last.next = cl.head
	}
}

func (cl *circularList) nextStation() string {
	cl.head = cl.head.next
	return cl.head.stop
}

func (cl *circularList) startStation(stp string) {
	for cl.head.stop != stp {
		cl.nextStation()
	}
}

type route struct {
	path          string
	journeyLenght int
}

func newRoute() route {
	return route{
		path:          ``,
		journeyLenght: 0,
	}
}

func (rt *route) newJourney(nextStation string, trainTrack *circularList) {
	if trainTrack.head.stop == nextStation {
		rt.journeyLenght += 1
		trainTrack.nextStation()
	}
	for trainTrack.head.stop != nextStation {
		rt.journeyLenght += 1
		if trainTrack.head.next.stop == nextStation {
			rt.path = rt.path + nextStation
		}
		trainTrack.nextStation()
	}
}

func main() {
	var trainTrack circularList
	for _, val := range []string{`r`, `o`, `y`, `g`, `b`, `v`} {
		stn := newStation(val)
		trainTrack.addSation(stn)
	}

	trainTrack.startStation(`r`)

	roboRoute := newRoute()

	journeyFile, err := os.Open(`day_2_input.txt`)
	if err != nil {
		log.Println(err)
	}
	defer journeyFile.Close()

	scanner := bufio.NewScanner(journeyFile)
	scanner.Scan()
	journeyPlan := scanner.Text()
	fmt.Println(journeyPlan)
	fmt.Println(len(journeyPlan))
	for _, destination := range journeyPlan {
		destinationStr := string(destination)
		roboRoute.newJourney(destinationStr, &trainTrack)
	}
	fmt.Println(roboRoute.path)
	fmt.Println(roboRoute.journeyLenght)
}
