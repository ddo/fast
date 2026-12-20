package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/ddo/go-fast"
	"github.com/ddo/go-spin"
)

type statusState struct {
	mu   sync.Mutex
	text string
}

func (s *statusState) Set(text string) {
	s.mu.Lock()
	s.text = text
	s.mu.Unlock()
}

func (s *statusState) Get() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.text
}

func main() {
	var kb, mb, gb, silent bool
	flag.BoolVar(&kb, "k", false, "Format output in Kbps")
	flag.BoolVar(&mb, "m", false, "Format output in Mbps")
	flag.BoolVar(&gb, "g", false, "Format output in Gbps")
	flag.BoolVar(&silent, "silent", false, "Surpress all output except for the final result")

	flag.Parse()

	if err := validateFormatFlags(kb, mb, gb); err != nil {
		fmt.Println(err)
		os.Exit(2)
	}

	status := &statusState{}
	spinner := spin.New("")

	// output
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	done := make(chan struct{})
	var spinnerWG sync.WaitGroup
	if !silent {
		spinnerWG.Add(1)
		go func() {
			defer spinnerWG.Done()
			for {
				select {
				case <-ticker.C:
					fmt.Printf("%c[2K %s  %s\r", 27, spinner.Spin(), status.Get())
				case <-done:
					return
				}
			}
		}()
	}
	// output

	fastCom := fast.New()

	// init
	err := fastCom.Init()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	status.Set("connecting")

	// get urls
	urls, err := fastCom.GetUrls()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	status.Set("loading")

	// measure
	KbpsChan := make(chan float64)
	outputDone := make(chan struct{})

	go func() {
		defer close(outputDone)
		var value, units string
		for Kbps := range KbpsChan {
			value, units = format(Kbps, kb, mb, gb)
			// don't print the units of measurement if explicitly asked for
			if kb || mb || gb {
				status.Set(fmt.Sprintf("%s", value))
			} else {
				status.Set(fmt.Sprintf("%s %s", value, units))
			}
		}
	}()

	err = fastCom.Measure(urls, KbpsChan)
	ticker.Stop()
	close(done)
	spinnerWG.Wait()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	<-outputDone

	if silent {
		fmt.Printf("%s\n", status.Get())
	} else {
		fmt.Printf("\r%c[2K -> %s\n", 27, status.Get())
	}

	return
}

func validateFormatFlags(kb, mb, gb bool) error {
	count := 0
	if kb {
		count++
	}
	if mb {
		count++
	}
	if gb {
		count++
	}
	if count > 1 {
		return errors.New("You may have at most one formatting switch. Choose either -k, -m, or -g")
	}
	return nil
}

func formatGbps(Kbps float64) (string, string, float64) {
	f := "%.2f"
	unit := "Gbps"
	value := Kbps / 1000000
	return f, unit, value
}
func formatMbps(Kbps float64) (string, string, float64) {
	f := "%.2f"
	unit := "Mbps"
	value := Kbps / 1000
	return f, unit, value
}
func formatKbps(Kbps float64) (string, string, float64) {
	f := "%.f"
	unit := "Kbps"
	value := Kbps
	return f, unit, value
}

func format(Kbps float64, kb bool, mb bool, gb bool) (string, string) {
	var value float64
	var unit string
	var f string

	if kb {
		f, unit, value = formatKbps(Kbps)
	} else if mb {
		f, unit, value = formatMbps(Kbps)
	} else if gb {
		f, unit, value = formatGbps(Kbps)
	} else if Kbps >= 1000000 { // Gbps
		f, unit, value = formatGbps(Kbps)
	} else if Kbps >= 1000 { // Mbps
		f, unit, value = formatMbps(Kbps)
	} else {
		f, unit, value = formatKbps(Kbps)
	}

	strValue := fmt.Sprintf(f, value)
	return strValue, unit
}
