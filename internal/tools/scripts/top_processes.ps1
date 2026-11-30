$limit = 15
if ($P.limit) { $limit = [int]$P.limit }
$n = (Get-CimInstance Win32_ComputerSystem).NumberOfLogicalProcessors
# Premier échantillon souvent à zéro : on mesure deux fois.
$null = Get-CimInstance Win32_PerfFormattedData_PerfProc_Process
Start-Sleep -Seconds 1
$all = Get-CimInstance Win32_PerfFormattedData_PerfProc_Process |
    Where-Object { $_.Name -ne '_Total' -and $_.Name -ne 'Idle' }

function Convert-Proc($cur) {
    $path = $null
    try { $path = (Get-Process -Id $cur.IDProcess -ErrorAction Stop).Path } catch {}
    [ordered]@{
        name    = $cur.Name
        pid     = [int]$cur.IDProcess
        cpu_pct = [math]::Round($cur.PercentProcessorTime / $n, 1)
        ram_mb  = [math]::Round($cur.WorkingSetPrivate / 1MB, 0)
        io_kbps = [math]::Round($cur.IODataBytesPersec / 1KB, 0)
        path    = $path
    }
}

[ordered]@{
    by_cpu = @($all | Sort-Object PercentProcessorTime -Descending | Select-Object -First $limit | ForEach-Object { Convert-Proc $_ })
    by_ram = @($all | Sort-Object WorkingSetPrivate -Descending | Select-Object -First $limit | ForEach-Object { Convert-Proc $_ })
    by_io  = @($all | Sort-Object IODataBytesPersec -Descending | Select-Object -First 5 | ForEach-Object { Convert-Proc $_ })
    process_count = @($all).Count
}
