package service

import (
	" sort\
 \sync\
 \time\
)

type VPNGateService struct{}

const (
 vpnGateAPIURL = \https://www.vpngate.net/api/iphone/\
 vpnGateCacheTTL = 5 * time.Minute
 vpnGateMaxServers = 100
)

type VPNGateServer struct {
 HostName string \json:\hostName\\
 IP string \json:\ip\\
 CountryLong string \json:\countryLong\\
 CountryShort string \json:\countryShort\\
 CountryShortLower string \json:\countryShortLower\\
 NumSessions int64 \json:\numSessions\\
 ISP string \json:\isp\\
 ASN string \json:\asn\\
 IPType string \json:\ipType\\
 LocalPing int64 \json:\localPing\\
 Proto string \json:\proto\\
 Port string \json:\port\\
 OpenVPNConfig string \json:\openVPNConfig\\
 HttpLatency int64 \json:\httpLatency\\
 CountryLongZH string \json:\countryLongZH\\
}

var vpnGateCache struct {
 sync.Mutex
 servers []VPNGateServer
 expires time.Time
}

var (
 lastFetchTime time.Time
 lastFetchTimeMutex sync.Mutex
)

func (s *VPNGateService) ListServers(refresh bool) ([]VPNGateServer, error) {
 return s.ListServersWithUnavailable(refresh, false)
}

func (s *VPNGateService) ListServersWithUnavailable(refresh bool, includeUnavailable bool) ([]VPNGateServer, error) {
 vpnGateCache.Lock()
 defer vpnGateCache.Unlock()
 if !refresh && time.Now().Before(vpnGateCache.expires) {
 if includeUnavailable {
 return cloneVPNGateServers(vpnGateCache.servers), nil
 }
 return cloneVPNGateServers(filterVPNGateAvailable(vpnGateCache.servers)), nil
 }
 servers, err := loadVPNGateServers()
 if err != nil {
 return nil, err
 }
 vpnGateCache.servers = limitVPNGateServers(servers, vpnGateMaxServers)
 vpnGateCache.expires = time.Now().Add(vpnGateCacheTTL)
 lastFetchTimeMutex.Lock()
 lastFetchTime = time.Now()
 lastFetchTimeMutex.Unlock()
 if includeUnavailable {
 return cloneVPNGateServers(vpnGateCache.servers), nil
 }
 return cloneVPNGateServers(filterVPNGateAvailable(vpnGateCache.servers)), nil
}

func (s *VPNGateService) GetLastFetchTime() time.Time {
 lastFetchTimeMutex.Lock()
 defer lastFetchTimeMutex.Unlock()
 return lastFetchTime
}

func loadVPNGateServers() ([]VPNGateServer, error) {
 servers, err := (VPNGateFetcher{}).Fetch()
 if err != nil {
 return nil, err
 }
 servers = (VPNGateValidator{}).Validate(servers)
 sort.Slice(servers, func(i, j int) bool {
 ai, aj := servers[i].LocalPing, servers[j].LocalPing
 if ai < 0 { ai = 999999 }
 if aj < 0 { aj = 999999 }
 return ai < aj
 })
 return servers, nil
}

func filterVPNGateAvailable(servers []VPNGateServer) []VPNGateServer {
 out := make([]VPNGateServer, 0, len(servers))
 for _, s := range servers {
 if s.LocalPing >= 0 {
 out = append(out, s)
 }
 }
 return out
}

func limitVPNGateServers(servers []VPNGateServer, max int) []VPNGateServer {
 if len(servers) <= max { return servers }
 return servers[:max]
}

func cloneVPNGateServers(servers []VPNGateServer) []VPNGateServer {
 out := make([]VPNGateServer, len(servers))
 copy(out, servers)
 return out
}
