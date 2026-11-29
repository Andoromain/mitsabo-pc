function Get-SizeMB($path) {
    if (-not (Test-Path -LiteralPath $path)) { return 0 }
    [math]::Round([double](Get-ChildItem -LiteralPath $path -Recurse -Force -File -ErrorAction SilentlyContinue | Measure-Object Length -Sum).Sum / 1MB, 0)
}
function Clear-Folder($path) {
    $before = Get-SizeMB $path
    Get-ChildItem -LiteralPath $path -Force -ErrorAction SilentlyContinue | Where-Object { $_.Name -ne 'mitsabo' } | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue
    $after = Get-SizeMB $path
    [ordered]@{ path = $path; before_mb = $before; after_mb = $after; freed_mb = $before - $after }
}
$results = @()
foreach ($t in @($P.targets)) {
    switch ($t) {
        'user_temp' { $results += Clear-Folder $env:TEMP }
        'windows_temp' { $results += Clear-Folder "$env:SystemRoot\Temp" }
        'wu_cache' {
            Stop-Service wuauserv, bits -Force -ErrorAction SilentlyContinue
            $results += Clear-Folder "$env:SystemRoot\SoftwareDistribution\Download"
            Start-Service bits, wuauserv -ErrorAction SilentlyContinue
        }
        'recycle_bin' {
            Clear-RecycleBin -Force -ErrorAction SilentlyContinue
            $results += [ordered]@{ path = 'Corbeille'; freed_mb = $null; note = 'vidée' }
        }
    }
}
$c = Get-CimInstance Win32_LogicalDisk -Filter "DeviceID='$($env:SystemDrive)'"
[ordered]@{ results = $results; total_freed_mb = ($results | Where-Object { $_.freed_mb } | Measure-Object -Property freed_mb -Sum).Sum; system_drive_free_gb = [math]::Round($c.FreeSpace / 1GB, 1); note = 'Les fichiers en cours d''utilisation sont ignorés.' }
