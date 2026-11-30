# État des logiciels du catalogue : installé (version) et installeur sur la clé.
$keys = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*', 'HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*', 'HKCU:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*'
$reg = @(Get-ItemProperty $keys -ErrorAction SilentlyContinue | Where-Object { $_.DisplayName })
$appx = @(Get-AppxPackage -AllUsers -ErrorAction SilentlyContinue)
$apps = @($P.apps | ForEach-Object {
        $a = $_
        $v = $null
        if ($a.appx) {
            $proc = $appx | Where-Object { $_.Name -eq $a.appx } | Sort-Object Version -Descending | Select-Object -First 1
            if ($proc) { $v = [string]$proc.Version }
        } else {
            $e = $reg | Where-Object { $_.DisplayName -match $a.detect } | Select-Object -First 1
            if ($e) { $v = if ($e.DisplayVersion) { [string]$e.DisplayVersion } else { 'installé' } }
        }
        $f = Join-Path $P.cache_dir $a.file
        $c = Get-Item $f -ErrorAction SilentlyContinue
        [ordered]@{
            id        = $a.id
            name      = $a.name
            installed = [bool]$v
            version   = $v
            cached    = [bool]$c
            cache_mb  = if ($c) { [math]::Round($c.Length / 1MB, 1) } else { $null }
            cache_date = if ($c) { $c.LastWriteTime.ToString('s') } else { $null }
        }
    })
[ordered]@{ apps = $apps; cache_dir = $P.cache_dir }
