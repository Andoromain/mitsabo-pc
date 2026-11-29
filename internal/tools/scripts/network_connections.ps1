$procs = @{}
Get-Process | ForEach-Object { $procs[$_.Id] = $_ }
$est = @(Get-NetTCPConnection -State Established -ErrorAction SilentlyContinue | Where-Object { $_.RemoteAddress -notmatch '^(127\.|::1)' })
$byProc = @($est | Group-Object OwningProcess | Sort-Object Count -Descending | Select-Object -First 25 | ForEach-Object {
        $p = $procs[[int]$_.Name]
        $path = $null; try { $path = $p.Path } catch {}
        [ordered]@{
            process  = if ($p) { $p.ProcessName } else { "PID $($_.Name)" }
            pid      = [int]$_.Name
            count    = $_.Count
            remotes  = @($_.Group | ForEach-Object { "$($_.RemoteAddress):$($_.RemotePort)" } | Select-Object -Unique -First 6)
            path     = $path
        }
    })
$listen = @(Get-NetTCPConnection -State Listen -ErrorAction SilentlyContinue | Where-Object { $_.LocalAddress -notmatch '^(127\.|::1)' } | Sort-Object LocalPort -Unique | Select-Object -First 40 | ForEach-Object {
        $p = $procs[[int]$_.OwningProcess]
        [ordered]@{ port = $_.LocalPort; address = $_.LocalAddress; process = if ($p) { $p.ProcessName } else { "PID $($_.OwningProcess)" } }
    })
[ordered]@{ established = $est.Count; by_process = $byProc; listening = $listen }
