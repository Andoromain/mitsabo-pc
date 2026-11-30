$codes = @{
    '0x80070002' = 'Fichiers de mise à jour manquants : réparer Windows Update'
    '0x80070003' = 'Chemin introuvable : réparer Windows Update'
    '0x8007000e' = 'Mémoire insuffisante pendant l''installation'
    '0x80070070' = 'Espace disque insuffisant'
    '0x80070422' = 'Service Windows Update désactivé'
    '0x80070643' = 'Échec d''installation (souvent .NET ou Defender) : relancer, sinon réparer'
    '0x800705b4' = 'Délai dépassé : connexion lente ou serveur occupé'
    '0x80073712' = 'Magasin de composants endommagé : lancer DISM'
    '0x800f0922' = 'Échec (partition système réservée pleine ou connexion VPN)'
    '0x800f081f' = 'Fichiers sources introuvables : lancer DISM'
    '0x800f0831' = 'Mise à jour précédente manquante : DISM puis réessayer'
    '0x8024402c' = 'Connexion aux serveurs impossible (proxy, DNS, pare-feu)'
    '0x80244022' = 'Serveur indisponible : réessayer plus tard'
    '0x8024a105' = 'Erreur de l''agent Windows Update : réparer Windows Update'
    '0x80240034' = 'Téléchargement échoué : réparer Windows Update'
    '0xc1900101' = 'Échec de mise à niveau, souvent un pilote : mettre à jour les pilotes'
    '0x80240fff' = 'Erreur de recherche : réparer Windows Update'
}
$res = @{ 0 = 'Non commencée'; 1 = 'En cours'; 2 = 'Réussie'; 3 = 'Réussie avec erreurs'; 4 = 'Échec'; 5 = 'Annulée' }
$s = New-Object -ComObject Microsoft.Update.Session
$h = $s.CreateUpdateSearcher()
$n = $h.GetTotalHistoryCount()
$items = @()
if ($n -gt 0) {
    $h.QueryHistory(0, [Math]::Min(60, $n)) | ForEach-Object {
        if (-not $_.Title) { return }
        $hr = if ($_.HResult) { '0x{0:x8}' -f $_.HResult } else { $null }
        $items += [ordered]@{
            date   = $_.Date.ToLocalTime().ToString('s')
            title  = $_.Title
            result = $res[[int]$_.ResultCode]
            failed = ([int]$_.ResultCode -eq 4 -or [int]$_.ResultCode -eq 5)
            code   = if ([int]$_.ResultCode -eq 4) { $hr } else { $null }
            hint   = if ([int]$_.ResultCode -eq 4) { $codes[$hr] } else { $null }
        }
    }
}
$failed = @($items | Where-Object { $_.failed })
$repeat = @($failed | Group-Object { $_.title } | Where-Object { $_.Count -ge 2 } | ForEach-Object { [ordered]@{ title = $_.Name; failures = $_.Count } })
[ordered]@{ total = $items.Count; failed_count = $failed.Count; repeated_failures = $repeat; history = $items }
