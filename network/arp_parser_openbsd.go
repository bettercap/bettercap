package network

import "regexp"

// OpenBSD arp -an starts with Host, Ethernet Address and Netif.
var ArpTableParser = regexp.MustCompile(`(?i)^\s*([0-9.]+)\s+([0-9a-f]{1,2}(?::[0-9a-f]{1,2}){5})\s+(\S+)`)
var ArpTableTokens = 4
var ArpTableTokenIndex = []int{1, 2, 3}
var ArpCmd = "arp"
var ArpCmdOpts = []string{"-an"}
