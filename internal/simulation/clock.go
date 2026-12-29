package simulation

import (
	"entropy/internal/config"
	"math"
	"time"
)

func Delay(d time.Duration, scale float64) time.Duration { return time.Duration(float64(d) / scale) }

func (u *User) awake(now time.Time) bool {
	return AwakeAt(now.Hour(), u.WakeHour, u.BedHour)
}

func AwakeAt(hour, wake, bed int) bool {
	if wake > bed {
		return hour >= wake || hour < bed
	}
	return hour >= wake && hour < bed
}

// Resume reports whether session cleanup changed the saved visitor.
func (u *User) Resume(c *config.Config, now time.Time) bool {
	active, token, cookies := u.Active, u.Token, len(u.Cookies)
	now = now.In(c.Zone)
	if u.Active && (!u.awake(now) || u.LastStep.Before(u.wakeStart(now))) {
		u.Leave()
	}
	u.expire(time.Now())
	return active != u.Active || token != u.Token || cookies != len(u.Cookies)
}

func (u *User) wakeStart(now time.Time) time.Time {
	day := now.Day()
	if now.Hour() < u.WakeHour {
		day--
	}
	return time.Date(now.Year(), now.Month(), day, u.WakeHour, 0, 0, 0, now.Location())
}

func sameDay(then, now time.Time) bool {
	then = then.In(now.Location())
	return then.Year() == now.Year() && then.YearDay() == now.YearDay()
}

func (u *User) Arrival(c *config.Config, now time.Time) time.Duration {
	now = now.In(c.Zone)
	start := now
	if !u.awake(now) {
		if now.Hour() >= u.WakeHour {
			start = start.AddDate(0, 0, 1)
		}
		start = time.Date(start.Year(), start.Month(), start.Day(), u.WakeHour, 0, 0, 0, c.Zone)
	}
	return start.Sub(now) + time.Duration(u.rng().Int63n(int64(10*time.Minute)))
}

func (u *User) FirstVisit(c *config.Config, now time.Time) time.Duration {
	return u.nextVisit(c, true, now)
}

func (u *User) nextVisit(c *config.Config, first bool, now time.Time) time.Duration {
	now = now.In(c.Zone)
	var p config.Persona
	for _, candidate := range c.Personas {
		if candidate.Name == u.Persona {
			p = candidate
			break
		}
	}
	var delay time.Duration
	if first {
		u.Reason = "First visit"
		spread := p.ArrivalSpread
		if spread == 0 && (len(p.Routine) > 0 || c.Size > 1) {
			spread = time.Hour
		}
		if spread == 0 {
			return u.Arrival(c, now)
		}
		delay = time.Duration(u.rng().Int63n(int64(spread)))
	} else {
		u.Goal = p.ReturnAction
		interval := p.ReturnInterval
		if v := c.RoutineAt(now, u.Persona, u.Seed).ReturnInterval; v > 0 {
			interval = v
		}
		r := u.rng()
		if u.Active {
			u.Leave()
			if p.Churn > 0 {
				oddsFactor := math.Exp(2*min(u.Frustration, 3) - float64(u.Satisfaction) - 2*float64(u.Habit))
				risk := p.Churn * oddsFactor
				if r.Float64() < risk/(1-p.Churn+risk) {
					u.Churned = true
					u.Reason = "Churned"
					return 0
				}
			}
			u.Habit += float32(c.Model().HabitRate) * (1 - u.Habit)
		}
		if interval == 0 {
			// Weibull shape 0.8, with a shorter scale for habitual visitors.
			scale := (5 - 4*u.trait("engagement")) / (1 + float64(u.Habit))
			awakeHours := float64((u.BedHour - u.WakeHour + 24) % 24)
			for {
				delay = max(time.Second, time.Duration(scale*math.Pow(r.ExpFloat64(), 1.25)*float64(time.Hour)))
				at := now.Add(delay)
				if !u.awake(at) {
					// Spread deferred arrivals over the first quarter of the waking day.
					delay += u.Arrival(c, at) + time.Duration(r.Float64()*awakeHours/4*float64(time.Hour))
					break
				}
				hours := float64((at.Hour()-u.WakeHour+24)%24) + float64(at.Minute())/60
				// A 50% floor keeps rejection sampling cheap even near bedtime.
				if r.Float64() < .75-.25*math.Cos(2*math.Pi*hours/awakeHours) {
					break
				}
			}
		} else {
			delay = time.Duration((.5 + r.Float64()) * float64(interval))
		}
	}
	target := now.Add(delay)
	if first && !u.awake(now) {
		target = target.Add(u.Arrival(c, now))
	}
	if !u.awake(target) {
		target = target.Add(u.Arrival(c, target))
	}
	if start := p.NextReturnWindow(now, target, u.Seed); start.Before(target) && u.awake(start) {
		target = start.Add(time.Duration(u.rng().Int63n(int64(min(10*time.Minute, target.Sub(start))))))
	}
	if !u.awake(target) {
		target = target.Add(u.Arrival(c, target))
	}
	return target.Sub(now)
}
