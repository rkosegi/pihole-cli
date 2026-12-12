#  CLI reference

- [](#cmd-)
  - [ auth](#cmd-auth)
    - [ auth delete](#cmd-auth-delete)
    - [ auth list](#cmd-auth-list)
    - [ auth login](#cmd-auth-login)
    - [ auth logout](#cmd-auth-logout)
    - [ auth status](#cmd-auth-status)
  - [ blocking](#cmd-blocking)
    - [ blocking get](#cmd-blocking-get)
    - [ blocking set](#cmd-blocking-set)
  - [ client](#cmd-client)
    - [ client add](#cmd-client-add)
    - [ client delete](#cmd-client-delete)
    - [ client list](#cmd-client-list)
    - [ client sync](#cmd-client-sync)
  - [ config](#cmd-config)
    - [ config delete-profile](#cmd-config-delete-profile)
    - [ config set](#cmd-config-set)
    - [ config set-default-profile](#cmd-config-set-default-profile)
    - [ config view](#cmd-config-view)
  - [ domains](#cmd-domains)
    - [ domains delete](#cmd-domains-delete)
    - [ domains list](#cmd-domains-list)
    - [ domains sync](#cmd-domains-sync)
  - [ group](#cmd-group)
    - [ group delete](#cmd-group-delete)
    - [ group list](#cmd-group-list)
  - [ info](#cmd-info)
    - [ info version](#cmd-info-version)
  - [ maintenance](#cmd-maintenance)
    - [ maintenance export](#cmd-maintenance-export)
  - [ version](#cmd-version)

<a id="cmd-"></a>

##



### Options

```
  -h, --help[=true|false]   help for this command
```

### SEE ALSO

* [ auth](#cmd-auth)	 - Manage authentication
* [ blocking](#cmd-blocking)	 - DNS blocking
* [ client](#cmd-client)	 - Client management
* [ config](#cmd-config)	 - Manage or view configuration
* [ domains](#cmd-domains)	 - Domains management
* [ group](#cmd-group)	 - Group management
* [ info](#cmd-info)	 - Print info about remote instance
* [ maintenance](#cmd-maintenance)	 - Manage operations
* [ version](#cmd-version)	 - Print the version of this tool


---

<a id="cmd-auth"></a>

##  auth

Manage authentication

### Synopsis

Manage authentication.

Authentication depends on active configuration profile. Check more details with "phcli config --help"


### Options

```
  -h, --help[=true|false]   help for auth
```

### SEE ALSO

* [](#cmd-)	 -
* [ auth delete](#cmd-auth-delete)	 - Delete authenticated session by ID
* [ auth list](#cmd-auth-list)	 - List all sessions
* [ auth login](#cmd-auth-login)	 - Login to API with a token
* [ auth logout](#cmd-auth-logout)	 - Logout from API by invalidating SID
* [ auth status](#cmd-auth-status)	 -


---

<a id="cmd-auth-delete"></a>

##  auth delete

Delete authenticated session by ID

```
 auth delete [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for delete
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [ auth](#cmd-auth)	 - Manage authentication


---

<a id="cmd-auth-list"></a>

##  auth list

List all sessions

```
 auth list [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for list
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [ auth](#cmd-auth)	 - Manage authentication


---

<a id="cmd-auth-login"></a>

##  auth login

Login to API with a token

```
 auth login [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for login
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [ auth](#cmd-auth)	 - Manage authentication


---

<a id="cmd-auth-logout"></a>

##  auth logout

Logout from API by invalidating SID

### Synopsis

This command invalidates current SID by calling API.

If session is not valid, message is logged, but program exits cleanly.


```
 auth logout [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for logout
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [ auth](#cmd-auth)	 - Manage authentication


---

<a id="cmd-auth-status"></a>

##  auth status



```
 auth status [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for status
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [ auth](#cmd-auth)	 - Manage authentication


---

<a id="cmd-blocking"></a>

##  blocking

DNS blocking

### Options

```
  -h, --help[=true|false]   help for blocking
```

### SEE ALSO

* [](#cmd-)	 -
* [ blocking get](#cmd-blocking-get)	 - Get a DNS blocking status
* [ blocking set](#cmd-blocking-set)	 - Set a DNS blocking status


---

<a id="cmd-blocking-get"></a>

##  blocking get

Get a DNS blocking status

```
 blocking get [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for get
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [ blocking](#cmd-blocking)	 - DNS blocking


---

<a id="cmd-blocking-set"></a>

##  blocking set

Set a DNS blocking status

```
 blocking set [flags]
```

### Options

```
      --blocking[=true|false]   Enable blocking mode
      --config string           Path to the configuration file
  -h, --help[=true|false]       help for set
      --profile string          Name of connection profile to use
      --timer int               Remaining seconds until blocking mode is automatically changed
```

### SEE ALSO

* [ blocking](#cmd-blocking)	 - DNS blocking


---

<a id="cmd-client"></a>

##  client

Client management

### Options

```
  -h, --help[=true|false]   help for client
```

### SEE ALSO

* [](#cmd-)	 -
* [ client add](#cmd-client-add)	 - Add a client
* [ client delete](#cmd-client-delete)	 - Delete client by name
* [ client list](#cmd-client-list)	 - List all clients
* [ client sync](#cmd-client-sync)	 - Sync clients


---

<a id="cmd-client-add"></a>

##  client add

Add a client

```
 client add [flags]
```

### Options

```
      --client string       Client IP / MAC / hostname / interface. REQUIRED
      --comment string      User-provided free-text comment for this client
      --config string       Path to the configuration file
      --groups ints         Group ID. Can be specified multiple times
  -h, --help[=true|false]   help for add
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [ client](#cmd-client)	 - Client management


---

<a id="cmd-client-delete"></a>

##  client delete

Delete client by name

```
 client delete [flags]
```

### Options

```
      --client string       Client IP / MAC / hostname / interface. REQUIRED
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for delete
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [ client](#cmd-client)	 - Client management


---

<a id="cmd-client-list"></a>

##  client list

List all clients

```
 client list [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for list
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [ client](#cmd-client)	 - Client management


---

<a id="cmd-client-sync"></a>

##  client sync

Sync clients

### Synopsis

Sync clients between 2 instances.

```
 client sync [flags]
```

### Options

```
      --config string          Path to the configuration file
      --delete[=true|false]    Delete clients not present in source instance
      --dry-run[=true|false]   Don't actually do anything, only print what would happen
  -h, --help[=true|false]      help for sync
      --profile string         Name of connection profile to use
      --to-profile string      Other connection profile to sync clients to. REQUIRED
```

### SEE ALSO

* [ client](#cmd-client)	 - Client management


---

<a id="cmd-config"></a>

##  config

Manage or view configuration

### Synopsis

Manage or view configuration.

Configuration is searched in following locations, in exactly this order:

   1. first, user-supplied location is used, if provided via flag --config <filename.yaml>

   2. then, value of environment variable "PIHOLE_CFG" is checked and if non-empty, it is used.

   3. next, search is delegated to XDG mechanism as described in https://wiki.archlinux.org/title/XDG_user_directories,
      with subdirectory "phcli" and filename "config.yaml"

   4. lastly, if none of mechanism above produces anything useful, file "config.yaml" in current directory is assumed


### Options

```
  -h, --help[=true|false]   help for config
```

### SEE ALSO

* [](#cmd-)	 -
* [ config delete-profile](#cmd-config-delete-profile)	 - Delete a profile
* [ config set](#cmd-config-set)	 - set profile attributes
* [ config set-default-profile](#cmd-config-set-default-profile)	 - Sets the default profile name
* [ config view](#cmd-config-view)	 - View full configuration


---

<a id="cmd-config-delete-profile"></a>

##  config delete-profile

Delete a profile

### Synopsis

Delete a profile from a configuration file.
Notes:

  - ℹ️  If profile does not exist, this operation is no-op, no error is reported and program exits cleanly.

  - ⚠️  If configuration file can't be opened or updated, error is reported and program exists with non-zero code.


```
 config delete-profile [flags]
```

### Examples

```

This deletes profile from a configuration file at default location.

  🔹 phcli config delete-profile some-profile

This deletes profile from a configuration file explicitly mentioned as an argument.

  🔹 phcli config delete-profile some-profile --config /path/to/config.yaml

This deletes profile from a configuration file whose location is stored in environment variable PIHOLE_CFG.

  🔹PIHOLE_CFG=other.yaml phcli config delete-profile some-profile

```

### Options

```
      --config string       Path to the configuration file (default "config.yaml")
  -h, --help[=true|false]   help for delete-profile
```

### SEE ALSO

* [ config](#cmd-config)	 - Manage or view configuration


---

<a id="cmd-config-set"></a>

##  config set

set profile attributes

### Synopsis

Update profile attributes

Following attributes can be set using this command:

  🔹 url - API endpoint URL

  🔹 ca-file - CA file path, content will be read from given file and saved
     as a string into configuration file.

  🔹 token - API endpoint Token. Can contain Go template, which will be rendered
     during 'login' operation.

Notes:

  - ℹ️  If specified profile does not exist, it will be created.

  - ⚠️  If CA file can't be read, error is reported and program exists with non-zero code.

  - ⚠️  If configuration file can't be opened or updated, error is reported and program exists with non-zero code.


```
 config set [flags]
```

### Examples

```

Update API token in default profile.

  🔹 phci config set --token Abcdefgh1234345346365312blahblah

Update URL and CA certificate in profile 'other'.

  🔹 phci config set --profile other --url https://pihole.local:8443/api --ca-file myCA.pem

```

### Options

```
      --ca-file string      CA file
      --config string       Path to the config file
  -h, --help[=true|false]   help for set
      --profile string      Name of the profile to update
      --token string        API token
      --url string          API endpoint URL
```

### SEE ALSO

* [ config](#cmd-config)	 - Manage or view configuration


---

<a id="cmd-config-set-default-profile"></a>

##  config set-default-profile

Sets the default profile name

```
 config set-default-profile [flags]
```

### Options

```
      --config string       Path to the config file
  -h, --help[=true|false]   help for set-default-profile
```

### SEE ALSO

* [ config](#cmd-config)	 - Manage or view configuration


---

<a id="cmd-config-view"></a>

##  config view

View full configuration

```
 config view [flags]
```

### Options

```
      --config string       Path to the config file
  -h, --help[=true|false]   help for view
```

### SEE ALSO

* [ config](#cmd-config)	 - Manage or view configuration


---

<a id="cmd-domains"></a>

##  domains

Domains management

### Options

```
  -h, --help[=true|false]   help for domains
```

### SEE ALSO

* [](#cmd-)	 -
* [ domains delete](#cmd-domains-delete)	 - Delete a domain
* [ domains list](#cmd-domains-list)	 - List domains
* [ domains sync](#cmd-domains-sync)	 - Sync domains


---

<a id="cmd-domains-delete"></a>

##  domains delete

Delete a domain

### Synopsis

Delete existing domain from instance.
Notes:

  - ⚠️ Caller must supply domain name, domain kind and domain type.

  - ℹ️ Successful removal of specified domain is determined by status code 204 from instance.

  - ℹ️ If specified domain is not defined on instance, program exists cleanly
     instead of reporting error. Any other status code is considered as error.


```
 domains delete [flags]
```

### Examples

```

# Delete a domain of type "deny", kind "exact" with name "acme.tld"

phcli domains delete --type deny --kind exact --domain acme.tld

```

### Options

```
      --config string       Path to the configuration file
      --domain string       Name of domain to remove. REQUIRED
  -h, --help[=true|false]   help for delete
      --kind string         Kind of domain.REQUIRED
      --profile string      Name of connection profile to use
      --type string         Type of domain.REQUIRED
```

### SEE ALSO

* [ domains](#cmd-domains)	 - Domains management


---

<a id="cmd-domains-list"></a>

##  domains list

List domains

```
 domains list [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for list
      --kind string         Kind of domain.
      --profile string      Name of connection profile to use
      --type string         Type of domain.
```

### SEE ALSO

* [ domains](#cmd-domains)	 - Domains management


---

<a id="cmd-domains-sync"></a>

##  domains sync

Sync domains

### Synopsis

Sync domains between 2 instances.

Notes:

  - ⚠️  Synchronisation of groups is not supported yet.
  - ℹ️  If --type is omitted, all domain types are considered.
  - ℹ️  If --kind is omitted, all domain kinds are considered.


```
 domains sync [flags]
```

### Examples

```

# Copy all domains of any type and any kind from actual profile profile
       with name "another-pihole"
phcli domains sync --to-profile another-pihole


# Copy all domains of type "deny" and kind "exact" from actual profile profile
       with name "another-pihole".

phcli domains sync --to-profile another-pihole --type deny --kind exact


# Copy all domains of any type and any kind from actual profile profile
       with name "another-pihole". Domains that are not present in actual profile are deleted.

phcli domains sync --to-profile another-pihole --delete

```

### Options

```
      --config string          Path to the configuration file
      --delete[=true|false]    Delete domains not present in source instance
      --dry-run[=true|false]   Don't actually do anything, only print what would happen
  -h, --help[=true|false]      help for sync
      --kind string            Kind of domain.
      --profile string         Name of connection profile to use
      --to-profile string      Other connection profile to sync domain into. REQUIRED
      --type string            Type of domain.
```

### SEE ALSO

* [ domains](#cmd-domains)	 - Domains management


---

<a id="cmd-group"></a>

##  group

Group management

### Options

```
  -h, --help[=true|false]   help for group
```

### SEE ALSO

* [](#cmd-)	 -
* [ group delete](#cmd-group-delete)	 - Delete group
* [ group list](#cmd-group-list)	 - List all groups


---

<a id="cmd-group-delete"></a>

##  group delete

Delete group

### Synopsis

Delete existing group from instance.

Notes

  - ℹ️ Successful removal of specified group is determined by status code 204 from instance.

  - ℹ️ If specified group is not defined on instance, program exists cleanly
       instead of reporting error. Any other status code is considered as error.


```
 group delete [flags]
```

### Examples

```
phcli groups delete --group my-group-1
```

### Options

```
      --config string       Path to the configuration file
      --group string        Name of group to remove. REQUIRED
  -h, --help[=true|false]   help for delete
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [ group](#cmd-group)	 - Group management


---

<a id="cmd-group-list"></a>

##  group list

List all groups

```
 group list [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for list
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [ group](#cmd-group)	 - Group management


---

<a id="cmd-info"></a>

##  info

Print info about remote instance

### Options

```
  -h, --help[=true|false]   help for info
```

### SEE ALSO

* [](#cmd-)	 -
* [ info version](#cmd-info-version)	 - Print the version of this tool


---

<a id="cmd-info-version"></a>

##  info version

Print the version of this tool

```
 info version [flags]
```

### Options

```
  -h, --help[=true|false]   help for version
```

### SEE ALSO

* [ info](#cmd-info)	 - Print info about remote instance


---

<a id="cmd-maintenance"></a>

##  maintenance

Manage operations

### Options

```
  -h, --help[=true|false]   help for maintenance
```

### SEE ALSO

* [](#cmd-)	 -
* [ maintenance export](#cmd-maintenance-export)	 - Export objects


---

<a id="cmd-maintenance-export"></a>

##  maintenance export

Export objects

### Synopsis

Export specified objects from running instance into local file.
User can specify which objects to export.

Those might include following:

	- client - can be enabled with --clients
	- domain - can be enabled with --domains
	- group - can be enabled with --groups

Objects types are not included by default, each of them must be explicitly mentioned or
all object types can be enabled at once using --all flag.


```
 maintenance export [flags]
```

### Examples

```

# Export all objects
phcli maintenance export --all

# Export only groups
phcli maintenance export --groups

```

### Options

```
      --all[=true|false]       Include all object types in export
      --clients[=true|false]   Include clients in export
      --config string          Path to the configuration file
      --domains[=true|false]   Include domains in export
      --dry-run[=true|false]   Don't actually do anything, only print what would happen
      --file string            Path to the target file, where export will be written into (default "export.yaml")
      --groups[=true|false]    Include groups in export
  -h, --help[=true|false]      help for export
      --profile string         Name of connection profile to use
```

### SEE ALSO

* [ maintenance](#cmd-maintenance)	 - Manage operations


---

<a id="cmd-version"></a>

##  version

Print the version of this tool

```
 version [flags]
```

### Options

```
  -h, --help[=true|false]   help for version
```

### SEE ALSO

* [](#cmd-)	 -


---
