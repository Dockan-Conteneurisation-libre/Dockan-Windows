$ErrorActionPreference = "Stop"

$port = 8080
if ($env:PORT) {
  $port = [int]$env:PORT
}

$listener = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Any, $port)
$listener.Start()

Write-Host "Dockan Windows test app listening on port $port"

while ($true) {
  $client = $listener.AcceptTcpClient()
  try {
    $stream = $client.GetStream()
    $reader = [IO.StreamReader]::new($stream, [Text.Encoding]::ASCII, $false, 1024, $true)

    $requestLine = $reader.ReadLine()
    while ($reader.ReadLine()) {
    }

    $payload = [ordered]@{
      app = "dockan-windows-test"
      status = "ok"
      port = $port
      hostname = $env:COMPUTERNAME
      request = $requestLine
      time = (Get-Date).ToString("o")
    } | ConvertTo-Json -Compress

    $body = [Text.Encoding]::UTF8.GetBytes($payload)
    $headers = "HTTP/1.1 200 OK`r`nContent-Type: application/json; charset=utf-8`r`nContent-Length: $($body.Length)`r`nConnection: close`r`n`r`n"
    $headerBytes = [Text.Encoding]::ASCII.GetBytes($headers)

    $stream.Write($headerBytes, 0, $headerBytes.Length)
    $stream.Write($body, 0, $body.Length)
  } catch {
    Write-Error $_
  } finally {
    $client.Close()
  }
}
