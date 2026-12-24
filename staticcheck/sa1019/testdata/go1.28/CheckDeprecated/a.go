package pkg

import (
	"go/build"
	"net"
)

var _, _ = build.ArchChar("amd64") //@ diag(`build.ArchChar has been deprecated since Go 1.28`)
var _ net.DNSConfigError           //@ diag(`net.DNSConfigError has been deprecated since Go 1.28`)
