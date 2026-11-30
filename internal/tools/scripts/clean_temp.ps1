function Get-SizeMB([string[]]$paths, $filter = '*') {
    $sum = 0
    foreach ($cur in $paths) {
        foreach ($r in @(Resolve-Path -Path $cur -ErrorAction SilentlyContinue)) {
            $sum += (Get-ChildItem -LiteralPath $r.Path -Recurse -Force -File -Filter $filter -ErrorAction SilentlyContinue | Measure-Object Length -Sum).Sum
        }
    }
    [math]::Round([double]$sum / 1MB, 0)
}
function Clear-Paths($label, [string[]]$paths, $filter = '*') {
    $before = Get-SizeMB $paths $filter
    foreach ($cur in $paths) {
        foreach ($r in @(Resolve-Path -Path $cur -ErrorAction SilentlyContinue)) {
            Get-ChildItem -LiteralPath $r.Path -Force -Filter $filter -ErrorAction SilentlyContinue |
                Where-Object { $_.Name -ne 'mitsabo' } | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue
        }
    }
    $after = Get-SizeMB $paths $filter
    [ordered]@{ target = $label; before_mb = $before; after_mb = $after; freed_mb = $before - $after }
}
$lad = $env:LOCALAPPDATA
$results = @()
foreach ($t in @($P.targets)) {
    switch ($t) {
        'user_temp' { $results += Clear-Paths 'Temporaires utilisateur' @($env:TEMP) }
        'windows_temp' { $results += Clear-Paths 'Temporaires Windows' @("$env:SystemRoot\Temp") }
        'wu_cache' {
            Stop-Service wuauserv, bits -Force -ErrorAction SilentlyContinue
            $results += Clear-Paths 'Cache Windows Update' @("$env:SystemRoot\SoftwareDistribution\Download")
            Start-Service bits, wuauserv -ErrorAction SilentlyContinue
        }
        'delivery_opt' {
            $paths = @("$env:SystemRoot\SoftwareDistribution\DeliveryOptimization", "$env:SystemRoot\ServiceProfiles\NetworkService\AppData\Local\Microsoft\Windows\DeliveryOptimization\Cache")
            $before = Get-SizeMB $paths
            try { Delete-DeliveryOptimizationCache -Force -ErrorAction Stop } catch {}
            $after = Get-SizeMB $paths
            $results += [ordered]@{ target = 'Optimisation de distribution'; before_mb = $before; after_mb = $after; freed_mb = $before - $after }
        }
        'thumbnails' { $results += Clear-Paths 'Cache des miniatures' @("$lad\Microsoft\Windows\Explorer") 'thumbcache_*' }
        'error_reports' { $results += Clear-Paths 'Rapports d''erreurs Windows' @("$env:ProgramData\Microsoft\Windows\WER\ReportArchive", "$env:ProgramData\Microsoft\Windows\WER\ReportQueue") }
        'browser_cache' { $results += Clear-Paths 'Cache des navigateurs' @("$lad\Google\Chrome\User Data\*\Cache", "$lad\Google\Chrome\User Data\*\Code Cache", "$lad\Microsoft\Edge\User Data\*\Cache", "$lad\Microsoft\Edge\User Data\*\Code Cache", "$lad\Mozilla\Firefox\Profiles\*\cache2") }
        'minidumps' {
            $r = Clear-Paths 'Vidages mémoire' @("$env:SystemRoot\Minidump")
            if (Test-Path "$env:SystemRoot\MEMORY.DMP") {
                $sz = [math]::Round((Get-Item "$env:SystemRoot\MEMORY.DMP").Length / 1MB, 0)
                Remove-Item "$env:SystemRoot\MEMORY.DMP" -Force -ErrorAction SilentlyContinue
                if (-not (Test-Path "$env:SystemRoot\MEMORY.DMP")) { $r.freed_mb += $sz }
            }
            $results += $r
        }
        'recycle_bin' {
            Clear-RecycleBin -Force -ErrorAction SilentlyContinue
            $results += [ordered]@{ target = 'Corbeille'; freed_mb = $null; note = 'vidée' }
        }
    }
}
$c = Get-CimInstance Win32_LogicalDisk -Filter "DeviceID='$($env:SystemDrive)'"
[ordered]@{ results = $results; total_freed_mb = ($results | ForEach-Object { $_.freed_mb } | Where-Object { $_ } | Measure-Object -Sum).Sum; system_drive_free_gb = [math]::Round($c.FreeSpace / 1GB, 1); note = 'Les fichiers en cours d''utilisation (navigateur ouvert, miniatures affichées) sont ignorés.' }
