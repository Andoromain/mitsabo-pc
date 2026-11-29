$s = New-Object -ComObject Microsoft.Update.Session
$searcher = $s.CreateUpdateSearcher()
$r = $searcher.Search("IsInstalled=0 and IsHidden=0 and Type='Software'")
$list = @()
for ($i = 0; $i -lt $r.Updates.Count; $i++) {
    $u = $r.Updates.Item($i)
    $kb = @(); foreach ($k in $u.KBArticleIDs) { $kb += "KB$k" }
    $list += [ordered]@{
        title     = $u.Title
        kb        = ($kb -join ', ')
        size_mb   = [math]::Round($u.MaxDownloadSize / 1MB, 0)
        severity  = $u.MsrcSeverity
        reboot    = [bool]$u.InstallationBehavior.RebootBehavior
        downloaded = [bool]$u.IsDownloaded
    }
}
[ordered]@{ count = $list.Count; updates = $list; total_mb = [math]::Round([double](($list | ForEach-Object { $_.size_mb } | Measure-Object -Sum).Sum), 0) }
