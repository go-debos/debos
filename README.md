# debos - Debian OS image builder

## Synopsis

```
debos [options] <recipe file in YAML>
debos [--help]
```

Application Options:

```
  -b, --fakemachine-backend=[auto|kvm|qemu] Fakemachine backend to use (default: auto)
      --artifactdir=                        Directory for packed archives and ostree repositories (default: current directory)
  -t, --template-var=                       Template variables (use -t VARIABLE:VALUE syntax)
      --debug-shell                         Fall into interactive shell on error
  -s, --shell=                              Redefine interactive shell binary (default: bash) (default: /bin/bash)
      --scratchsize=                        Size of disk-backed scratch space (parsed with human-readable suffix; assumed bytes if no suffix)
  -c, --cpus=                               Number of CPUs to use for build VM (default: 2)
  -m, --memory=                             Amount of memory for build VM (parsed with human-readable suffix; assumed bytes if no suffix) (default: 2Gb)
      --show-boot                           Show boot/console messages from the fakemachine
  -e, --environ-var=                        Environment variables (use -e VARIABLE:VALUE syntax)
  -v, --verbose                             Verbose output
      --print-recipe                        Print the final recipe
      --dry-run                             Check the final recipe and verify all actions without executing them
      --strict                              Treat recipe validation warnings as errors
      --disable-fakemachine                 Do not use fakemachine
      --version                             Print debos version
```

## Description

debos is a tool to make the creation of various Debian-based OS images
simpler. While most other tools focus on specific use-cases, debos is
designed to be a toolchain making common actions trivial while providing
enough rope to do whatever tweaking which might be required behind the
scenes.

debos expects a YAML file as input. A general overview of a YAML recipe and of
the templating engine used can be found in the
[debos recipe syntax documentation](https://pkg.go.dev/github.com/go-debos/debos/actions#hdr-Recipe_syntax).

debos runs the actions listed in the recipe file sequentially. These actions
should be self-contained and independent of each other.

Some of the actions provided by debos to customise and produce images are:

* `apt`: install packages and their dependencies with `apt`
* `debootstrap`: construct the target rootfs with `debootstrap`
* `download`: download a single file from the internet
* `filesystem-deploy`: deploy a root filesystem to an image previously created
* `image-partition`: create an image file, make partitions and format them
* `install-deb`: install packages and their dependencies from local deb packages
* `ostree-commit`: create an OSTree commit from rootfs
* `ostree-deploy`: deploy an OSTree branch to the image
* `overlay`: do a recursive copy of directories or files to the target filesystem
* `pack`: create a tarball with the target filesystem
* `pacman`: install packages and their dependencies with pacman
* `pacstrap`: construct the target rootfs with pacstrap
* `raw`: directly write a file to the output image at a given offset
* `recipe`: includes the recipe actions at the given path
* `run`: allows one to run a command or script in the filesystem or in the host
* `unpack`: unpack files from archive in the filesystem

A full syntax description of all the debos actions can be found in the
[debos actions documentation](https://pkg.go.dev/github.com/go-debos/debos/actions).

## Get in touch!

💬 Join us on Matrix at [#debos:matrix.debian.social](https://matrix.to/#/#debos:matrix.debian.social)
to chat about usage or development of debos.

🪲 To report a bug, issue or feature request, create a new
[GitHub Issue](https://github.com/go-debos/debos/issues).

❓ Please use the [GitHub Discussion forum](https://github.com/go-debos/debos/discussions)
to ask questions about how to use debos or to discuss best ways of creating
recipes.

## Contributing

To contribute to debos, see the dedicated [contributing documentation](https://github.com/go-debos/debos/blob/main/CONTRIBUTING.md).

## Installation (Docker container)

An official debos container is available:
```
docker pull ghcr.io/go-debos/debos:latest
```

### KVM access

debos needs virtualisation to be enabled on the host and `/dev/kvm` to
be shared with the container. Check that the device exists and that its
owning group (usually `kvm`) has read-write access:

```
ls -l /dev/kvm
```

The `docker run` command below uses `--user $(id -u)`, which runs debos
as your user ID but without any supplementary groups, so membership of
the `kvm` group on the host does not apply inside the container. Unless
your login provider grants access to `/dev/kvm` some other way (e.g. a
systemd-logind ACL on desktop sessions), add the group owning
`/dev/kvm` to the container by adding
`--group-add "$(stat -c '%g' /dev/kvm)"` to your `docker run` command
before `ghcr.io/go-debos/debos:latest`. Only do this if `/dev/kvm` is
owned by a dedicated group such as `kvm`: adding a broader group (e.g.
`root`) to the container is unsafe. See
[Docker run reference -- Additional Groups](https://docs.docker.com/engine/reference/run/#additional-groups)
for more information.

With rootless podman, leave out `--user $(id -u)`: podman already maps
root in the container to your own user, so debos runs with your
permissions and the files it writes are owned by you. Instead add
`--group-add keep-groups`, which keeps your host user's supplementary
groups in the container. Unless a systemd-logind ACL grants you access,
your user must then be a member of the `kvm` group on the host; add it
and log in again for the change to take effect:

```
sudo usermod -aG kvm $USER
```

### Container usage

> This container should be used as an executable, i.e. there is no need to add `debos` after `ghcr.io/go-debos/debos:latest`.

To build `recipe.yaml`:
```
cd <PATH_TO_RECIPE_DIR>
docker run --rm -it --device /dev/kvm --user $(id -u) --workdir /recipes --mount "type=bind,source=$(pwd),destination=/recipes" --security-opt label=disable ghcr.io/go-debos/debos:latest <RECIPE.yaml>
```

### Container build

To build the debos container image from current git branch:
```
docker build -t ghcr.io/go-debos/debos .
```

## Using debos in GitHub Actions

debos can be run in GitHub Actions using the official container with KVM support
for isolated and reproducible builds. The `--fakemachine-backend=kvm` option is
specified to ensure KVM is used as expected:

```yaml
jobs:
  build:
    runs-on: ubuntu-latest
    container:
      image: ghcr.io/go-debos/debos:main
      options: --device=/dev/kvm
    steps:
      - uses: actions/checkout@v4
      - run: debos --fakemachine-backend=kvm --print-recipe recipe.yaml
```

## Installation from source

### Dependencies

#### Debian

```bash
sudo apt install --no-install-recommends golang gcc libc6-dev git \
     ca-certificates libglib2.0-dev libostree-dev qemu-system-x86 \
     ipxe-qemu qemu-user qemu-user-binfmt debootstrap systemd-container \
     busybox
```

On arm64 hosts, install `qemu-system-arm` instead of `qemu-system-x86`.

#### Arch Linux

```bash
sudo pacman -S --needed base-devel pkgconf go git glib2 ostree \
     gobject-introspection qemu-system-x86 qemu-user-static \
     qemu-user-static-binfmt systemd busybox
```

On arm64 hosts, install `qemu-system-aarch64` instead of
`qemu-system-x86`.

To build Debian-based images with the `debootstrap` action, also
install:

```bash
sudo pacman -S --needed debootstrap debian-archive-keyring dpkg
```

debootstrap needs `dpkg` to detect the host architecture inside
fakemachine.

### Install

To install the latest release:

```bash
go install -v github.com/go-debos/debos/cmd/debos@latest
```

To install from a git checkout instead:

```bash
git clone https://github.com/go-debos/debos.git
cd debos
go install -v ./cmd/debos
```

`go install` places the `debos` binary in `$(go env GOPATH)/bin`
(`~/go/bin` by default); add that directory to your `PATH` or run it
directly:

```bash
$(go env GOPATH)/bin/debos --help
```

When working on debos itself, it can also be run straight from the
checkout without installing it:

```bash
go run ./cmd/debos <recipe.yaml>
```

To use the KVM fakemachine backend, your user needs read-write access
to `/dev/kvm`. On Debian and Arch Linux, add your user to the `kvm`
group and log in again for the change to take effect:

```bash
sudo usermod -aG kvm $USER
```

### Fakemachine kernel

Unless `--disable-fakemachine` is used, debos runs the build inside a
virtual machine created by
[fakemachine](https://github.com/go-debos/fakemachine). Fakemachine
boots a kernel and its modules taken from the host, so a kernel must be
installed on the host. It uses the running kernel if its modules are
installed in `/lib/modules/$(uname -r)`, and otherwise the newest
kernel found in `/lib/modules` (as is typically the case inside a
container). The kernel image is read from
`/lib/modules/<release>/vmlinuz` or `/boot/vmlinuz-<release>`, so on
a host without a kernel (e.g. a container) install one first, such as
`linux-image-amd64` on Debian or `linux` on Arch Linux.

On Ubuntu, kernel images in `/boot` are only readable by root, so
fakemachine fails when debos is run as a normal user; see
[fakemachine#12](https://github.com/go-debos/fakemachine/issues/12) and
[LP: #759725](https://bugs.launchpad.net/ubuntu/+source/linux/+bug/759725).
Support for booting a kernel from a user-specified path, which would
allow using a readable copy of the kernel, is being worked on in
[fakemachine#353](https://github.com/go-debos/fakemachine/pull/353).
Until then, either use the [container image](#installation-docker-container)
or make the kernel image readable, e.g.
`sudo chmod 0644 /boot/vmlinuz-$(uname -r)`; this needs repeating
after each kernel update.

## Simple example

The following example will create an arm64 image, install several
packages in it, change the file `/etc/hostname` to `debian` and finally
make a tarball of the complete system.

```yaml
{{- $image := or .image "debian.tgz" -}}

architecture: arm64

actions:
  - action: debootstrap
    suite: trixie
    components:
      - main
      - non-free-firmware
    mirror: https://deb.debian.org/debian
    variant: minbase

  - action: apt
    packages:
      - sudo
      - openssh-server
      - adduser
      - systemd-sysv
      - firmware-linux

  - action: run
    chroot: true
    command: echo debian > /etc/hostname

  - action: pack
    file: {{ $image }}
    compression: gz
```

To run it, create a file named `example.yaml` and run:

```bash
debos example.yaml
```

The final tarball will be named `debian.tgz`. If you would like to modify
the filename, you can provide a different name for the variable image
like this:

```bash
debos -t image:"debian-arm64.tgz" example.yaml
```

## Other example recipes

See the [bundled example recipes](doc/examples) for some more detailed example
recipes. Additional more detailed example recipes are stored under [debos-recipes](https://github.com/go-debos/debos-recipes).

## Environment variables

debos reads a predefined list of environment variables from the host and
propagates them to the fakemachine build environment. The set of
environment variables is defined by `environ_vars` in
`cmd/debos/debos.go`. Currently the list of environment variables includes
the proxy environment variables documented at:

https://wiki.archlinux.org/index.php/proxy_settings

The list of environment variables currently exported to fakemachine is:

```
http_proxy, https_proxy, ftp_proxy, rsync_proxy, all_proxy, no_proxy
```

While the elements of `environ_vars` are in lower case, for each element
both lower and upper case variants are probed on the host and if found
propagated to fakemachine. So if the host has the environment variables
HTTP_PROXY and no_proxy defined, both will be propagated to fakemachine
respecting the case.

The command line options `--environ-var` and `-e` can be used to specify,
overwrite and unset environment variables for fakemachine with the syntax:

```bash
debos -e ENVIRONVAR:VALUE ...
```

To unset an environment variable, or in other words, to prevent an
environment variable being propagated to fakemachine, use the same syntax
without a value. debos accepts multiple -e simultaneously.

## Proxy configuration

While the proxy related environment variables are exported from the host
to fakemachine, there are two known sources of issues:

* Using localhost will not work from fakemachine. Use an address which
  is valid on your network. debos will warn if the environment variables
  contain localhost.

* In case you are running applications and/or scripts inside fakemachine
  you may need to check which are the proxy environment variables they
  use. Different apps are known to use different environment variable
  names and different case for environment variable names.

## Fakemachine Backend

debos (unless running debos with the `--disable-fakemachine` argument)
creates and spawns a virtual machine using [fakemachine](https://github.com/go-debos/fakemachine)
and executes the actions defined by the recipe inside the virtual machine.
This helps ensure recipes are reproducible no matter the host environment.

Fakemachine can use different virtualisation backends to spawn the virtual
machine, for more information see the [fakemachine documentation](https://github.com/go-debos/fakemachine).

By default the backend will automatically be selected based on what is
supported by the host machine, but this can be overridden using the
`--fakemachine-backend` / `-b` option. If no backends are supported,
debos reverts to running the recipe on the host without creating a
fakemachine.
