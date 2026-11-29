$s = New-Object -ComObject Microsoft.Update.Session
$r = $s.CreateUpdateSearcher().Search("IsInstalled=0 and IsHidden=0 and Type='Software'")
if ($r.Updates.Count -eq 0) { return [ordered]@{ ok = $true; installed = 0; message = 'Aucune mise à jour en attente.' } }
$coll = New-Object -ComObject Microsoft.Update.UpdateColl
for ($i = 0; $i -lt $r.Updates.Count; $i++) {
    $u = $r.Updates.Item($i)
    if (-not $u.EulaAccepted) { continue } # n'accepte aucun contrat à la place de l'utilisateur
    [void]$coll.Add($u)
}
if ($coll.Count -eq 0) { return [ordered]@{ ok = $false; error = 'Les mises à jour en attente demandent d''accepter un contrat : passer par Windows Update.' } }
$dl = $s.CreateUpdateDownloader(); $dl.Updates = $coll; [void]$dl.Download()
$inst = $s.CreateUpdateInstaller(); $inst.Updates = $coll
$res = $inst.Install()
$codes = @{ 2 = 'Réussi'; 3 = 'Réussi avec erreurs'; 4 = 'Échec'; 5 = 'Annulé' }
$detail = @()
for ($i = 0; $i -lt $coll.Count; $i++) { $detail += [ordered]@{ title = $coll.Item($i).Title; result = $codes[[int]$res.GetUpdateResult($i).ResultCode] } }
[ordered]@{ ok = ($res.ResultCode -eq 2 -or $res.ResultCode -eq 3); result = $codes[[int]$res.ResultCode]; reboot_required = [bool]$res.RebootRequired; installed = $coll.Count; updates = $detail }
