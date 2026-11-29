$target = [string]$P.target
if (-not $target) {
    $cfg = Get-NetIPConfiguration | Where-Object { $_.IPv4DefaultGateway } | Select-Object -First 1
    $target = if ($cfg) { $cfg.IPv4DefaultGateway[0].NextHop } else { '1.1.1.1' }
}
$count = 20
if ($P.count) { $count = [Math]::Min(100, [int]$P.count) }
$times = @()
for ($i = 0; $i -lt $count; $i++) {
    $r = Test-Connection -ComputerName $target -Count 1 -ErrorAction SilentlyContinue
    $times += if ($r) { [int]$r.ResponseTime } else { $null }
}
$ok = @($times | Where-Object { $_ -ne $null })
$jit = 0
for ($i = 1; $i -lt $ok.Count; $i++) { $jit += [Math]::Abs($ok[$i] - $ok[$i - 1]) }
[ordered]@{
    target   = $target
    sent     = $count
    received = $ok.Count
    loss_pct = [math]::Round(($count - $ok.Count) / $count * 100, 0)
    min_ms   = if ($ok.Count) { ($ok | Measure-Object -Minimum).Minimum } else { $null }
    avg_ms   = if ($ok.Count) { [math]::Round(($ok | Measure-Object -Average).Average, 1) } else { $null }
    max_ms   = if ($ok.Count) { ($ok | Measure-Object -Maximum).Maximum } else { $null }
    jitter_ms = if ($ok.Count -gt 1) { [math]::Round($jit / ($ok.Count - 1), 1) } else { $null }
    samples  = $times
}
