# iBroadcast for cliamp

Install this standalone WebAssembly provider with a cliamp build that supports external Wasm providers. The repository includes `ibroadcast.wasm`.

You install plugins at your own risk. Review the source and permissions before you approve a plugin.

```sh
cliamp plugins install cliamp/provider-ibroadcast
cliamp setup ibroadcast
cliamp --provider ibroadcast
```

Create a device-code application in your iBroadcast developer settings. Supply `client_id` and, if needed, `client_secret`. Use `128`, `192`, `256`, `320` or `original` for `bitrate`. Select the provider and press Enter to sign in.

## Configuration

Open `cliamp setup` and select **iBroadcast** under **Provider Plugins**. Press `Ctrl+S` to save. Press `p` to open the provider or `d` to make it your startup source.

Use `[plugins.ibroadcast]` in `config.toml` for ordinary settings. `cliamp setup ibroadcast` puts secret values in the plugin credential store. Restart cliamp after setup.

| Key | Storage |
|---|---|
| `client_id` | Plugin config |
| `client_secret` | Credential store |
| `bitrate` | Plugin config |

The module requests these permissions: `provider`, `http`, `credentials`, `browser`. Inspect `plugin.json` for all features.

## Build and test

Use Go 1.26.11 and the cliamp CLI. `plugin.json` declares settings and permissions. The build embeds `setup.json` with the form hints and rules. The SDK and service code are in this repository. The build does not need a cliamp checkout.

```sh
make check
cliamp plugins install ./ibroadcast.wasm
```

The unit tests use local fixtures and no personal account. To update an installation from GitHub, run `cliamp plugins update ibroadcast`.

## License

The source derives from the cliamp provider. See [LICENSE](LICENSE).
