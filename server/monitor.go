package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
)

// MonitorInfo represents a monitor record from the database.
type MonitorInfo struct {
	ID           int    `json:"id"`
	DeviceID     string `json:"device_id"`
	Serial       string `json:"serial"`
	Model        string `json:"model"`
	SizeCM       int    `json:"size_cm"`
	Resolution   string `json:"resolution"`
	Manufacturer string `json:"manufacturer"`
	CreatedAt    string `json:"created_at"`
}

// upsertMonitors handles saving monitor data from agent checkin payload into the DB.
// It deletes all existing monitors for the device then re-inserts (simpler than
// per-row upsert given monitors rarely change and serials can be empty/N/A).
func upsertMonitors(deviceID string, monitors []map[string]interface{}) {
	if len(monitors) == 0 {
		return
	}

	// Delete old records for this device first (full replace strategy)
	_, err := db.Exec(`DELETE FROM asset.monitors WHERE device_id = $1`, deviceID)
	if err != nil {
		log.Printf("[Monitor] Failed to clear old monitors for %s: %v", deviceID, err)
		return
	}

	for _, m := range monitors {
		serial := cleanString(fmt.Sprintf("%v", m["serial"]))
		model := cleanString(fmt.Sprintf("%v", m["model"]))
		manufacturer := cleanString(fmt.Sprintf("%v", m["manufacturer"]))
		resolution := cleanString(fmt.Sprintf("%v", m["resolution"]))
		if model == "" || model == "<nil>" {
			continue
		}
		if serial == "<nil>" {
			serial = "N/A"
		}
		if manufacturer == "<nil>" {
			manufacturer = ""
		}
		if resolution == "<nil>" {
			resolution = ""
		}

		sizeCM := 0
		if v, ok := m["size_cm"]; ok {
			switch val := v.(type) {
			case float64:
				sizeCM = int(val)
			case int:
				sizeCM = val
			}
		}

		_, err := db.Exec(`
			INSERT INTO asset.monitors (device_id, serial, model, size_cm, resolution, manufacturer)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, deviceID, serial, model, sizeCM, resolution, manufacturer)
		if err != nil {
			log.Printf("[Monitor] Insert error for device %s, model %s: %v", deviceID, model, err)
		}
	}
	log.Printf("[Monitor] Upserted %d monitor(s) for device %s", len(monitors), deviceID)
}

// getMonitors returns all monitors associated with a given device UUID.
func getMonitors(c *fiber.Ctx) error {
	uuid := c.Params("uuid")
	if uuid == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "uuid required"})
	}
	rows, err := db.Query(`
		SELECT id, device_id, serial, model, size_cm, resolution, manufacturer, created_at
		FROM asset.monitors
		WHERE device_id = $1
		ORDER BY id`, uuid)
	if err != nil {
		log.Printf("[Monitor] DB query error: %v", err)
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	defer rows.Close()

	var monitors []MonitorInfo
	for rows.Next() {
		var m MonitorInfo
		if err := rows.Scan(&m.ID, &m.DeviceID, &m.Serial, &m.Model,
			&m.SizeCM, &m.Resolution, &m.Manufacturer, &m.CreatedAt); err != nil {
			log.Printf("[Monitor] scan error: %v", err)
			continue
		}
		monitors = append(monitors, m)
	}
	if monitors == nil {
		monitors = []MonitorInfo{}
	}
	return c.JSON(monitors)
}

func registerMonitorRoutes(app *fiber.App) {
	v1 := app.Group("/api/v1")
	v1.Get("/devices/:uuid/monitors", verifyAdmin, getMonitors)
}
