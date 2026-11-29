$names = @{
    '0x0000000a' = 'IRQL_NOT_LESS_OR_EQUAL (pilote)'; '0x0000001e' = 'KMODE_EXCEPTION_NOT_HANDLED'; '0x00000019' = 'BAD_POOL_HEADER'
    '0x0000001a' = 'MEMORY_MANAGEMENT (RAM ?)'; '0x0000003b' = 'SYSTEM_SERVICE_EXCEPTION'; '0x00000050' = 'PAGE_FAULT_IN_NONPAGED_AREA (RAM/pilote)'
    '0x0000007a' = 'KERNEL_DATA_INPAGE_ERROR (disque)'; '0x0000007b' = 'INACCESSIBLE_BOOT_DEVICE'; '0x0000007e' = 'SYSTEM_THREAD_EXCEPTION_NOT_HANDLED'
    '0x0000009f' = 'DRIVER_POWER_STATE_FAILURE'; '0x000000c2' = 'BAD_POOL_CALLER'; '0x000000d1' = 'DRIVER_IRQL_NOT_LESS_OR_EQUAL (pilote réseau/graphique)'
    '0x000000ef' = 'CRITICAL_PROCESS_DIED'; '0x000000f4' = 'CRITICAL_OBJECT_TERMINATION (disque)'; '0x00000116' = 'VIDEO_TDR_FAILURE (carte graphique)'
    '0x00000124' = 'WHEA_UNCORRECTABLE_ERROR (matériel : CPU, RAM, surchauffe)'; '0x00000133' = 'DPC_WATCHDOG_VIOLATION (pilote/SSD)'
    '0x00000139' = 'KERNEL_SECURITY_CHECK_FAILURE'; '0x00000154' = 'UNEXPECTED_STORE_EXCEPTION (disque)'; '0x000001a5' = 'USB/BLUETOOTH'
}
$events = @(Get-WinEvent -FilterHashtable @{ LogName = 'System'; Id = 1001; StartTime = (Get-Date).AddDays(-90) } -ErrorAction SilentlyContinue |
    Where-Object { $_.ProviderName -like '*WER-SystemErrorReporting*' -or $_.Message -match 'bugcheck|vérification' } | ForEach-Object {
        $msg = [string]$_.Message
        $code = $null
        if ($msg -match '0x[0-9a-fA-F]{8}') { $code = $Matches[0].ToLower() }
        [ordered]@{ date = $_.TimeCreated.ToString('s'); code = $code; name = $names[$code]; message = ($msg -replace '\s+', ' ').Substring(0, [Math]::Min(260, $msg.Length)) }
    })
$dumps = @()
foreach ($d in @("$env:SystemRoot\Minidump")) {
    if (Test-Path $d) { $dumps += @(Get-ChildItem $d -Filter *.dmp -ErrorAction SilentlyContinue | Sort-Object LastWriteTime -Descending | ForEach-Object { [ordered]@{ file = $_.Name; date = $_.LastWriteTime.ToString('s'); size_kb = [math]::Round($_.Length / 1KB, 0) } }) }
}
$full = Get-Item "$env:SystemRoot\MEMORY.DMP" -ErrorAction SilentlyContinue
$codes = @($events | Where-Object { $_.code } | Group-Object { $_.code } | Sort-Object Count -Descending | ForEach-Object { [ordered]@{ code = $_.Name; name = $names[$_.Name]; count = $_.Count } })
$cc = Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Control\CrashControl' -ErrorAction SilentlyContinue
$modes = @{ 0 = 'Aucun'; 1 = 'Complet'; 2 = 'Noyau'; 3 = 'Minidump (réduit)'; 7 = 'Automatique' }
[ordered]@{
    dump_setting   = $modes[[int]$cc.CrashDumpEnabled]
    dump_enabled   = ([int]$cc.CrashDumpEnabled -ne 0)
    crashes_90d    = $events.Count
    by_code        = $codes
    crashes        = @($events | Select-Object -First 15)
    minidumps      = $dumps
    full_dump_mb   = if ($full) { [math]::Round($full.Length / 1MB, 0) } else { $null }
    note           = 'Pour identifier le pilote exact, ouvrir le minidump avec WinDbg (!analyze -v) ou BlueScreenView.'
}
