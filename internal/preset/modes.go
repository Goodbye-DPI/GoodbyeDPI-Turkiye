package preset

import "fmt"

type Profile struct {
	Version      string   `json:"version"`
	Mode         int      `json:"mode"`
	SniSplitByte int      `json:"sniSplitByte"`
	DnsEndpoint  string   `json:"dnsEndpoint"`
	Blacklist    string   `json:"blacklistFile"`
	CliArgs      []string `json:"cliArgs"`
}

func Build(mode int, sniSplit int, dns string, blacklist string) Profile {
	if mode < 1 || mode > 9 {
		mode = 9
	}
	if sniSplit < 1 || sniSplit > 40 {
		sniSplit = 2
	}
	args := []string{
		fmt.Sprintf("-%d", mode),
		"-e", fmt.Sprintf("%d", sniSplit),
		"-q",
	}
	if dns != "" {
		args = append(args, "--dns-addr", dns)
	}
	if blacklist != "" {
		args = append(args, "--blacklist", blacklist)
	}
	return Profile{
		Version:      "0.2.3rc3",
		Mode:         mode,
		SniSplitByte: sniSplit,
		DnsEndpoint:  dns,
		Blacklist:    blacklist,
		CliArgs:      args,
	}
}
