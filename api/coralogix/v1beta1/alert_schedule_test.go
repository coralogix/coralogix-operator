// Copyright 2026 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package v1beta1

import (
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	alerts "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"
)

func TestExpandAlertScheduleTimeZone(t *testing.T) {
	schedule := func(zone *IANATimeZone) *AlertSchedule {
		return &AlertSchedule{
			TimeZone: "UTC+02",
			ActiveOn: &ActiveOn{
				DayOfWeek: []DayOfWeek{DayOfWeekMonday},
				StartTime: ptr.To(TimeOfDay("08:30")),
				EndTime:   ptr.To(TimeOfDay("20:30")),
				TimeZone:  zone,
			},
		}
	}

	t.Run("an IANA time zone sends the window as it is and ignores the UTC offset", func(t *testing.T) {
		got := expandAlertSchedule(schedule(ptr.To(IANATimeZone("Europe/Berlin"))))
		require.Equal(t, "Europe/Berlin", got.GetTimeZone())
		require.Equal(t, []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED}, got.DayOfWeek)
		require.Equal(t, int32(8), got.StartTime.GetHours())
		require.Equal(t, int32(30), got.StartTime.GetMinutes())
		require.Equal(t, int32(20), got.EndTime.GetHours())
	})

	t.Run("without an IANA time zone the window moves from the UTC offset to UTC", func(t *testing.T) {
		got := expandAlertSchedule(schedule(nil))
		require.Nil(t, got.TimeZone)
		require.Equal(t, []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED}, got.DayOfWeek)
		require.Equal(t, int32(6), got.StartTime.GetHours())
		require.Equal(t, int32(18), got.EndTime.GetHours())
	})
}

// A schedule with only a time zone names no window: the request has no schedule, as without one.
func TestExpandAlertScheduleWithoutActiveOn(t *testing.T) {
	require.Nil(t, expandAlertSchedule(&AlertSchedule{TimeZone: "UTC+02"}))
	require.Nil(t, ExpandAlertSchedule(nil))
}

// The days of the week move with the day that the start time falls on in UTC.
func TestExpandAlertScheduleDayShift(t *testing.T) {
	tests := []struct {
		name      string
		offset    TimeZone
		days      []DayOfWeek
		start     TimeOfDay
		wantDays  []alerts.DayOfWeek
		wantStart int32
	}{
		{name: "same day", offset: "UTC+02", days: []DayOfWeek{DayOfWeekMonday}, start: "08:30",
			wantDays: []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED}, wantStart: 6},
		{name: "previous day", offset: "UTC+02", days: []DayOfWeek{DayOfWeekMonday, DayOfWeekFriday}, start: "01:30",
			wantDays: []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_SUNDAY, alerts.DAYOFWEEK_DAY_OF_WEEK_THURSDAY}, wantStart: 23},
		{name: "previous day at midnight", offset: "UTC+02", days: []DayOfWeek{DayOfWeekMonday}, start: "00:00",
			wantDays: []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_SUNDAY}, wantStart: 22},
		{name: "next day", offset: "UTC-05", days: []DayOfWeek{DayOfWeekSunday, DayOfWeekFriday}, start: "22:00",
			wantDays: []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED, alerts.DAYOFWEEK_DAY_OF_WEEK_SATURDAY}, wantStart: 3},
		{name: "UTC midnight stays on the day", offset: "UTC+02", days: []DayOfWeek{DayOfWeekMonday}, start: "02:00",
			wantDays: []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED}, wantStart: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := expandAlertSchedule(&AlertSchedule{
				TimeZone: tt.offset,
				ActiveOn: &ActiveOn{DayOfWeek: tt.days, StartTime: ptr.To(tt.start), EndTime: ptr.To(TimeOfDay("23:59"))},
			})
			require.Equal(t, tt.wantDays, got.DayOfWeek)
			require.Equal(t, tt.wantStart, got.StartTime.GetHours())
		})
	}
}
