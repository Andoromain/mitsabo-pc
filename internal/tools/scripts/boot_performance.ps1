$log = 'Microsoft-Windows-Diagnostics-Performance/Operational'
function Get-Data($e) {
    $h = @{}
    foreach ($d in ([xml]$e.ToXml()).Event.EventData.Data) { $h[$d.Name] = $d.'#text' }
    $h
}
$boots = @(Get-WinEvent -FilterHashtable @{ LogName = $log; Id = 100 } -MaxEvents 5 -ErrorAction SilentlyContinue | ForEach-Object {
        $d = Get-Data $_
        [ordered]@{
            date            = $_.TimeCreated.ToString('s')
            boot_time_s     = [math]::Round([double]$d['BootTime'] / 1000, 1)
            main_path_s     = [math]::Round([double]$d['MainPathBootTime'] / 1000, 1)
            post_boot_s     = [math]::Round([double]$d['BootPostBootTime'] / 1000, 1)
        }
    })
$culprits = @(Get-WinEvent -FilterHashtable @{ LogName = $log; Id = 101, 102, 103, 106, 109 } -MaxEvents 40 -ErrorAction SilentlyContinue | ForEach-Object {
        $d = Get-Data $_
        $name = $d['FriendlyName']
        if (-not $name) { $name = $d['Name'] }
        [ordered]@{
            type           = switch ($_.Id) { 101 { 'application' } 102 { 'pilote' } 103 { 'service' } 106 { 'tâche de fond' } 109 { 'périphérique' } }
            name           = $name
            file           = $d['Name']
            degradation_ms = [int]$d['DegradationTime']
            date           = $_.TimeCreated.ToString('s')
        }
    } | Group-Object { $_.name } | ForEach-Object {
        $g = $_.Group | Sort-Object { $_.degradation_ms } -Descending | Select-Object -First 1
        $g['occurrences'] = $_.Count
        $g
    } | Sort-Object { $_.degradation_ms } -Descending | Select-Object -First 15)
$fast = (Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Control\Session Manager\Power' -Name HiberbootEnabled -ErrorAction SilentlyContinue).HiberbootEnabled
[ordered]@{
    recent_boots      = $boots
    slow_boot_causes  = $culprits
    fast_startup      = ($fast -eq 1)
    note              = 'Nécessite les droits administrateur. Vide si le journal Diagnostics-Performance est désactivé.'
}
