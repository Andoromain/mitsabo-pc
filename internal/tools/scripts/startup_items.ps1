$base = 'Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved'
function Get-ApprovedKey($loc) {
    if ($loc -like 'HKLM*' -and $loc -like '*Wow6432Node*') { return "HKLM:\$base\Run32" }
    if ($loc -like 'HKLM*') { return "HKLM:\$base\Run" }
    if ($loc -like 'HKU*' -or $loc -like 'HKCU*') { return "HKCU:\$base\Run" }
    if ($loc -eq 'Common Startup') { return "HKLM:\$base\StartupFolder" }
    if ($loc -eq 'Startup') { return "HKCU:\$base\StartupFolder" }
    return $null
}
function Get-ValueName($item) {
    if ($item.Location -eq 'Startup' -or $item.Location -eq 'Common Startup') {
        $folder = if ($item.Location -eq 'Startup') { [Environment]::GetFolderPath('Startup') } else { [Environment]::GetFolderPath('CommonStartup') }
        $f = Get-ChildItem -LiteralPath $folder -ErrorAction SilentlyContinue | Where-Object { $_.BaseName -eq $item.Name -or $_.Name -eq $item.Command } | Select-Object -First 1
        if ($f) { return $f.Name }
    }
    return $item.Name
}
$items = Get-CimInstance Win32_StartupCommand | ForEach-Object {
    $key = Get-ApprovedKey $_.Location
    $vn = Get-ValueName $_
    $enabled = $true
    if ($key) {
        $v = (Get-ItemProperty -LiteralPath $key -Name $vn -ErrorAction SilentlyContinue).$vn
        if ($v -and ($v[0] -band 1) -eq 1) { $enabled = $false }
    }
    [ordered]@{
        name     = $_.Name
        command  = $_.Command
        location = $_.Location
        user     = $_.User
        enabled  = $enabled
    }
}
$tasks = @(Get-ScheduledTask -ErrorAction SilentlyContinue | Where-Object {
        $_.State -ne 'Disabled' -and $_.TaskPath -notlike '\Microsoft\*' -and
        ($_.Triggers | Where-Object { $_.CimClass.CimClassName -in 'MSFT_TaskLogonTrigger', 'MSFT_TaskBootTrigger' })
    } | ForEach-Object { [ordered]@{ name = $_.TaskName; path = $_.TaskPath; author = $_.Author } })
[ordered]@{
    items            = @($items)
    enabled_count    = @($items | Where-Object { $_.enabled }).Count
    logon_tasks      = $tasks
    note             = 'Pour une vue complète (services, drivers, extensions), utiliser tools\Autoruns.'
}
