# redfish_exporter
A prometheus exporter to get  metrics from redfish based servers such as lenovo/dell/Supermicro servers.

## Configuration

An example configure given as an [example][1]:
```yaml
hosts:
  10.36.48.24:
    username: admin
    password: pass
  default:
    username: admin
    password: pass
groups:
  group1:
    username: group1_user
    password: group1_pass
```
Note that the ```default``` entry is useful as it avoids an error
condition that is discussed in [this issue][2].

## Building

Build the native executable at `build/redfish_exporter`:
```sh
make build
```

With Docker and Buildx, build and load the Alpine-based image `redfish-exporter:local`:
```sh
make docker-build
```

Build a signed Alpine package for x86_64 or aarch64:
```sh
make docker-apk
```

The package (`redfish_exporter-<version>-r0.apk`) and its public signing key
(`redfish-local.rsa.pub`) are written to `build/apk/`. The key is generated for
the local build, not a release signing identity.

With Docker and Buildx, run the same Go lint checks as CI:
```sh
make lint
```

## Running
- running directly on linux
  ```sh
  redfish_exporter --config.file=redfish_exporter.yml
  ```
  and run   `redfish_exporter -h
  `  for more options.

- running in container
  
  Also if you build it as a docker image, you can also run in container, just remember to replace your config  `/etc/prometheus/redfish_exporter.yml` in container

### Installing on Alpine with OpenRC

On an Alpine 3.25 system of the same architecture, run the following as root
from the checkout. Only trust the public key from a package build you trust:

```sh
cp build/apk/redfish-local.rsa.pub /etc/apk/keys/
apk add ./build/apk/redfish_exporter-"$(cat VERSION)"-r0.apk
```

Edit `/etc/prometheus/redfish_exporter.yml`, then enable and start the service:

```sh
rc-update add redfish_exporter default
rc-service redfish_exporter start
```

## Scraping

We can get the metrics via
```
curl http://<redfish_exporter host>:9610/redfish?target=10.36.48.24

```
or by pointing your favourite browser at this URL.

## Reloading Configuration
```
PUT /-/reload
POST /-/reload
```
The `/-/reload` endpoint triggers a reload of the redfish_exporter configuration.
500 will be returned when the reload fails.

Alternatively, a configuration reload can be triggered by sending `SIGHUP` to the redfish_exporter process as well.

## Prometheus Configuration

You can then setup [Prometheus][3] to scrape the target using
something like this in your Prometheus configuration files:
```yaml
  - job_name: 'redfish-exporter'

    # metrics_path defaults to '/metrics'
    metrics_path: /redfish

    # scheme defaults to 'http'.

    static_configs:
    - targets:
       - 10.36.48.24 ## here is the list of the redfish targets which will be monitored
    relabel_configs:
      - source_labels: [__address__]
        target_label: __param_target
      - source_labels: [__param_target]
        target_label: instance
      - target_label: __address__
        replacement: localhost:9610  ### the address of the redfish-exporter address, hence relpace localhost with the server IP address that redfish-export is running on
      # (optional) when using group config add this to have group=my_group_name
      - target_label: __param_group
        replacement: my_group_name
```
Note that port 9610 has been [reserved][4] for the redfish_exporter.
## Supported Devices (tested)
- Enginetech EG520R-G20 (Supermicro Firmware Revision 1.76.39)
- Enginetech EG920A-G20 (Huawei iBMC 6.22)
- Lenovo ThinkSystem SR850 (BMC 2.1/2.42)
- Lenovo ThinkSystem SR650 (BMC 2.50)
- Dell PowerEdge R440, R640, R650, R6515, C6420
- GIGABYTE G292-Z20, G292-Z40, G482-Z54

## Acknowledgement

- [gofish][5] provides the underlying library to interact servers

[1]: git@github.com:sbates130272/redfish_exporter.git
[2]: https://github.com/jenningsloy318/redfish_exporter/issues/7
[3]: https://prometheus.io/
[4]: https://github.com/prometheus/prometheus/wiki/Default-port-allocations
[5]: https://github.com/stmcginnis/gofish
