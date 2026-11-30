$cur = Get-Process -Id ([int]$P.pid) -ErrorAction SilentlyContinue
if (-not $cur) { return [ordered]@{ ok = $false; error = "Aucun processus avec le PID $($P.pid)" } }
if ($cur.ProcessName -ne [string]$P.name) {
    return [ordered]@{ ok = $false; error = "Le PID $($P.pid) correspond à '$($cur.ProcessName)', pas à '$($P.name)'. Rien n'a été arrêté." }
}
Stop-Process -Id $cur.Id -Force
Start-Sleep -Milliseconds 500
[ordered]@{ ok = $true; stopped = $cur.ProcessName; pid = $cur.Id; still_running = [bool](Get-Process -Id $cur.Id -ErrorAction SilentlyContinue) }
