# Active l'enregistrement d'un vidage mémoire lors d'un écran bleu (réversible).
$key = 'HKLM:\SYSTEM\CurrentControlSet\Control\CrashControl'
$before = [int](Get-ItemProperty $key -ErrorAction Stop).CrashDumpEnabled
if ($before -ne 0) { return [ordered]@{ ok = $true; changed = $false; message = 'Les vidages mémoire sont déjà activés.' } }
Set-ItemProperty -Path $key -Name CrashDumpEnabled -Value 7
Set-ItemProperty -Path $key -Name MinidumpDir -Value '%SystemRoot%\Minidump'
[ordered]@{ ok = $true; changed = $true; before = 'Aucun'; after = 'Automatique (MEMORY.DMP + minidumps)'; message = 'Le prochain écran bleu laissera un fichier exploitable.' }
