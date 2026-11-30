$status = @{ 0 = 'Prête'; 1 = 'En pause'; 2 = 'Erreur'; 3 = 'Suppression en cours'; 4 = 'Bourrage papier'; 5 = 'Plus de papier'; 6 = 'Alimentation manuelle'; 7 = 'Problème de papier'; 8 = 'Hors ligne'; 9 = 'Entrée/sortie active'; 10 = 'Occupée'; 11 = 'Impression'; 12 = 'Bac de sortie plein'; 13 = 'Non disponible'; 14 = 'En attente'; 15 = 'Traitement'; 16 = 'Initialisation'; 17 = 'Préchauffage'; 18 = 'Toner bas'; 19 = 'Plus de toner'; 20 = 'Problème de page'; 21 = 'Intervention utilisateur'; 22 = 'Mémoire saturée'; 23 = 'Capot ouvert'; 24 = 'Serveur inconnu'; 25 = 'Économie d''énergie' }
$default = (Get-CimInstance Win32_Printer -Filter 'Default=TRUE' -ErrorAction SilentlyContinue).Name
$printers = @(Get-Printer -ErrorAction SilentlyContinue | ForEach-Object {
        $jobs = @(Get-PrintJob -PrinterName $_.Name -ErrorAction SilentlyContinue)
        [ordered]@{
            name       = $_.Name
            default    = ($_.Name -eq $default)
            driver     = $_.DriverName
            port       = $_.PortName
            status     = $status[[int]$_.PrinterStatus]
            shared     = [bool]$_.Shared
            type       = [string]$_.Type
            jobs       = $jobs.Count
            jobs_error = @($jobs | Where-Object { "$($_.JobStatus)" -match 'Error|Blocked|Offline|PaperOut|UserIntervention' }).Count
            oldest_job = if ($jobs.Count) { ($jobs | Sort-Object SubmittedTime | Select-Object -First 1).SubmittedTime.ToString('s') } else { $null }
        }
    })
$sp = Get-Service Spooler -ErrorAction SilentlyContinue
$spool = "$env:SystemRoot\System32\spool\PRINTERS"
$files = @(Get-ChildItem $spool -File -ErrorAction SilentlyContinue)
[ordered]@{
    printers       = $printers
    default        = $default
    spooler        = if (-not $sp) { $null } elseif ("$($sp.Status)" -eq 'Running') { 'Démarré' } else { 'Arrêté' }
    spool_files    = $files.Count
    spool_mb       = [math]::Round(($files | Measure-Object Length -Sum).Sum / 1MB, 1)
}
