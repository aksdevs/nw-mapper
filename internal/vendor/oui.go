package vendor

import (
	"fmt"
	"strings"
)

// OUIEntry represents a MAC address OUI entry
type OUIEntry struct {
	OUI     string // 3 bytes in hex (AA:BB:CC)
	Company string
	Address string
	Updated string
}

// OUILookup provides MAC address OUI lookup functionality
type OUILookup struct {
	database map[string]*OUIEntry
	loaded   bool
}

// NewOUILookup creates a new OUI lookup instance
func NewOUILookup() *OUILookup {
	return &OUILookup{
		database: make(map[string]*OUIEntry),
		loaded:   false,
	}
}

// LoadDatabase loads the OUI database from hardcoded common vendors
func (o *OUILookup) LoadDatabase() error {
	if o.loaded {
		return nil
	}

	// Use hardcoded common vendors
	return o.loadCommonVendors()
}

// loadCommonVendors loads a hardcoded list of common vendors
func (o *OUILookup) loadCommonVendors() error {
	commonVendors := map[string]string{
		"000000": "Xerox",
		"000001": "Xerox",
		"000002": "Xerox",
		"000004": "Fujitsu",
		"000005": "Fujitsu",
		"000006": "Siemens",
		"000007": "Apple",
		"000009": "Hewlett Packard",
		"00000A": "Omron",
		"00000C": "Cisco",
		"00000D": "Fujitsu",
		"00000E": "Fujitsu",
		"00001D": "Cabletron",
		"00002F": "Cisco",
		"000039": "Nortel",
		"00003E": "Timex",
		"00004C": "Nortel",
		"000052": "SUN",
		"000053": "SUN",
		"000054": "Gould",
		"000055": "SUN",
		"00005A": "Siemens",
		"00005E": "Siemens",
		"001C14": "Google",
		"0050F2": "Microsoft",
		"001871": "Nortel",
		"002129": "Apple",
		"0016B6": "Apple",
		"0017F2": "Cisco",
		"00195B": "Cisco",
		"001A70": "Cisco",
		"001EBD": "Cisco",
		"00248C": "Apple",
		"0C29C0": "Google",
		"18B450": "Google",
		"5254C5": "VMware",
		"080027": "VirtualBox",
		"525400": "QEMU",
		"020054": "Hyperv",
		"001C42": "Parallels",
		"BC305B": "Raspberry Pi",
		"B827EB": "Raspberry Pi",
		"000EC6": "Gigabyte",
		"D8BB5C": "TP-Link",
		"C80E14": "TP-Link",
		"F4F26D": "TP-Link",
		"F40216": "TP-Link",
		"844013": "Ubiquiti",
		"6CC26F": "Ubiquiti",
		"0C47C0": "Ubiquiti",
		"A0F3C1": "Ubiquiti",
		"AC1E13": "Netgear",
		"E8947C": "Netgear",
		"001C88": "Netgear",
		"2437E1": "Amazon",
		"FCB448": "Amazon",
		"B83856": "Amazon",
		"D85D4C": "Amazon",
		"007063": "Dell",
		"0007B8": "Dell",
		"001018": "Dell",
		"005067": "HP/Hewlett Packard",
		"0002B3": "Intel",
		"001000": "Intel",
		"00D0B7": "Intel",
	}

	for oui, company := range commonVendors {
		o.database[oui] = &OUIEntry{
			OUI:     oui,
			Company: company,
		}
	}

	o.loaded = true
	return nil
}

// Lookup finds vendor information by MAC address
func (o *OUILookup) Lookup(macAddress string) *OUIEntry {
	if !o.loaded {
		o.LoadDatabase()
	}

	// Extract OUI (first 3 bytes)
	parts := strings.Split(macAddress, ":")
	if len(parts) < 3 {
		return nil
	}

	oui := strings.ToUpper(fmt.Sprintf("%s%s%s", parts[0], parts[1], parts[2]))
	if entry, exists := o.database[oui]; exists {
		return entry
	}

	return nil
}

// LookupByOUI finds vendor by OUI hex string
func (o *OUILookup) LookupByOUI(oui string) *OUIEntry {
	if !o.loaded {
		o.LoadDatabase()
	}

	normalized := strings.ToUpper(strings.ReplaceAll(oui, ":", ""))
	if entry, exists := o.database[normalized]; exists {
		return entry
	}

	return nil
}
