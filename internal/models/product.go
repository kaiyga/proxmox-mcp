// Package models holds the domain types shared by all layers.
package models

// Product describes one member of the Proxmox family.
type Product struct {
	Name       string // short id used in tool arguments and errors, e.g. "pve"
	EnvPrefix  string // prefix of <PREFIX>_URL and <PREFIX>_API_TOKEN
	AuthPrefix string // Authorization header value prefix, token is appended
	TokenSep   string // separator between token id and secret: "user@realm!name<sep>secret"
}

// PVE is Proxmox Virtual Environment.
var PVE = Product{Name: "pve", EnvPrefix: "PVE", AuthPrefix: "PVEAPIToken=", TokenSep: "="}

// PBS is Proxmox Backup Server. Its token is "user@realm!name:secret" (colon, unlike PVE).
var PBS = Product{Name: "pbs", EnvPrefix: "PBS", AuthPrefix: "PBSAPIToken=", TokenSep: ":"}

// Products lists every supported product.
var Products = []Product{PVE, PBS}
