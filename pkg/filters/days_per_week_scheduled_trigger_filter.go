package filters

import (
	"encoding/json"
	"time"
)

// DaysPerWeekScheduledTriggerFilter is a legacy schedule that runs on the
// selected days of the week. The server stores new ones as a current schedule
// type, but still returns this type for triggers saved with it.
type DaysPerWeekScheduledTriggerFilter struct {
	Monday    bool `json:"Monday"`
	Tuesday   bool `json:"Tuesday"`
	Wednesday bool `json:"Wednesday"`
	Thursday  bool `json:"Thursday"`
	Friday    bool `json:"Friday"`
	Saturday  bool `json:"Saturday"`
	Sunday    bool `json:"Sunday"`

	DailyScheduledTriggerFilter
}

func NewDaysPerWeekScheduledTriggerFilter(start time.Time) *DaysPerWeekScheduledTriggerFilter {
	filter := &DaysPerWeekScheduledTriggerFilter{
		DailyScheduledTriggerFilter: *NewDailyScheduledTriggerFilter(start),
	}
	filter.Type = DaysPerWeekSchedule
	return filter
}

// UnmarshalJSON sets this DaysPerWeekScheduledTriggerFilter struct to its representation in JSON.
func (a *DaysPerWeekScheduledTriggerFilter) UnmarshalJSON(b []byte) error {
	// the embedded DailyScheduledTriggerFilter has a custom UnmarshalJSON, so the days are read separately
	err := json.Unmarshal(b, &a.DailyScheduledTriggerFilter)
	if err != nil {
		return err
	}

	locals := struct {
		Monday    bool `json:"Monday"`
		Tuesday   bool `json:"Tuesday"`
		Wednesday bool `json:"Wednesday"`
		Thursday  bool `json:"Thursday"`
		Friday    bool `json:"Friday"`
		Saturday  bool `json:"Saturday"`
		Sunday    bool `json:"Sunday"`
	}{}
	err = json.Unmarshal(b, &locals)
	if err != nil {
		return err
	}
	a.Monday = locals.Monday
	a.Tuesday = locals.Tuesday
	a.Wednesday = locals.Wednesday
	a.Thursday = locals.Thursday
	a.Friday = locals.Friday
	a.Saturday = locals.Saturday
	a.Sunday = locals.Sunday
	return nil
}

func (t *DaysPerWeekScheduledTriggerFilter) GetFilterType() FilterType {
	return t.Type
}

func (t *DaysPerWeekScheduledTriggerFilter) SetFilterType(filterType FilterType) {
	t.Type = filterType
}

var _ ITriggerFilter = &DaysPerWeekScheduledTriggerFilter{}
