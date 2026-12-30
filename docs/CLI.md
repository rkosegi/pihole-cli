# phcli CLI reference

- [phcli](#cmd-phcli)
  - [phcli auth](#cmd-phcli-auth)
    - [phcli auth delete](#cmd-phcli-auth-delete)
    - [phcli auth list](#cmd-phcli-auth-list)
    - [phcli auth login](#cmd-phcli-auth-login)
    - [phcli auth logout](#cmd-phcli-auth-logout)
    - [phcli auth status](#cmd-phcli-auth-status)
  - [phcli blocking](#cmd-phcli-blocking)
    - [phcli blocking get](#cmd-phcli-blocking-get)
    - [phcli blocking set](#cmd-phcli-blocking-set)
  - [phcli client](#cmd-phcli-client)
    - [phcli client add](#cmd-phcli-client-add)
    - [phcli client delete](#cmd-phcli-client-delete)
    - [phcli client list](#cmd-phcli-client-list)
    - [phcli client sync](#cmd-phcli-client-sync)
  - [phcli config](#cmd-phcli-config)
    - [phcli config delete-profile](#cmd-phcli-config-delete-profile)
    - [phcli config set](#cmd-phcli-config-set)
    - [phcli config set-default-profile](#cmd-phcli-config-set-default-profile)
    - [phcli config view](#cmd-phcli-config-view)
  - [phcli domain](#cmd-phcli-domain)
    - [phcli domain add](#cmd-phcli-domain-add)
    - [phcli domain delete](#cmd-phcli-domain-delete)
    - [phcli domain list](#cmd-phcli-domain-list)
    - [phcli domain sync](#cmd-phcli-domain-sync)
  - [phcli group](#cmd-phcli-group)
    - [phcli group add](#cmd-phcli-group-add)
    - [phcli group delete](#cmd-phcli-group-delete)
    - [phcli group list](#cmd-phcli-group-list)
    - [phcli group sync](#cmd-phcli-group-sync)
  - [phcli info](#cmd-phcli-info)
    - [phcli info version](#cmd-phcli-info-version)
  - [phcli maintenance](#cmd-phcli-maintenance)
    - [phcli maintenance clear](#cmd-phcli-maintenance-clear)
    - [phcli maintenance export](#cmd-phcli-maintenance-export)
    - [phcli maintenance import](#cmd-phcli-maintenance-import)
  - [phcli raw](#cmd-phcli-raw)
  - [phcli version](#cmd-phcli-version)

<a id="cmd-phcli"></a>

## phcli

Manage Pi-hole instance from command line

### Options

```
  -h, --help[=true|false]   help for phcli
```

### SEE ALSO

* [phcli auth](#cmd-phcli-auth)	 - Manage authentication
* [phcli blocking](#cmd-phcli-blocking)	 - DNS blocking
* [phcli client](#cmd-phcli-client)	 - Client management
* [phcli config](#cmd-phcli-config)	 - Manage or view configuration
* [phcli domain](#cmd-phcli-domain)	 - Domains management
* [phcli group](#cmd-phcli-group)	 - Group management
* [phcli info](#cmd-phcli-info)	 - Print info about remote instance
* [phcli maintenance](#cmd-phcli-maintenance)	 - Manage operations
* [phcli raw](#cmd-phcli-raw)	 - Send raw request to API
* [phcli version](#cmd-phcli-version)	 - Print the version of this tool


---

<a id="cmd-phcli-auth"></a>

## phcli auth

Manage authentication

### Synopsis

Manage authentication.

Authentication depends on active configuration profile. Check more details with "phcli config --help"


### Options

```
  -h, --help[=true|false]   help for auth
```

### SEE ALSO

* [phcli](#cmd-phcli)	 - Manage Pi-hole instance from command line
* [phcli auth delete](#cmd-phcli-auth-delete)	 - Delete authenticated session by ID
* [phcli auth list](#cmd-phcli-auth-list)	 - List all sessions
* [phcli auth login](#cmd-phcli-auth-login)	 - Login to API with a token
* [phcli auth logout](#cmd-phcli-auth-logout)	 - Logout from API by invalidating SID
* [phcli auth status](#cmd-phcli-auth-status)	 -


---

<a id="cmd-phcli-auth-delete"></a>

## phcli auth delete

Delete authenticated session by ID

```
phcli auth delete [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for delete
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [phcli auth](#cmd-phcli-auth)	 - Manage authentication


---

<a id="cmd-phcli-auth-list"></a>

## phcli auth list

List all sessions

```
phcli auth list [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for list
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [phcli auth](#cmd-phcli-auth)	 - Manage authentication


---

<a id="cmd-phcli-auth-login"></a>

## phcli auth login

Login to API with a token

```
phcli auth login [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for login
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [phcli auth](#cmd-phcli-auth)	 - Manage authentication


---

<a id="cmd-phcli-auth-logout"></a>

## phcli auth logout

Logout from API by invalidating SID

### Synopsis

This command invalidates current SID by calling API.

If session is not valid, message is logged, but program exits cleanly.


```
phcli auth logout [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for logout
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [phcli auth](#cmd-phcli-auth)	 - Manage authentication


---

<a id="cmd-phcli-auth-status"></a>

## phcli auth status



```
phcli auth status [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for status
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [phcli auth](#cmd-phcli-auth)	 - Manage authentication


---

<a id="cmd-phcli-blocking"></a>

## phcli blocking

DNS blocking

### Options

```
  -h, --help[=true|false]   help for blocking
```

### SEE ALSO

* [phcli](#cmd-phcli)	 - Manage Pi-hole instance from command line
* [phcli blocking get](#cmd-phcli-blocking-get)	 - Get a DNS blocking status
* [phcli blocking set](#cmd-phcli-blocking-set)	 - Set a DNS blocking status


---

<a id="cmd-phcli-blocking-get"></a>

## phcli blocking get

Get a DNS blocking status

```
phcli blocking get [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for get
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [phcli blocking](#cmd-phcli-blocking)	 - DNS blocking


---

<a id="cmd-phcli-blocking-set"></a>

## phcli blocking set

Set a DNS blocking status

```
phcli blocking set [flags]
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

* [phcli blocking](#cmd-phcli-blocking)	 - DNS blocking


---

<a id="cmd-phcli-client"></a>

## phcli client

Client management

### Options

```
  -h, --help[=true|false]   help for client
```

### SEE ALSO

* [phcli](#cmd-phcli)	 - Manage Pi-hole instance from command line
* [phcli client add](#cmd-phcli-client-add)	 - Add a client
* [phcli client delete](#cmd-phcli-client-delete)	 - Delete client by name
* [phcli client list](#cmd-phcli-client-list)	 - List all clients
* [phcli client sync](#cmd-phcli-client-sync)	 - Sync clients


---

<a id="cmd-phcli-client-add"></a>

## phcli client add

Add a client

```
phcli client add [flags]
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

* [phcli client](#cmd-phcli-client)	 - Client management


---

<a id="cmd-phcli-client-delete"></a>

## phcli client delete

Delete client by name

```
phcli client delete [flags]
```

### Options

```
      --client string       Client IP / MAC / hostname / interface. REQUIRED
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for delete
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [phcli client](#cmd-phcli-client)	 - Client management


---

<a id="cmd-phcli-client-list"></a>

## phcli client list

List all clients

```
phcli client list [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for list
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [phcli client](#cmd-phcli-client)	 - Client management


---

<a id="cmd-phcli-client-sync"></a>

## phcli client sync

Sync clients

### Synopsis

Sync clients between 2 instances.

Notes:

  - ℹ️  Group membership is synchronized as well. Since group IDs are instance-specific,
       groups are matched by name. All referenced groups must exist on target instance,
       use "phcli group sync" to synchronize them first.


```
phcli client sync [flags]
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

* [phcli client](#cmd-phcli-client)	 - Client management


---

<a id="cmd-phcli-config"></a>

## phcli config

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

* [phcli](#cmd-phcli)	 - Manage Pi-hole instance from command line
* [phcli config delete-profile](#cmd-phcli-config-delete-profile)	 - Delete a profile
* [phcli config set](#cmd-phcli-config-set)	 - set profile attributes
* [phcli config set-default-profile](#cmd-phcli-config-set-default-profile)	 - Sets the default profile name
* [phcli config view](#cmd-phcli-config-view)	 - View full configuration


---

<a id="cmd-phcli-config-delete-profile"></a>

## phcli config delete-profile

Delete a profile

### Synopsis

Delete a profile from a configuration file.
Notes:

  - ℹ️  If profile does not exist, this operation is no-op, no error is reported and program exits cleanly.

  - ⚠️  If configuration file can't be opened or updated, error is reported and program exists with non-zero code.


```
phcli config delete-profile [flags]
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

* [phcli config](#cmd-phcli-config)	 - Manage or view configuration


---

<a id="cmd-phcli-config-set"></a>

## phcli config set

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
phcli config set [flags]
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

* [phcli config](#cmd-phcli-config)	 - Manage or view configuration


---

<a id="cmd-phcli-config-set-default-profile"></a>

## phcli config set-default-profile

Sets the default profile name

```
phcli config set-default-profile [flags]
```

### Options

```
      --config string       Path to the config file
  -h, --help[=true|false]   help for set-default-profile
```

### SEE ALSO

* [phcli config](#cmd-phcli-config)	 - Manage or view configuration


---

<a id="cmd-phcli-config-view"></a>

## phcli config view

View full configuration

```
phcli config view [flags]
```

### Options

```
      --config string       Path to the config file
  -h, --help[=true|false]   help for view
```

### SEE ALSO

* [phcli config](#cmd-phcli-config)	 - Manage or view configuration


---

<a id="cmd-phcli-domain"></a>

## phcli domain

Domains management

### Options

```
  -h, --help[=true|false]   help for domain
```

### SEE ALSO

* [phcli](#cmd-phcli)	 - Manage Pi-hole instance from command line
* [phcli domain add](#cmd-phcli-domain-add)	 - Add new domain
* [phcli domain delete](#cmd-phcli-domain-delete)	 - Delete a domain
* [phcli domain list](#cmd-phcli-domain-list)	 - List domains
* [phcli domain sync](#cmd-phcli-domain-sync)	 - Sync domains


---

<a id="cmd-phcli-domain-add"></a>

## phcli domain add

Add new domain

```
phcli domain add [flags]
```

### Options

```
      --comment string         Comment to put on the domain
      --config string          Path to the configuration file
      --domain string          Name of domain to create. REQUIRED
      --enabled[=true|false]   Whether to mark the domain as enabled (default true)
      --group-id ints          Group ID to assign new domain to
  -h, --help[=true|false]      help for add
      --kind string            Kind of domain.REQUIRED
      --profile string         Name of connection profile to use
      --type string            Type of domain.REQUIRED
```

### SEE ALSO

* [phcli domain](#cmd-phcli-domain)	 - Domains management


---

<a id="cmd-phcli-domain-delete"></a>

## phcli domain delete

Delete a domain

### Synopsis

Delete existing domain from instance.
Notes:

  - ⚠️ Caller must supply domain name, domain kind and domain type.

  - ℹ️ Successful removal of specified domain is determined by status code 204 from instance.

  - ℹ️ If specified domain is not defined on instance, program exists cleanly
     instead of reporting error. Any other status code is considered as error.


```
phcli domain delete [flags]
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

* [phcli domain](#cmd-phcli-domain)	 - Domains management


---

<a id="cmd-phcli-domain-list"></a>

## phcli domain list

List domains

```
phcli domain list [flags]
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

* [phcli domain](#cmd-phcli-domain)	 - Domains management


---

<a id="cmd-phcli-domain-sync"></a>

## phcli domain sync

Sync domains

### Synopsis

Sync domains between 2 instances.

Notes:

  - ℹ️  Group membership is synchronized as well. Since group IDs are instance-specific,
       groups are matched by name. All referenced groups must exist on target instance,
       use "phcli group sync" to synchronize them first.
  - ℹ️  If --type is omitted, all domain types are considered.
  - ℹ️  If --kind is omitted, all domain kinds are considered.


```
phcli domain sync [flags]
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

* [phcli domain](#cmd-phcli-domain)	 - Domains management


---

<a id="cmd-phcli-group"></a>

## phcli group

Group management

### Options

```
  -h, --help[=true|false]   help for group
```

### SEE ALSO

* [phcli](#cmd-phcli)	 - Manage Pi-hole instance from command line
* [phcli group add](#cmd-phcli-group-add)	 - Add new group
* [phcli group delete](#cmd-phcli-group-delete)	 - Delete group
* [phcli group list](#cmd-phcli-group-list)	 - List all groups
* [phcli group sync](#cmd-phcli-group-sync)	 - Sync groups


---

<a id="cmd-phcli-group-add"></a>

## phcli group add

Add new group

```
phcli group add [flags]
```

### Options

```
      --config string       Path to the configuration file
      --group string        Name of group to create. REQUIRED
  -h, --help[=true|false]   help for add
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [phcli group](#cmd-phcli-group)	 - Group management


---

<a id="cmd-phcli-group-delete"></a>

## phcli group delete

Delete group

### Synopsis

Delete existing group from instance.

Notes

  - ℹ️ Successful removal of specified group is determined by status code 204 from instance.

  - ℹ️ If specified group is not defined on instance, program exists cleanly
       instead of reporting error. Any other status code is considered as error.


```
phcli group delete [flags]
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

* [phcli group](#cmd-phcli-group)	 - Group management


---

<a id="cmd-phcli-group-list"></a>

## phcli group list

List all groups

```
phcli group list [flags]
```

### Options

```
      --config string       Path to the configuration file
  -h, --help[=true|false]   help for list
      --profile string      Name of connection profile to use
```

### SEE ALSO

* [phcli group](#cmd-phcli-group)	 - Group management


---

<a id="cmd-phcli-group-sync"></a>

## phcli group sync

Sync groups

### Synopsis

Sync groups between 2 instances.

Groups are matched by name. Group is considered changed when its comment or enabled flag differs.

Notes:

  - ℹ️  Group IDs are assigned by each instance independently, so they may differ between instances.
  - ℹ️  Built-in "Default" group (ID 0) is never deleted.
  - ⚠️  Deleting group on target instance also removes it from all clients, domains and lists there.


```
phcli group sync [flags]
```

### Examples

```

# Copy all groups from actual profile into profile with name "another-pihole"
phcli groups sync --to-profile another-pihole

# Same as above, but also delete groups that are not present in actual profile
phcli groups sync --to-profile another-pihole --delete

# Only show what would be done
phcli groups sync --to-profile another-pihole --delete --dry-run

```

### Options

```
      --config string          Path to the configuration file
      --delete[=true|false]    Delete groups not present in source instance
      --dry-run[=true|false]   Don't actually do anything, only print what would happen
  -h, --help[=true|false]      help for sync
      --profile string         Name of connection profile to use
      --to-profile string      Other connection profile to sync groups into. REQUIRED
```

### SEE ALSO

* [phcli group](#cmd-phcli-group)	 - Group management


---

<a id="cmd-phcli-info"></a>

## phcli info

Print info about remote instance

### Options

```
  -h, --help[=true|false]   help for info
```

### SEE ALSO

* [phcli](#cmd-phcli)	 - Manage Pi-hole instance from command line
* [phcli info version](#cmd-phcli-info-version)	 - Print the version of remote instance


---

<a id="cmd-phcli-info-version"></a>

## phcli info version

Print the version of remote instance

```
phcli info version [flags]
```

### Options

```
  -h, --help[=true|false]   help for version
```

### SEE ALSO

* [phcli info](#cmd-phcli-info)	 - Print info about remote instance


---

<a id="cmd-phcli-maintenance"></a>

## phcli maintenance

Manage operations

### Options

```
  -h, --help[=true|false]   help for maintenance
```

### SEE ALSO

* [phcli](#cmd-phcli)	 - Manage Pi-hole instance from command line
* [phcli maintenance clear](#cmd-phcli-maintenance-clear)	 - Delete all objects
* [phcli maintenance export](#cmd-phcli-maintenance-export)	 - Export objects
* [phcli maintenance import](#cmd-phcli-maintenance-import)	 - Import objects


---

<a id="cmd-phcli-maintenance-clear"></a>

## phcli maintenance clear

Delete all objects

### Synopsis

Delete all objects of specified types from running instance.

Those might include following:

	- client - can be enabled with --clients
	- domain - can be enabled with --domains
	- group - can be enabled with --groups

Objects types are not included by default, each of them must be explicitly mentioned or
all object types can be enabled at once using --all flag.

Notes:

  - ⚠️  This operation can't be undone, consider taking backup first using "phcli maintenance export --all".
  - ℹ️  Built-in "Default" group (ID 0) is never deleted.
  - ℹ️  Groups are deleted last, after clients and domains.
  - ℹ️  Object that is already gone (status code 404) is not considered as error.


```
phcli maintenance clear [flags]
```

### Examples

```

# Show what would be deleted, without doing any change
phcli maintenance clear --all --dry-run

# Delete all clients, domains and groups (except for "Default")
phcli maintenance clear --all

# Delete only domains
phcli maintenance clear --domains

```

### Options

```
      --all[=true|false]       Delete objects of all types
      --clients[=true|false]   Delete all clients
      --config string          Path to the configuration file
      --domains[=true|false]   Delete all domains
      --dry-run[=true|false]   Don't actually do anything, only print what would happen
      --groups[=true|false]    Delete all groups, except for default one
  -h, --help[=true|false]      help for clear
      --profile string         Name of connection profile to use
```

### SEE ALSO

* [phcli maintenance](#cmd-phcli-maintenance)	 - Manage operations


---

<a id="cmd-phcli-maintenance-export"></a>

## phcli maintenance export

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
phcli maintenance export [flags]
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

* [phcli maintenance](#cmd-phcli-maintenance)	 - Manage operations


---

<a id="cmd-phcli-maintenance-import"></a>

## phcli maintenance import

Import objects

### Synopsis

Import objects from local file (created by "export" command) into running instance.

By default, all object types present in file are imported. User can limit import to
specific object types using --clients, --domains and --groups flags.

Objects that don't exist on instance are created. Existing objects are left intact,
unless --replace flag is used, in which case they are replaced with content of the file.

Notes:

  - ℹ️  Groups are imported first, since clients and domains refer to them.
  - ℹ️  Group IDs are instance-specific, so references from clients and domains are resolved
       by group name. Groups listed in file are used for this, even when they are not imported.
  - ℹ️  Clients and domains are identified by their name, domains also by their type and kind.
  - ⚠️  If clients or domains refer to group that does not exist on instance,
       nothing but groups is imported.


```
phcli maintenance import [flags]
```

### Examples

```

# Import all objects from export.yaml, keep existing objects intact
phcli maintenance import

# Import all objects from backup.yaml, replace existing objects
phcli maintenance import --file backup.yaml --replace

# Show what would be imported, without doing any change
phcli maintenance import --file backup.yaml --replace --dry-run

# Import only domains
phcli maintenance import --domains

```

### Options

```
      --all[=true|false]       Import all object types (default when no type is selected)
      --clients[=true|false]   Import clients
      --config string          Path to the configuration file
      --domains[=true|false]   Import domains
      --dry-run[=true|false]   Don't actually do anything, only print what would happen
      --file string            Path to the file to import objects from (default "export.yaml")
      --groups[=true|false]    Import groups
  -h, --help[=true|false]      help for import
      --profile string         Name of connection profile to use
      --replace[=true|false]   Replace objects that already exist on instance
```

### SEE ALSO

* [phcli maintenance](#cmd-phcli-maintenance)	 - Manage operations


---

<a id="cmd-phcli-raw"></a>

## phcli raw

Send raw request to API

### Synopsis

Send authenticated raw request to API.

This can be useful to trigger endpoints that are not implemented by this tool.
Also this command can use content of JSON file as a request body content.

Notes:

  - ℹ️ Only  methods GET, POST, PUT, DELETE are allowed.

  - ℹ️ File content is only considered when using POST or PUT method.

  - ⚠️ File format is assumed to be JSON and is send as-is without any change,


```
phcli raw [flags]
```

### Examples

```

# Create client from a json file
phcli raw --file client.json --method POST --url clients

# Delete client 192.168.1.10
phcli raw --method DELETE --url clients/192.168.1.10

# Pretty print all lists (using yq)
phcli raw --method GET --url lists | yq -ojson -P '.lists'

```

### Options

```
      --config string       Path to the configuration file
      --file string         File to send. Only valid when method is POST or PUT
  -h, --help[=true|false]   help for raw
      --method string       HTTP method to use (default "GET")
      --profile string      Name of connection profile to use
      --url string          Request URL suffix. REQUIRED
```

### SEE ALSO

* [phcli](#cmd-phcli)	 - Manage Pi-hole instance from command line


---

<a id="cmd-phcli-version"></a>

## phcli version

Print the version of this tool

```
phcli version [flags]
```

### Options

```
  -h, --help[=true|false]   help for version
```

### SEE ALSO

* [phcli](#cmd-phcli)	 - Manage Pi-hole instance from command line


---
