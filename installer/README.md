# Installers

WiX v4-based MSI installer for Rhodesian Front Launcher.

## Requirements

- .NET SDK 6.0+ (for WiX MSBuild SDK)
- WiX .NET tool: `dotnet tool install --global wix`

## Building

### Manual Build
```bash
# Build binary + create MSI installer
task package:windows

# Or manually:
go build -ldflags="-s -w -X main.Version=0.2.0" -o bin/launcher.exe .
cd installer && dotnet wix build -o ../bin/RhodesianFrontLauncher-0.2.0-x64.msi -arch x64 RhodesianFrontLauncher.wxs
```

### GoReleaser (Pro Required for MSI)

WiX MSI integration requires [GoReleaser Pro](https://goreleaser.com/pro/). Add to `.goreleaser.yml`:

```yaml
msi:
  - id: rhodesian-front-launcher
    wxs: installer/RhodesianFrontLauncher.wxs
    extensions:
      - WixToolset.Util.wixext
    arch: amd64
```

## Project Structure

- `RhodesianFrontLauncher.wixproj` - MSBuild project file (SDK-based)
- `RhodesianFrontLauncher.wxs` - WiX source defining:
  - ProgramFiles64Folder install location
  - Desktop shortcut
  - Start menu folder + shortcut  
  - Registry uninstall entry

## Signing (Optional)

```bash
wix sign -s <cert.pfx> -p <password> bin/RhodesianFrontLauncher-*-x64.msi
```