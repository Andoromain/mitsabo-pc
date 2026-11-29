$adapters = @(Get-NetAdapter -ErrorAction SilentlyContinue | Where-Object { $_.Status -eq 'Up' } | ForEach-Object {
        [ordered]@{ name = $_.Name; description = $_.InterfaceDescription; speed = $_.LinkSpeed; media = [string]$_.MediaType; mac = $_.MacAddress }
    })
$cfg = @(Get-NetIPConfiguration -ErrorAction SilentlyContinue | Where-Object { $_.IPv4DefaultGateway } | ForEach-Object {
        [ordered]@{
            interface = $_.InterfaceAlias
            ipv4      = @($_.IPv4Address | ForEach-Object { $_.IPAddress })
            gateway   = @($_.IPv4DefaultGateway | ForEach-Object { $_.NextHop })
            dns       = @($_.DNSServer | Where-Object { $_.AddressFamily -eq 2 } | ForEach-Object { $_.ServerAddresses })
        }
    })
function Ping-Avg($target) {
    try {
        $r = @(Test-Connection -ComputerName $target -Count 3 -ErrorAction Stop)
        return [ordered]@{ target = $target; ok = $true; avg_ms = [math]::Round(($r | Measure-Object ResponseTime -Average).Average, 0) }
    } catch { return [ordered]@{ target = $target; ok = $false; avg_ms = $null } }
}
$pings = @()
if ($cfg.Count -gt 0 -and $cfg[0].gateway.Count -gt 0) { $pings += Ping-Avg $cfg[0].gateway[0] }
$pings += Ping-Avg '1.1.1.1'
$dns = [ordered]@{ ok = $false; ms = $null }
try {
    $t = Measure-Command { $null = Resolve-DnsName -Name 'www.microsoft.com' -DnsOnly -ErrorAction Stop }
    $dns = [ordered]@{ ok = $true; ms = [math]::Round($t.TotalMilliseconds, 0) }
} catch {}
$proxy = Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Internet Settings' -ErrorAction SilentlyContinue
[ordered]@{
    adapters      = $adapters
    ip_config     = $cfg
    ping          = $pings
    dns_resolve   = $dns
    proxy_enabled = ($proxy.ProxyEnable -eq 1)
    proxy_server  = $proxy.ProxyServer
}
