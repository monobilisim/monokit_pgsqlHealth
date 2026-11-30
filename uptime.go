package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	lib "github.com/monobilisim/monokit_lib"
	"github.com/rs/zerolog"
)

const uptimeQuery = "SELECT pg_postmaster_start_time(), now() - pg_postmaster_start_time()"

func LogUptime(logger zerolog.Logger) {
	uptime, err := GetUptime(logger)
	if err != nil {
		lib.ReportCheck(lib.Check{Section: "PostgreSQL Access", Name: "Uptime", OK: false, Value: err.Error()})
		return
	}
	lib.ReportCheck(lib.Check{Section: "PostgreSQL Access", Name: "Uptime", OK: true, Value: formatUptime(uptime.Uptime)})
	logger.Debug().Interface("uptime", uptime).Msg("PostgreSQL uptime")
}

func GetUptime(logger zerolog.Logger) (uptime UptimeInfo, err error) {
	var interval pgtype.Interval
	err = Connection.QueryRow(context.Background(), uptimeQuery).Scan(&uptime.StartTime, &interval)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to select pg_postmaster_start_time()")
		return
	}
	uptime.Uptime = ToDuration(interval)
	return
}

// formatUptime renders a duration as days, hours and minutes, e.g. "12d 4h 30m".
func formatUptime(d time.Duration) string {
	d = d.Round(time.Minute)
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	return fmt.Sprintf("%dh %dm", hours, minutes)
}
