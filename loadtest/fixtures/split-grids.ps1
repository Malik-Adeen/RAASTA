# Cuts every grid image in .\grids into tiles and saves them as JPEGs in .\photos-generated.
# Usage (from loadtest\fixtures):  .\split-grids.ps1            # 4x4 grids
#                                  .\split-grids.ps1 -Size 3     # 3x3 grids
param([int]$Size = 4, [int]$Quality = 85)

Add-Type -AssemblyName System.Drawing
$in  = Join-Path $PSScriptRoot 'grids'
$out = Join-Path $PSScriptRoot 'photos-generated'
New-Item -ItemType Directory -Force $out | Out-Null

$codec = [System.Drawing.Imaging.ImageCodecInfo]::GetImageEncoders() | Where-Object MimeType -eq 'image/jpeg'
$params = New-Object System.Drawing.Imaging.EncoderParameters 1
$params.Param[0] = New-Object System.Drawing.Imaging.EncoderParameter ([System.Drawing.Imaging.Encoder]::Quality), ([long]$Quality)

$n = (Get-ChildItem $out -Filter *.jpg -ErrorAction SilentlyContinue).Count
foreach ($file in Get-ChildItem $in -Include *.png, *.jpg, *.jpeg, *.webp -File -Recurse) {
  $img = [System.Drawing.Image]::FromFile($file.FullName)
  try {
    $w = [int][math]::Floor($img.Width / $Size); $h = [int][math]::Floor($img.Height / $Size)
    $inset = [int][math]::Max(4, $w * 0.012)  # trims the thin seam between tiles
    for ($r = 0; $r -lt $Size; $r++) {
      for ($c = 0; $c -lt $Size; $c++) {
        $tile = [System.Drawing.Bitmap]::new([int]($w - 2 * $inset), [int]($h - 2 * $inset))
        $g = [System.Drawing.Graphics]::FromImage($tile)
        $src = [System.Drawing.Rectangle]::new([int]($c * $w + $inset), [int]($r * $h + $inset), [int]($w - 2 * $inset), [int]($h - 2 * $inset))
        $g.DrawImage($img, [System.Drawing.Rectangle]::new(0, 0, $tile.Width, $tile.Height), $src, [System.Drawing.GraphicsUnit]::Pixel)
        $g.Dispose()
        $n++
        $tile.Save((Join-Path $out ('gen-{0:D3}.jpg' -f $n)), $codec, $params)
        $tile.Dispose()
      }
    }
    Write-Host "$($file.Name): $($Size * $Size) tiles"
  } finally { $img.Dispose() }
}
Write-Host "Total tiles in photos-generated: $n"
