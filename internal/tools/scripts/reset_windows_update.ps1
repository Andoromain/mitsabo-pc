# Réparation classique de Windows Update : arrêt des services, renommage des
# caches (SoftwareDistribution, catroot2), redémarrage. Réversible : les
# anciens dossiers sont conservés avec le suffixe .old.
$svc = 'wuauserv', 'bits', 'cryptsvc', 'msiserver'
$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
Stop-Service $svc -Force -ErrorAction SilentlyContinue
Start-Sleep -Seconds 3
$renamed = @()
foreach ($cur in @("$env:SystemRoot\SoftwareDistribution", "$env:SystemRoot\System32\catroot2")) {
    if (Test-Path $cur) {
        try {
            Rename-Item $cur "$(Split-Path $cur -Leaf).old-$stamp" -ErrorAction Stop
            $renamed += "$cur -> $(Split-Path $cur -Leaf).old-$stamp"
        } catch { $renamed += "$cur : non renommé ($($_.Exception.Message))" }
    }
}
Start-Service $svc -ErrorAction SilentlyContinue
$state = @($svc | ForEach-Object { [ordered]@{ service = $_; status = [string](Get-Service $_ -ErrorAction SilentlyContinue).Status } })
[ordered]@{ ok = $true; renamed = $renamed; services = $state; note = 'Relancer ensuite la recherche de mises à jour. L''historique affiché dans Windows Update repart de zéro (les mises à jour installées restent).' }
