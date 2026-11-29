$codes = @{ 1 = 'Mal configuré'; 3 = 'Pilote corrompu ou mémoire insuffisante'; 10 = 'Ne peut pas démarrer'; 12 = 'Ressources insuffisantes'; 14 = 'Redémarrage nécessaire'; 18 = 'Réinstaller le pilote'; 19 = 'Registre corrompu'; 21 = 'En cours de suppression'; 22 = 'Désactivé'; 24 = 'Absent ou mal installé'; 28 = 'Pilote non installé'; 29 = 'Désactivé par le firmware'; 31 = 'Ne fonctionne pas correctement'; 32 = 'Service du pilote désactivé'; 37 = 'Échec d''initialisation'; 39 = 'Pilote corrompu ou absent'; 43 = 'Arrêté après signalement d''un problème'; 45 = 'Non connecté'; 52 = 'Signature invalide' }
$problems = @(Get-CimInstance Win32_PnPEntity -Filter 'ConfigManagerErrorCode <> 0' | ForEach-Object {
        [ordered]@{ name = $(if ($_.Name) { $_.Name } else { 'Périphérique inconnu (' + ($_.DeviceID -split '\\')[0] + ')' }); class = $_.PNPClass; code = $_.ConfigManagerErrorCode; meaning = $codes[[int]$_.ConfigManagerErrorCode]; device_id = $_.DeviceID }
    } | Where-Object { $_.code -ne 45 })
$limit = (Get-Date).AddYears(-5)
$old = @(Get-CimInstance Win32_PnPSignedDriver | Where-Object {
        $_.DriverDate -and $_.DriverDate -lt $limit -and $_.DriverProviderName -and $_.DriverProviderName -notmatch 'Microsoft' -and $_.DeviceName
    } | Sort-Object DriverDate | Select-Object -First 25 | ForEach-Object {
        [ordered]@{ device = $_.DeviceName; provider = $_.DriverProviderName; version = $_.DriverVersion; date = $_.DriverDate.ToString('yyyy-MM-dd'); class = $_.DeviceClass }
    })
[ordered]@{
    problem_devices = $problems
    old_drivers     = $old
    note            = 'Pilotes de plus de 5 ans hors Microsoft : à mettre à jour depuis le site du fabricant du PC si un problème est lié à ce matériel.'
}
