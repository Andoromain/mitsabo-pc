# Diagnostic réseau : DNS comparés, ports, passerelle, chemin vers Internet.
function Time-Dns($server, $name) {
    $sw = [Diagnostics.Stopwatch]::StartNew()
    try {
        if ($server) { $null = Resolve-DnsName -Name $name -Server $server -DnsOnly -NoHostsFile -QuickTimeout -ErrorAction Stop }
        else { $null = Resolve-DnsName -Name $name -DnsOnly -NoHostsFile -QuickTimeout -ErrorAction Stop }
        return [math]::Round($sw.Elapsed.TotalMilliseconds, 0)
    } catch { return $null }
}
$names = @('www.google.com', 'www.microsoft.com', 'www.facebook.com')
$cfg = Get-NetIPConfiguration | Where-Object { $_.IPv4DefaultGateway } | Select-Object -First 1
$current = @($cfg.DNSServer | Where-Object { $_.AddressFamily -eq 2 } | ForEach-Object { $_.ServerAddresses }) | Select-Object -First 1
$dns = @()
foreach ($s in @(@{ n = "DNS actuel ($current)"; ip = $null }, @{ n = 'Cloudflare 1.1.1.1'; ip = '1.1.1.1' }, @{ n = 'Google 8.8.8.8'; ip = '8.8.8.8' })) {
    $times = @($names | ForEach-Object { Time-Dns $s.ip $_ })
    $ok = @($times | Where-Object { $_ -ne $null })
    $dns += [ordered]@{ server = $s.n; ok = $ok.Count; failed = $times.Count - $ok.Count; avg_ms = if ($ok.Count) { [math]::Round(($ok | Measure-Object -Average).Average, 0) } else { $null } }
}
$ports = @()
foreach ($cur in @(@{ h = 'www.microsoft.com'; port = 443; n = 'Web sécurisé (HTTPS)' }, @{ h = 'www.microsoft.com'; port = 80; n = 'Web (HTTP)' }, @{ h = 'outlook.office365.com'; port = 993; n = 'Messagerie (IMAP)' })) {
    $ok = $false
    try { $ok = [bool](Test-NetConnection -ComputerName $cur.h -Port $cur.port -InformationLevel Quiet -WarningAction SilentlyContinue) } catch {}
    $ports += [ordered]@{ service = $cur.n; host = $cur.h; port = $cur.port; ok = $ok }
}
$gw = $null
if ($cfg -and $cfg.IPv4DefaultGateway) {
    $g = $cfg.IPv4DefaultGateway[0].NextHop
    $r = @(Test-Connection -ComputerName $g -Count 10 -ErrorAction SilentlyContinue)
    $gw = [ordered]@{ gateway = $g; sent = 10; received = $r.Count; loss_pct = [math]::Round((10 - $r.Count) * 10, 0); avg_ms = if ($r.Count) { [math]::Round(($r | Measure-Object ResponseTime -Average).Average, 0) } else { $null } }
}
$hops = @()
try {
    $tr = Test-NetConnection -ComputerName 1.1.1.1 -TraceRoute -Hops 15 -WarningAction SilentlyContinue
    $i = 0
    foreach ($ip in $tr.TraceRoute) {
        $i++
        $ms = $null
        if ($ip -and $ip -ne '0.0.0.0') {
            $pr = Test-Connection -ComputerName $ip -Count 1 -ErrorAction SilentlyContinue
            if ($pr) { $ms = $pr.ResponseTime }
        }
        $hops += [ordered]@{ hop = $i; ip = $ip; ms = $ms }
    }
} catch {}
[ordered]@{
    interface = if ($cfg) { $cfg.InterfaceAlias } else { $null }
    dns       = $dns
    ports     = $ports
    gateway   = $gw
    traceroute = $hops
}
