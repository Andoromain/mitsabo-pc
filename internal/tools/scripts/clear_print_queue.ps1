# Vide la file d'impression bloquée : arrêt du spouleur, suppression des travaux, redémarrage.
$spool = "$env:SystemRoot\System32\spool\PRINTERS"
$before = @(Get-ChildItem $spool -File -ErrorAction SilentlyContinue).Count
Stop-Service Spooler -Force
Start-Sleep -Seconds 2
Get-ChildItem $spool -File -ErrorAction SilentlyContinue | Remove-Item -Force -ErrorAction SilentlyContinue
Start-Service Spooler
Start-Sleep -Seconds 2
$after = @(Get-ChildItem $spool -File -ErrorAction SilentlyContinue).Count
[ordered]@{ ok = ((Get-Service Spooler).Status -eq 'Running'); files_before = $before; files_after = $after; spooler = [string](Get-Service Spooler).Status }
