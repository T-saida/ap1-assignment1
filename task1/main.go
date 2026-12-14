package main

import (
	"errors"
	"fmt"
	"math"
)

const (
	KB int64 = 1 << (10 * (1 + iota))
	MB
	GB
	TB
)

const (
	SecondsPerMinute = 60
	SecondsPerHour   = 60 * SecondsPerMinute
)

func HumanSize(bytes int64) string {
	if bytes < 0 {
		return "invalid"
	}
	if bytes < KB {
		return fmt.Sprintf("%d B", bytes)
	}

	units := []struct {
		name string
		size int64
	}{
		{name: "TB", size: TB},
		{name: "GB", size: GB},
		{name: "MB", size: MB},
		{name: "KB", size: KB},
	}

	for _, u := range units {
		if bytes >= u.size {
			val := float64(bytes) / float64(u.size)
			return fmt.Sprintf("%.2f %s", val, u.name)
		}
	}

	return fmt.Sprintf("%d B", bytes)
}

func FormatDuration(seconds int) string {
	if seconds < 0 {
		return "invalid"
	}

	h := seconds / SecondsPerHour
	rem := seconds % SecondsPerHour
	m := rem / SecondsPerMinute
	s := rem % SecondsPerMinute

	if h > 0 {
		return fmt.Sprintf("%dh %02dm %02ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %02ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

func ReadingTime(pages int, pagesPerHour float64) (string, error) {
	if pages < 0 {
		return "", errors.New("pages must not be negative")
	}
	if pagesPerHour <= 0 {
		return "", errors.New("pages per hour must be positive")
	}

	hours := float64(pages) / pagesPerHour
	totalSeconds := int(math.Round(hours * float64(SecondsPerHour)))
	return FormatDuration(totalSeconds), nil
}

func main() {
	fmt.Printf("%s | %s | %s | %s\n",
		HumanSize(0),
		HumanSize(512),
		HumanSize(1536),
		HumanSize(5*MB),
	)
	fmt.Printf("%s | %s | %s | %s\n",
		HumanSize(3*GB),
		HumanSize(1*TB),
		HumanSize(0),
		HumanSize(-1),
	)

	fmt.Printf("%s | %s | %s | %s\n",
		FormatDuration(2*SecondsPerHour+5*SecondsPerMinute),
		FormatDuration(5*SecondsPerMinute+9),
		FormatDuration(9),
		FormatDuration(-5),
	)

	cases := []struct {
		pages int
		speed float64
	}{
		{pages: 352, speed: 40},
		{pages: 120, speed: 45},
		{pages: 100, speed: 0},
	}

	for _, c := range cases {
		res, err := ReadingTime(c.pages, c.speed)
		if err != nil {
			fmt.Printf("error: %v\n", err)
			continue
		}
		fmt.Printf("%d pages at %.0f pages/hour: %s\n", c.pages, c.speed, res)
	}
}
