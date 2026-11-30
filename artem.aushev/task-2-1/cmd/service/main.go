package main

import (
	"errors"
	"fmt"
)

const (
	upperBound = 30
	lowerBound = 15
)

type ClimateBounds struct {
	high int
	low  int
}

var (
	errBadOperator = errors.New("wrong format of sign")
	errBadDegree   = errors.New("wrong format of temperature")
	errBadStaffCnt = errors.New("wrong number of employees")
)

func (cb *ClimateBounds) calculateRange(currLow, currHigh int) (int, int, error) {
	var (
		degreeVal int
		operator  string
	)

	if _, scanErr := fmt.Scan(&operator, &degreeVal); scanErr != nil {
		return 0, 0, errBadDegree
	}

	if degreeVal > upperBound || degreeVal < lowerBound {
		return 0, 0, errBadDegree
	}

	switch operator {
	case "<=":
		if currHigh > degreeVal {
			currHigh = degreeVal
		}
	case ">=":
		if currLow < degreeVal {
			currLow = degreeVal
		}
	default:
		return 0, 0, errBadOperator
	}

	return currLow, currHigh, nil
}

func (cb *ClimateBounds) processWorkers() error {
	var workerCount int

	_, readErr := fmt.Scan(&workerCount)
	if readErr != nil || workerCount > 1000 || workerCount < 1 {
		return errBadStaffCnt
	}

	for range workerCount {
		var calcErr error

		cb.low, cb.high, calcErr = cb.calculateRange(cb.low, cb.high)
		if calcErr != nil {
			return calcErr
		}

		if cb.high >= cb.low {
			fmt.Println(cb.low)
		} else {
			fmt.Println(-1)
		}
	}

	return nil
}

func main() {
	var officeCount int

	_, inputErr := fmt.Scan(&officeCount)
	if inputErr != nil || officeCount > 1000 || officeCount < 1 {
		fmt.Println("Error: wrong number of Departments")

		return
	}

	for range officeCount {
		bounds := ClimateBounds{
			high: upperBound,
			low:  lowerBound,
		}

		if procErr := bounds.processWorkers(); procErr != nil {
			fmt.Println(procErr)

			return
		}
	}
}
