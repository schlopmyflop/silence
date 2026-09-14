& {
    $ErrorActionPreference = 'Stop'

    $repo = 'schlopmyflop/silence'
    $version = $env:SILENCE_VERSION
    $dir = if ($env:SILENCE_INSTALL_DIR) { $env:SILENCE_INSTALL_DIR } else { Join-Path $HOME 'bin' }

    $machine = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
    $arch = switch ($machine) {
        'AMD64' { 'amd64' }
        'ARM64' { 'arm64' }
        default { throw "silence install: unsupported architecture $machine" }
    }

    if (-not (Get-Command gh -ErrorAction SilentlyContinue)) {
        throw 'silence install: the GitHub CLI (gh) is required: https://cli.github.com'
    }

    $tmp = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid())
    New-Item -ItemType Directory $tmp | Out-Null
    try {
        $ghArgs = @('release', 'download')
        if ($version) { $ghArgs += $version }
        $ghArgs += @('--repo', $repo, '--dir', $tmp, '--pattern', "silence_*_windows_$arch.exe", '--pattern', 'checksums.txt')
        & gh @ghArgs
        if ($LASTEXITCODE -ne 0) {
            throw "silence install: download failed; gh's message above says why, and gh must be logged in with access to $repo"
        }

        $asset = Get-ChildItem $tmp -Filter "silence_*_windows_$arch.exe" | Select-Object -First 1
        $expected = Get-Content (Join-Path $tmp 'checksums.txt') | ForEach-Object {
            $hash, $name = $_ -split '\s+', 2
            if ($name -eq $asset.Name) { $hash }
        }
        if (-not $expected) { throw "silence install: $($asset.Name) is not listed in checksums.txt" }
        if ((Get-FileHash $asset.FullName -Algorithm SHA256).Hash -ne $expected) {
            throw "silence install: checksum mismatch for $($asset.Name)"
        }

        New-Item -ItemType Directory -Force $dir | Out-Null
        $target = Join-Path $dir 'silence.exe'
        Copy-Item $asset.FullName $target -Force

        Write-Host "installed $(& $target version) to $target"

        $onPath = ($env:Path -split ';') | Where-Object { $_ -and ($_.TrimEnd('\') -eq $dir.TrimEnd('\')) }
        if (-not $onPath) {
            Write-Host "$dir is not on the PATH. To add it for your user, run this and open a new terminal:"
            Write-Host "  [Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path', 'User') + ';$dir', 'User')"
        }
    }
    finally {
        Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
    }
}
