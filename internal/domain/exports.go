package domain

import (
	"encoding/csv"
	"strconv"
	"time"
)

func AlertsCSV(alerts []Alert) [][]string {
	rows := [][]string{{"id", "station", "title", "severity", "state", "raised_at"}}
	for _, a := range alerts {
		rows = append(rows, []string{a.ID, a.StationID, a.Title, string(a.Severity), string(a.State), a.RaisedAt.Format(time.RFC3339)})
	}
	return rows
}
func WriteAlertsCSV(writer *csv.Writer, alerts []Alert) error {
	for _, row := range AlertsCSV(alerts) {
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
func MetricsCSV(metrics Metrics) [][]string {
	return [][]string{{"open", "critical", "warning", "stations", "offline"}, {strconv.Itoa(metrics.Open), strconv.Itoa(metrics.Critical), strconv.Itoa(metrics.Warning), strconv.Itoa(metrics.Stations), strconv.Itoa(metrics.Offline)}}
}
func ReportCSV(report Report) [][]string {
	return [][]string{{"id", "zone", "open", "critical", "offline"}, {report.ID, report.Zone, strconv.Itoa(report.OpenAlerts), strconv.Itoa(report.CriticalAlerts), strconv.Itoa(report.OfflineStations)}}
}
