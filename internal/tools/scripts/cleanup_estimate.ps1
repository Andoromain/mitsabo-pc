function Get-SizeMB($path) {
    if (-not (Test-Path -LiteralPath $path)) { return 0 }
    $s = (Get-ChildItem -LiteralPath $path -Recurse -Force -File -ErrorAction SilentlyContinue | Measure-Object Length -Sum).Sum
    [math]::Round([double]$s / 1MB, 0)
}
$recycle = 0
try {
    $sh = New-Object -ComObject Shell.Application
    $rb = $sh.Namespace(0xA)
    $recycle = [math]::Round((($rb.Items() | Measure-Object -Property Size -Sum).Sum) / 1MB, 0)
} catch {}
[ordered]@{
    user_temp_mb    = Get-SizeMB $env:TEMP
    windows_temp_mb = Get-SizeMB "$env:SystemRoot\Temp"
    wu_cache_mb     = Get-SizeMB "$env:SystemRoot\SoftwareDistribution\Download"
    recycle_bin_mb  = $recycle
    note            = 'La corbeille contient des fichiers de l''utilisateur : ne la vider qu''avec son accord.'
}
