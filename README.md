# wikid

Daemon powering our local wiki.

## Usage

Configuration:
```toml
domain = "example.org"  # domain used
address = ":8000"  # address to listen to
content = "/var/www/wiki"  # path to the public static content

client_id = ""  # your oauth2 client id
client_secret = ""  # your oauth2 client secret
issuer_url = ""  # the issuer
```

CLI usage:
```
Usage of wikid:
  -config string
        path to the config (default "/etc/wikid.toml")
  -v    increase verbosity
```
