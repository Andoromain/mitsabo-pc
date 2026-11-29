$keys = @(
    'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*',
    'HKLM:\Software\Wow6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*',
    'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*'
)
$apps = @(Get-ItemProperty $keys -ErrorAction SilentlyContinue |
    Where-Object { $_.DisplayName -and -not $_.SystemComponent -and -not $_.ParentKeyName } |
    Sort-Object DisplayName -Unique | ForEach-Object {
        [ordered]@{
            name      = $_.DisplayName
            version   = $_.DisplayVersion
            publisher = $_.Publisher
            installed = $_.InstallDate
            size_mb   = if ($_.EstimatedSize) { [math]::Round($_.EstimatedSize / 1024, 0) } else { $null }
        }
    })
[ordered]@{ count = $apps.Count; programs = $apps }
