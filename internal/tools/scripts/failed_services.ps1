$svc = @(Get-CimInstance Win32_Service -Filter "StartMode='Auto' AND State<>'Running'" | ForEach-Object {
        [ordered]@{
            name        = $_.Name
            display     = $_.DisplayName
            state       = $_.State
            exit_code   = $_.ExitCode
            path        = $_.PathName
        }
    })
[ordered]@{
    stopped_auto_services = $svc
    note = 'Les services à démarrage différé ou sur déclencheur peuvent être arrêtés normalement (exit_code 0). Un exit_code différent de 0 indique un échec.'
}
