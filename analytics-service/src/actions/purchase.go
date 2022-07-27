package actions

import (
	"os"
	"strconv"
	"time"

	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/types"
)

// Hourly, Daily, and Weekly are iotas that represent the event
const (
	hour = 3600
	day  = 86400
	week = 604800

	Hourly = iota
	Daily
	Weekly
)

var (
	hourlyAveragesTable = os.Getenv("HOURLY_AVERAGES_TABLE")
	dailyAveragesTable  = os.Getenv("DAILY_AVERAGES_TABLE")
	weeklyAveragesTable = os.Getenv("WEEKLY_AVERAGES_TABLE")
)

// PurchaseStorer is an interface that a store must implement to work with Purchases.
type PurchaseStorer interface {
	QueryPurchases(uint64, uint64, uint64) ([]*types.Purchase, error)
	PutAverages(interface{}) error
	PutPurchase(*types.Purchase) error
	PutHourlyAverage(*types.HourlyAverage) error
	PutDailyAverage(*types.DailyAverage) error
	PutWeeklyAverage(*types.WeeklyAverage) error
	GetAllHourlyAverages() ([]types.HourlyAverage, error)
	GetAllDailyAverages() ([]types.DailyAverage, error)
	GetAllWeeklyAverages() ([]types.WeeklyAverage, error)
	GetHourlyAverages(uint64) ([]*types.HourlyAverage, error)
	GetDailyAverages(uint64, uint64) ([]*types.DailyAverage, error)
	GetWeeklyAverage(uint64, uint64) (*types.WeeklyAverage, error)
	GetWeeklyAverages(uint64, uint64) ([]*types.WeeklyAverage, error)
	DeleteHourlyAverage(uint64, uint64) error
	DeleteDailyAverage(uint64, uint64) error
	DeleteWeeklyAverage(uint64, uint64) error
}

// PurchaseService is a type shell for the modeler layer
type PurchaseService struct {
	store PurchaseStorer
}

// Create calls the Entity's datastore put function
func (psc *PurchaseService) Create(p *types.Purchase) error {
	var (
		err error

		day  = &types.DailyAverage{}
		week = &types.WeeklyAverage{}
		hour = &types.HourlyAverage{}
		pid  = p.ProductID
		now  = uint64(time.Now().Unix())
	)

	err = psc.store.PutPurchase(p)
	if err != nil {
		return err
	}

	// Update the HourlyAverage
	err = psc.buildAvgs(hour, now, pid)
	if err != nil {
		return err
	}

	// Update the DailyAverage
	err = psc.buildAvgs(day, now, pid)
	if err != nil {
		return err
	}

	// Update the WeeklyAverage
	return psc.buildAvgs(week, now, pid)
}

// GatherGraphData coallates the relevant price data for a given product
func (psc *PurchaseService) GatherGraphData(id string) (*types.Averages, error) {
	a := &types.Averages{}

	productID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return nil, err
	}

	d, err := psc.store.GetHourlyAverages(productID)
	if err != nil {
		return nil, err
	}

	for left, right := 0, len(d)-1; left < right; left, right = left+1, right-1 {
		d[left].Hour = 23 - d[left].Hour
		d[right].Hour = 23 - d[right].Hour
		d[left], d[right] = d[right], d[left]
	}

	w, err := psc.store.GetDailyAverages(productID, 6)
	if err != nil {
		return nil, err
	}

	for left, right := 0, len(w)-1; left < right; left, right = left+1, right-1 {
		w[left].Day = 6 - w[left].Day
		w[right].Day = 6 - w[right].Day
		w[left], w[right] = w[right], w[left]
	}

	m, err := psc.store.GetDailyAverages(productID, 29)
	if err != nil {
		return nil, err
	}

	for left, right := 0, len(m)-1; left < right; left, right = left+1, right-1 {
		m[left].Day = 29 - m[left].Day
		m[right].Day = 29 - m[right].Day
		m[left], m[right] = m[right], m[left]
	}

	y, err := psc.store.GetWeeklyAverages(productID, 51)
	if err != nil {
		return nil, err
	}

	for left, right := 0, len(y)-1; left < right; left, right = left+1, right-1 {
		y[left].Week = 51 - y[left].Week
		y[right].Week = 51 - y[right].Week
		y[left], y[right] = y[right], y[left]
	}

	a.Day = d
	a.Week = w
	a.Month = m
	a.Year = y

	return a, nil
}

// IncrementAverages will increment all entries of the respective table,
// in order to start the new hour, day, or week.
func (psc *PurchaseService) IncrementAverages(event int) (err error) {
	var (
		has []types.HourlyAverage
		das []types.DailyAverage
		was []types.WeeklyAverage
	)

	switch event {
	case Hourly:
		if has, err = psc.store.GetAllHourlyAverages(); err != nil {
			return err
		}

		for _, ha := range has {
			if err = psc.store.DeleteHourlyAverage(ha.ProductID, ha.Hour); err != nil {
				return err
			}
		}

		for _, ha := range has {
			if ha.Hour < 23 {
				ha.Hour++
				if err = psc.store.PutHourlyAverage(&ha); err != nil {
					return err
				}
			}
		}

	case Daily:
		if das, err = psc.store.GetAllDailyAverages(); err != nil {
			return err
		}

		for _, da := range das {
			if err = psc.store.DeleteDailyAverage(da.ProductID, da.Day); err != nil {
				return err
			}
		}

		for _, da := range das {
			if da.Day < 29 {
				da.Day++
				if err = psc.store.PutDailyAverage(&da); err != nil {
					return err
				}
			}
		}

	case Weekly:
		if was, err = psc.store.GetAllWeeklyAverages(); err != nil {
			return err
		}

		for _, wa := range was {
			if err = psc.store.DeleteWeeklyAverage(wa.ProductID, wa.Week); err != nil {
				return err
			}
		}

		for _, wa := range was {
			if wa.Week < 51 {
				wa.Week++
				if err = psc.store.PutWeeklyAverage(&wa); err != nil {
					return err
				}
			}
		}

	}

	return err
}

// NewPurchaseService instantiates a new Modeler for use in other methods
func NewPurchaseService(ps PurchaseStorer) *PurchaseService {
	return &PurchaseService{
		store: ps,
	}
}

func (psc *PurchaseService) buildAvgs(i interface{}, now uint64, pid uint64) error {
	var (
		hourlyTotal uint64
		dailyTotal  uint64
		weeklyTotal uint64
	)
	switch e := i.(type) {
	case *types.HourlyAverage:
		ps, err := psc.store.QueryPurchases(pid, now-hour, now)
		if err != nil {
			return err
		}

		for _, v := range ps {
			hourlyTotal += v.Price
		}

		e.Hour = 0
		e.Price = hourlyTotal / uint64(len(ps))
		e.ProductID = pid
		e.StartStamp = timePointer(time.Unix(int64(now-hour), 0))
		err = psc.store.PutHourlyAverage(e)
		if err != nil {
			return err
		}

	case *types.DailyAverage:
		ps, err := psc.store.QueryPurchases(pid, now-day, now)
		if err != nil {
			return err
		}

		for _, v := range ps {
			dailyTotal += v.Price
		}

		e.Day = 0
		e.Price = dailyTotal / uint64(len(ps))
		e.ProductID = pid
		e.StartStamp = timePointer(time.Unix(int64(now-day), 0))
		err = psc.store.PutDailyAverage(e)
		if err != nil {
			return err
		}

	case *types.WeeklyAverage:
		ps, err := psc.store.QueryPurchases(pid, now-week, now)
		if err != nil {
			return err
		}

		for _, v := range ps {
			weeklyTotal += v.Price
		}

		e.Week = 0
		e.Price = weeklyTotal / uint64(len(ps))
		e.ProductID = pid
		e.StartStamp = timePointer(time.Unix(int64(now-week), 0))
		err = psc.store.PutWeeklyAverage(e)
		if err != nil {
			return err
		}

	}

	return nil
}

func timePointer(t time.Time) *time.Time {
	return &t
}
