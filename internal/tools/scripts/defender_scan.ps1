$type = if ($P.type -eq 'full') { 'FullScan' } else { 'QuickScan' }
$before = Get-Date
Start-MpScan -ScanType $type
$threats = @(Get-MpThreatDetection -ErrorAction SilentlyContinue | Where-Object { $_.InitialDetectionTime -ge $before.AddMinutes(-1) } | ForEach-Object {
        $t = Get-MpThreat -ThreatID $_.ThreatID -ErrorAction SilentlyContinue
        [ordered]@{ name = $t.ThreatName; severity = $t.SeverityID; resources = ($_.Resources -join ' ; '); action_success = $_.ActionSuccess }
    })
[ordered]@{ ok = $true; scan = $type; duration_min = [math]::Round(((Get-Date) - $before).TotalMinutes, 1); threats_found = $threats.Count; threats = $threats }
