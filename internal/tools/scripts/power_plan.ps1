$list = @(powercfg /list | ForEach-Object {
        if ($_ -match '([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})\s+\((.+?)\)(\s*\*)?') {
            [ordered]@{ guid = $Matches[1]; name = $Matches[2]; active = [bool]$Matches[3] }
        }
    })
$battery = @(Get-CimInstance Win32_Battery -ErrorAction SilentlyContinue | ForEach-Object {
        [ordered]@{ charge_pct = $_.EstimatedChargeRemaining; status = $_.BatteryStatus }
    })
[ordered]@{
    plans   = $list
    active  = @($list | Where-Object { $_.active } | Select-Object -First 1)
    laptop  = ($battery.Count -gt 0)
    battery = $battery
    known   = [ordered]@{
        equilibre        = '381b4222-f694-41f0-9685-ff5bb260df2e'
        performances     = '8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c'
        economie_energie = 'a1841308-3541-4fab-bc81-f71556f20b4a'
    }
}
