# Audit en lecture seule : tâches planifiées suspectes, fichier hosts, extensions de navigateur.
$sus = '(\\AppData\\|\\Temp\\|\\ProgramData\\|\\Users\\Public\\)|(-enc|-encodedcommand|frombase64string|downloadstring|iex\b|invoke-expression)|(mshta|wscript|cscript|regsvr32|rundll32).*(http|\.js|\.vbs|\.hta)'
$tasks = @(Get-ScheduledTask -ErrorAction SilentlyContinue | Where-Object { $_.TaskPath -notlike '\Microsoft\*' } | ForEach-Object {
        $t = $_
        foreach ($a in $t.Actions) {
            $cmd = ("{0} {1}" -f $a.Execute, $a.Arguments).Trim()
            if ($cmd -and $cmd -match $sus) {
                [ordered]@{ name = $t.TaskName; path = $t.TaskPath; state = [string]$t.State; command = $cmd; author = $t.Author }
            }
        }
    })
$hostsPath = "$env:SystemRoot\System32\drivers\etc\hosts"
$hosts = @(Get-Content $hostsPath -ErrorAction SilentlyContinue | Where-Object { $_ -match '^\s*[^#\s]' } | ForEach-Object { $_.Trim() })
$hostsInfo = Get-Item $hostsPath -ErrorAction SilentlyContinue

function Get-ChromiumExt($browser, $base) {
    if (-not (Test-Path $base)) { return }
    Get-ChildItem $base -Directory -ErrorAction SilentlyContinue | Where-Object { $_.Name -eq 'Default' -or $_.Name -like 'Profile *' } | ForEach-Object {
        $prof = $_.Name
        Get-ChildItem (Join-Path $_.FullName 'Extensions') -Directory -ErrorAction SilentlyContinue | ForEach-Object {
            $m = Get-ChildItem $_.FullName -Recurse -Filter manifest.json -ErrorAction SilentlyContinue | Select-Object -First 1
            if ($m) {
                try {
                    $j = Get-Content $m.FullName -Raw -Encoding UTF8 | ConvertFrom-Json
                    $n = [string]$j.name
                    if ($n -like '__MSG_*') { $n = "(nom localisé) $($_.Name)" }
                    [ordered]@{ browser = $browser; profile = $prof; name = $n; version = $j.version; id = $_.Name }
                } catch {}
            }
        }
    }
}
$ext = @()
$ext += @(Get-ChromiumExt 'Chrome' "$env:LOCALAPPDATA\Google\Chrome\User Data")
$ext += @(Get-ChromiumExt 'Edge' "$env:LOCALAPPDATA\Microsoft\Edge\User Data")
$ff = "$env:APPDATA\Mozilla\Firefox\Profiles"
if (Test-Path $ff) {
    Get-ChildItem $ff -Directory | ForEach-Object {
        $pn = $_.Name
        $f = Join-Path $_.FullName 'extensions.json'
        if (Test-Path $f) {
            try {
                (Get-Content $f -Raw -Encoding UTF8 | ConvertFrom-Json).addons | Where-Object { $_.location -eq 'app-profile' } | ForEach-Object {
                    $ext += [ordered]@{ browser = 'Firefox'; profile = $pn; name = $_.defaultLocale.name; version = $_.version; id = $_.id }
                }
            } catch {}
        }
    }
}
[ordered]@{
    suspicious_tasks = $tasks
    hosts_entries    = $hosts
    hosts_modified   = if ($hostsInfo) { $hostsInfo.LastWriteTime.ToString('s') } else { $null }
    browser_extensions = @($ext | Where-Object { $_ })
    note             = 'Indices à vérifier, pas une détection antivirus. Une tâche signalée peut être légitime.'
}
