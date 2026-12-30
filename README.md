# Pi-hole CLI

_🚧 work is still in progress_

This is CLI tool for [Pi-hole](https://github.com/pi-hole/pi-hole).
When compared to vanilla `pihole` CLI, this one is supposed to be run remotely.
It uses REST API to interact with Pi-hole instance. Also, it was designed to work with multiple instances at once, i.e. to synchronize content between instances etc.

See generated CLI documentation [here](https://rkosegi.github.io/pihole-cli/docs/CLI)

### Implementation status

✅ - command is fully implemented

⛔ - planned, but not implemented yet

🚧 - in progress, partially working

 - `auth` Authentication
   - ✅ `status` get current status of session
   - ✅ `list` list all sessions
   - ✅ `login` create new session using configured token
   - ✅ `logout` logout/destroy current session
   - ✅ `delete` logout/destroy specific session


 - `blocking` DNS blocking
   - ✅ `get`   Get a DNS blocking status
   - ✅ `get`   Set a DNS blocking status


 - `client` Client management
   - ✅ `add` add new client
   - ✅ `delete` delete existing client
   - ✅ `list` list all clients
   - ✅ `sync` synchronize clients between instances


 - `config` CLI configuration
   - ✅ `view` display current configuration
   - ✅ `set` set profile attribute(s)
   - ✅ `delete` delete profile
   - ✅ `set-default-profile` set default profile name


 - `domain` Domain management
   - ✅ `add` - add new domain
   - 🚧 `list` list all domains
      - filter is not implemented yet
   - 🚧 `sync` synchronize domains between instances
     - `--type` and `--kind` filters are not applied yet
   - ✅ `delete` delete existing domain


 - `group` - Group management
   - ✅ `list` list all groups
   - ✅ `add` - add new group
   - ✅ `delete` - delete group
   - ✅ `sync` - synchronize groups between instances


 - `info` Information about instance
   - ✅ `version` instance's components version


 - `lists` - Lists management
   - ⛔ `add` add new list
   - ⛔ `delete` delete existing list
   - ⛔ `list` list all configured lists
   - ⛔ `sync` - synchronize lists between instances
   - ⛔ `search` - search domain in lists


 - `maintenance` - Maintenance operations
   - ✅ `export` export object from instance to file
   - ✅ `import` import objects from file into instance
   - ✅ `clear` clear (delete) objects from instance


 - `raw` - Send arbitrary request to instance
   - ✅ GET/POST/PUT/DELETE


 - `version`
   - ✅ shows client version

### Configuration

example of configuration file with 2 profiles:

```yaml
profiles:
  instance-1:
    url: https://my-instance-1:8443/api/
    token: m+abcdefghijkl+/2J/12345678/XXXYYYZZ=
    ca: |
      -----BEGIN CERTIFICATE-----
      MIIFajCCA1KgAwIBAgIGGswX14sFMA0GCSqGSIb3DQEBCwUAMFQxCzAJBgNVBAYT
      AlNLMREwDwYDVQQHEwhQaWVzdGFueTEUMBIGA1UEChMLRXp6SG9sZS5ORVQxHDAa
      ....
      -----END CERTIFICATE-----
  instance-2:
    url: https://my-instance-2:8443/api/
    token: m+xyzstuvefhg12+/2J/12345678/XXXYYYZZ=
    ca: |
      -----BEGIN CERTIFICATE-----
      MIIFajCCA1KgAwIBAgIGGswX14sFMA0GCSqGSIb3DQEBCwUAMFQxCzAJBgNVBAYT
      AlNLMREwDwYDVQQHEwhQaWVzdGFueTEUMBIGA1UEChMLRXp6SG9sZS5ORVQxHDAa
      ....
      -----END CERTIFICATE-----
default_profile: instance-1
```

There is JSON schema for configuration format [here](schemas/config.v1.json)

#### Switch active profile

To switch active profile to `instance-2`, use `phcli config set-default-profile instance-2`.

#### Define new profile

Just use `phcli config set ...`:

```shell
phcli config set \
  --token "m+xyzstuvefhg12+/2J/12345678/XXXYYYZZ=" \
  --url http://my-instance-3:8443/api \
  --ca-file myca.pem \
  --profile instance-3
```

#### Delete profile

To remove i.e. profile `instance-1`, use `phcli config delete-profile instance-1`

> [!TIP]
> You can use [pkitool](https://github.com/rkosegi/pkitool) for quick generation of TLS certificates.
>
> Remember, only root CA is necessary for this tool. Any intermediary CAs, must be served by instance.


### Maintenance

#### Take backup (export)

You can use `phcli maintenance export ...` to take backup of instance into YAML file.


#### Restore (import)

To restore objects from file, use `phcli maintenance import ...`.

Objects that don't exist on instance are created, existing objects are left intact.
Use `--replace` to replace existing objects with content of the file.
Groups are imported first, references to them from clients and domains are resolved by group name,
so file can be imported into different instance than it was exported from.

#### Reset (clear)

To clear multiple objects at once, you can do `phcli maintenance clear ...`.

Object types to delete must be selected explicitly (`--clients`, `--domains`, `--groups` or `--all`).
Built-in "Default" group is never deleted. Use `--dry-run` to see what would be deleted.
