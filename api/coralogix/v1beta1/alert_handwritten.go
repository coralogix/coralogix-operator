// Copyright 2026 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package v1beta1

import (
	"strconv"
	"strings"

	alerts "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"
)

// AlertAccessPolicy is the access policy of the alert as a raw JSON string.
type AlertAccessPolicy string

// +kubebuilder:validation:Pattern=`^UTC[+-]\d{2}$`
// +kubebuilder:default=UTC+00
// A time zone expressed in UTC offsets.
type TimeZone string

// The schedule for when the alert is active.
type AlertSchedule struct {
	//+kubebuilder:default=UTC+00
	// Time zone, as a UTC offset. It is ignored when activeOn.timeZone is set.
	TimeZone TimeZone `json:"timeZone"`

	// Schedule to have the alert active.
	// +optional
	ActiveOn *ActiveOn `json:"activeOn,omitempty"`
}

// ActiveOn is the days and times that the alert is active.
type ActiveOn struct {
	DayOfWeek []DayOfWeek `json:"dayOfWeek"`
	// +kubebuilder:default="00:00"
	StartTime *TimeOfDay `json:"startTime,omitempty"`
	// +kubebuilder:default="23:59"
	EndTime *TimeOfDay `json:"endTime,omitempty"`
	// Time zone of the schedule, as an IANA Time Zone Database name such as `Europe/Berlin`. The days of the week, start time and end time are wall-clock time in this zone, and daylight saving time is applied automatically. The name must be spelled as in the IANA database; fixed UTC offsets such as `+02:00` or `UTC+2` are rejected. When it is set, schedule.timeZone is ignored.
	// +optional
	TimeZone *IANATimeZone `json:"timeZone,omitempty"`
}

// +kubebuilder:validation:Pattern=`^[A-Za-z][A-Za-z0-9_+\-]*(/[A-Za-z0-9_+\-]+)*$`
// An IANA Time Zone Database name, such as Europe/Berlin.
type IANATimeZone string

// +kubebuilder:validation:Pattern=`^(0\d|1\d|2[0-3]):[0-5]\d$`
// Time of day.
type TimeOfDay string

// +kubebuilder:validation:Enum=sunday;monday;tuesday;wednesday;thursday;friday;saturday
// Day of the week.
type DayOfWeek string

// Day of the week values.
const (
	DayOfWeekSunday    DayOfWeek = "sunday"
	DayOfWeekMonday    DayOfWeek = "monday"
	DayOfWeekTuesday   DayOfWeek = "tuesday"
	DayOfWeekWednesday DayOfWeek = "wednesday"
	DayOfWeekThursday  DayOfWeek = "thursday"
	DayOfWeekFriday    DayOfWeek = "friday"
	DayOfWeekSaturday  DayOfWeek = "saturday"
)

var (
	DaysOfWeekToOpenAPIDayOfWeek = map[DayOfWeek]alerts.DayOfWeek{
		DayOfWeekSunday:    alerts.DAYOFWEEK_DAY_OF_WEEK_SUNDAY,
		DayOfWeekMonday:    alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED,
		DayOfWeekTuesday:   alerts.DAYOFWEEK_DAY_OF_WEEK_TUESDAY,
		DayOfWeekWednesday: alerts.DAYOFWEEK_DAY_OF_WEEK_WEDNESDAY,
		DayOfWeekThursday:  alerts.DAYOFWEEK_DAY_OF_WEEK_THURSDAY,
		DayOfWeekFriday:    alerts.DAYOFWEEK_DAY_OF_WEEK_FRIDAY,
		DayOfWeekSaturday:  alerts.DAYOFWEEK_DAY_OF_WEEK_SATURDAY,
	}
)

func expandAlertSchedule(alertSchedule *AlertSchedule) *alerts.ActivitySchedule {
	// A schedule without activeOn names no window, so the alert is always active, as without a
	// schedule. The time zone alone has nothing to apply to.
	if alertSchedule == nil || alertSchedule.ActiveOn == nil {
		return nil
	}

	daysOfWeek := expandDaysOfWeek(alertSchedule.ActiveOn.DayOfWeek)
	start := expandTime(alertSchedule.ActiveOn.StartTime)
	end := expandTime(alertSchedule.ActiveOn.EndTime)

	// With an IANA time zone, the API applies the zone, so the window is sent as it is.
	if zone := alertSchedule.ActiveOn.TimeZone; zone != nil {
		return &alerts.ActivitySchedule{
			DayOfWeek: daysOfWeek,
			StartTime: start,
			EndTime:   end,
			TimeZone:  alerts.PtrString(string(*zone)),
		}
	}

	utc := extractUTC(alertSchedule.TimeZone)
	start, end, daysOfWeek = convertTimeFramesToGMT(start, end, daysOfWeek, utc)

	return &alerts.ActivitySchedule{
		DayOfWeek: daysOfWeek,
		StartTime: start,
		EndTime:   end,
	}
}

func extractUTC(timeZone TimeZone) int32 {
	parts := strings.Split(string(timeZone), "UTC")
	if len(parts) < 2 {
		return 0
	}
	utcStr := parts[1]
	utc, err := strconv.ParseInt(utcStr, 10, 32)
	if err != nil {
		return 0
	}
	return int32(utc)
}

func expandTime(time *TimeOfDay) *alerts.TimeOfDay {
	if time == nil {
		return nil
	}

	timeArr := strings.Split(string(*time), ":")
	hours, _ := strconv.ParseInt(timeArr[0], 10, 32)
	minutes, _ := strconv.ParseInt(timeArr[1], 10, 32)

	return &alerts.TimeOfDay{
		Hours:   alerts.PtrInt32(int32(hours)),
		Minutes: alerts.PtrInt32(int32(minutes)),
	}
}

func convertTimeFramesToGMT(start, end *alerts.TimeOfDay, daysOfWeek []alerts.DayOfWeek, utc int32) (*alerts.TimeOfDay, *alerts.TimeOfDay, []alerts.DayOfWeek) {
	var dayToIndex = map[alerts.DayOfWeek]int{
		alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED: 0,
		alerts.DAYOFWEEK_DAY_OF_WEEK_TUESDAY:               1,
		alerts.DAYOFWEEK_DAY_OF_WEEK_WEDNESDAY:             2,
		alerts.DAYOFWEEK_DAY_OF_WEEK_THURSDAY:              3,
		alerts.DAYOFWEEK_DAY_OF_WEEK_FRIDAY:                4,
		alerts.DAYOFWEEK_DAY_OF_WEEK_SATURDAY:              5,
		alerts.DAYOFWEEK_DAY_OF_WEEK_SUNDAY:                6,
	}

	var indexToDay = []alerts.DayOfWeek{
		alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED,
		alerts.DAYOFWEEK_DAY_OF_WEEK_TUESDAY,
		alerts.DAYOFWEEK_DAY_OF_WEEK_WEDNESDAY,
		alerts.DAYOFWEEK_DAY_OF_WEEK_THURSDAY,
		alerts.DAYOFWEEK_DAY_OF_WEEK_FRIDAY,
		alerts.DAYOFWEEK_DAY_OF_WEEK_SATURDAY,
		alerts.DAYOFWEEK_DAY_OF_WEEK_SUNDAY,
	}
	daysOfWeekOffset := daysOfWeekOffsetToGMT(start, utc)
	start.Hours = alerts.PtrInt32(convertUtcToGmt(start.GetHours(), utc))
	end.Hours = alerts.PtrInt32(convertUtcToGmt(end.GetHours(), utc))
	if daysOfWeekOffset != 0 {
		for i, d := range daysOfWeek {
			idx := (dayToIndex[d] + int(daysOfWeekOffset) + 7) % 7
			daysOfWeek[i] = indexToDay[idx]
		}
	}

	return start, end, daysOfWeek
}

// daysOfWeekOffsetToGMT returns the number of days that the start time moves when it goes from the UTC
// offset to UTC: -1 when it falls on the previous day, 1 on the next day. The division rounds down, because
// Go integer division rounds toward zero and would give 0 for a start time that moves back past midnight.
func daysOfWeekOffsetToGMT(start *alerts.TimeOfDay, utc int32) int32 {
	hours := start.GetHours() - utc
	days := hours / 24
	if hours%24 != 0 && hours < 0 {
		days--
	}
	return days
}

func convertUtcToGmt(hours, utc int32) int32 {
	hours -= utc
	if hours < 0 {
		hours += 24
	} else if hours >= 24 {
		hours -= 24
	}

	return hours
}

func expandDaysOfWeek(week []DayOfWeek) []alerts.DayOfWeek {
	result := make([]alerts.DayOfWeek, len(week))
	for i, d := range week {
		result[i] = DaysOfWeekToOpenAPIDayOfWeek[d]
	}

	return result
}

// ExpandAlertSchedule returns the activity schedule of the API for the schedule of the CR: the
// times and days in UTC. It returns nil for a nil schedule, and for a schedule without activeOn.
func ExpandAlertSchedule(schedule *AlertSchedule) *alerts.ActivitySchedule {
	return expandAlertSchedule(schedule)
}
