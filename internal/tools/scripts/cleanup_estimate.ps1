function Get-SizeMB([string[]]$paths, $filter = '*') {
    $sum = 0
    foreach ($cur in $paths) {
        foreach ($r in @(Resolve-Path -Path $cur -ErrorAction SilentlyContinue)) {
            $sum += (Get-ChildItem -LiteralPath $r.Path -Recurse -Force -File -Filter $filter -ErrorAction SilentlyContinue | Measure-Object Length -Sum).Sum
        }
    }
    [math]::Round([double]$sum / 1MB, 0)
}
$recycle = 0
try {
    $sh = New-Object -ComObject Shell.Application
    $recycle = [math]::Round((($sh.Namespace(0xA).Items() | Measure-Object -Property Size -Sum).Sum) / 1MB, 0)
} catch {}
$lad = $env:LOCALAPPDATA
[ordered]@{
    user_temp_mb      = Get-SizeMB @($env:TEMP)
    windows_temp_mb   = Get-SizeMB @("$env:SystemRoot\Temp")
    wu_cache_mb       = Get-SizeMB @("$env:SystemRoot\SoftwareDistribution\Download")
    delivery_opt_mb   = Get-SizeMB @("$env:SystemRoot\SoftwareDistribution\DeliveryOptimization", "$env:SystemRoot\ServiceProfiles\NetworkService\AppData\Local\Microsoft\Windows\DeliveryOptimization\Cache")
    thumbnails_mb     = Get-SizeMB @("$lad\Microsoft\Windows\Explorer") 'thumbcache_*'
    error_reports_mb  = Get-SizeMB @("$env:ProgramData\Microsoft\Windows\WER\ReportArchive", "$env:ProgramData\Microsoft\Windows\WER\ReportQueue")
    browser_cache_mb  = Get-SizeMB @("$lad\Google\Chrome\User Data\*\Cache", "$lad\Google\Chrome\User Data\*\Code Cache", "$lad\Microsoft\Edge\User Data\*\Cache", "$lad\Microsoft\Edge\User Data\*\Code Cache", "$lad\Mozilla\Firefox\Profiles\*\cache2")
    minidumps_mb      = (Get-SizeMB @("$env:SystemRoot\Minidump")) + $(if (Test-Path "$env:SystemRoot\MEMORY.DMP") { [math]::Round((Get-Item "$env:SystemRoot\MEMORY.DMP").Length / 1MB, 0) } else { 0 })
    recycle_bin_mb    = $recycle
    note              = 'Corbeille : fichiers de l''utilisateur. Vidages mémoire : utiles pour analyser un écran bleu, à garder tant que le problème n''est pas résolu.'
}
