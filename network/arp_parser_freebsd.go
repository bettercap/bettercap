package network

import "regexp"

// FreeBSD arp -an prints "? (192.0.2.1) at 00:11:22:33:44:55 on em0 ...".
var ArpTableParser = regexp.MustCompile(`(?i)^\S+\s+\(([0-9.]+)\)\s+at\s+([0-9a-f]{1,2}(?::[0-9a-f]{1,2}){5})\s+on\s+(\S+)`)
var ArpTableTokens = 4
var ArpTableTokenIndex = []int{1, 2, 3}
var ArpCmd = "arp"
var ArpCmdOpts = []string{"-an"}
