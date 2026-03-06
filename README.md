# oon-terraforming

Export your existing OnlineOrNot resources as Terraform configuration.

Similar to [cf-terraforming](https://github.com/cloudflare/cf-terraforming) for Cloudflare, this tool helps you adopt Terraform by exporting your existing OnlineOrNot configuration.

## Installation

### Homebrew (macOS/Linux)

```bash
brew install onlineornot/tap/oon-terraforming
```

### Go Install

```bash
go install github.com/onlineornot/oon-terraforming/cmd/oon-terraforming@latest
```

### From Releases

Download the appropriate binary from the [releases page](https://github.com/onlineornot/oon-terraforming/releases).

## Authentication

Set your API key using any of these methods (in order of precedence):

1. **Flag**: `--api-key` or `-k`
2. **Environment variable**: `ONLINEORNOT_API_KEY`
3. **Config file**: `~/.oon-terraforming.yaml`

```yaml
# ~/.oon-terraforming.yaml
api-key: your-api-key-here
```

## Usage

### Generate Terraform Configuration

Export all resources:

```bash
oon-terraforming generate
```

Export specific resource types:

```bash
oon-terraforming generate --resource-type onlineornot_check
oon-terraforming generate --resource-type onlineornot_check,onlineornot_heartbeat
```

Write to a file:

```bash
oon-terraforming generate --output ./terraform/
```

### Generate Import Commands

For Terraform < 1.5 (shell script):

```bash
oon-terraforming import > imports.sh
bash imports.sh
```

For Terraform >= 1.5 (import blocks):

```bash
oon-terraforming import --modern-import-block >> imports.tf
terraform plan -generate-config-out=generated.tf
```

## Supported Resource Types

- `onlineornot_check` - Uptime checks
- `onlineornot_heartbeat` - Heartbeat checks
- `onlineornot_status_page` - Status pages
- `onlineornot_status_page_component` - Status page components
- `onlineornot_status_page_component_group` - Status page component groups
- `onlineornot_maintenance_window` - Maintenance windows
- `onlineornot_webhook` - Webhooks

## Example Workflow

1. Generate Terraform configuration from your existing OnlineOrNot setup:

```bash
export ONLINEORNOT_API_KEY=your-api-key
oon-terraforming generate --output ./terraform/
```

2. Generate import blocks:

```bash
oon-terraforming import --modern-import-block > ./terraform/imports.tf
```

3. Initialize Terraform:

```bash
cd terraform
terraform init
```

4. Import existing resources:

```bash
terraform plan
terraform apply
```

## Flags

```
Global Flags:
  -k, --api-key string   OnlineOrNot API key
  -c, --config string    Path to config file (default "~/.oon-terraforming.yaml")
  -t, --token string     OnlineOrNot API token (alias for --api-key)
  -v, --verbose          Specify verbose output (same as setting log level to debug)

Generate Flags:
  -o, --output string          Output directory (default: stdout)
      --resource-type string   Comma delimited list of resource(s) to generate

Import Flags:
      --modern-import-block    Generate HCL import blocks (Terraform 1.5+) instead of CLI commands
      --resource-type string   Comma delimited list of resource(s) to import
```

## License

MPL-2.0
