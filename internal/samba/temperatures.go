package samba

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// TemperatureReading is one readable thermal sensor. Celsius is rounded to one
// decimal. Device is the hwmon device name or the thermal zone name.
type TemperatureReading struct {
	Name    string  `json:"name"`
	Device  string  `json:"device"`
	Source  string  `json:"source"`
	Celsius float64 `json:"celsius"`
}

var cpuHwmonNames = map[string]bool{
	"coretemp": true, "k10temp": true, "zenpower": true,
	"cputhermal": true, "socthermal": true, "cpu": true,
}

var cpuThermalTypes = map[string]bool{
	"x86pkgtemp": true, "k10temp": true, "zenpower": true,
	"cputhermal": true, "socthermal": true, "cpu": true,
}

func readTemperatures(sysRoot string) []TemperatureReading {
	readings := make([]TemperatureReading, 0)
	hwmonNames := make(map[string]bool)

	hwmons, _ := filepath.Glob(filepath.Join(sysRoot, "class", "hwmon", "hwmon*"))
	sort.Strings(hwmons)
	for _, dir := range hwmons {
		device := strings.TrimSpace(readSmallFile(filepath.Join(dir, "name")))
		if device == "" {
			device = filepath.Base(dir)
		}
		inputs, _ := filepath.Glob(filepath.Join(dir, "temp*_input"))
		sort.Strings(inputs)
		added := false
		for _, input := range inputs {
			celsius, ok := readMilliCelsius(input)
			if !ok {
				continue
			}
			label := strings.TrimSpace(readSmallFile(strings.TrimSuffix(input, "_input") + "_label"))
			if label == "" {
				label = strings.TrimSuffix(filepath.Base(input), "_input")
			}
			readings = append(readings, TemperatureReading{
				Name: label, Device: device, Source: "hwmon", Celsius: celsius,
			})
			added = true
		}
		if added {
			hwmonNames[normalizeSensorKey(device)] = true
		}
	}

	hasCPUHwmon := false
	for name := range hwmonNames {
		if cpuHwmonNames[name] {
			hasCPUHwmon = true
			break
		}
	}

	zones, _ := filepath.Glob(filepath.Join(sysRoot, "class", "thermal", "thermal_zone*"))
	sort.Strings(zones)
	for _, zone := range zones {
		// Read the static type first: ACPI temperature reads are slow, so do
		// not touch a zone that is only a duplicate of an hwmon sensor.
		typeName := strings.TrimSpace(readSmallFile(filepath.Join(zone, "type")))
		key := normalizeSensorKey(typeName)
		// The hwmon device is the detailed view of the same sensor; skip its
		// thermal-zone duplicate. CPU package thermal zones are duplicates of
		// coretemp/k10temp hwmon when that driver is present.
		if hwmonNames[key] || (hasCPUHwmon && cpuThermalTypes[key]) {
			continue
		}
		celsius, ok := readMilliCelsius(filepath.Join(zone, "temp"))
		if !ok {
			continue
		}
		device := filepath.Base(zone)
		name := typeName
		if name == "" {
			name = device
		}
		readings = append(readings, TemperatureReading{
			Name: name, Device: device, Source: "thermal", Celsius: celsius,
		})
	}

	sort.Slice(readings, func(i, j int) bool {
		if readings[i].Celsius != readings[j].Celsius {
			return readings[i].Celsius > readings[j].Celsius
		}
		if readings[i].Device != readings[j].Device {
			return readings[i].Device < readings[j].Device
		}
		return readings[i].Name < readings[j].Name
	})
	return readings
}

func readSmallFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}

func readMilliCelsius(path string) (float64, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	milli, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
	if err != nil {
		return 0, false
	}
	return round1(milli / 1000), true
}

func normalizeSensorKey(value string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(value) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}
