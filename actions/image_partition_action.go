/*
ImagePartition Action

This action creates an image file, partitions it and formats the filesystems.
Mountpoints can be defined so the created partitions can be mounted during the
build, and optionally (but by-default) mounted at boot in the final system. The
mountpoints are sorted on their position in the filesystem hierarchy so the
order in the recipe does not matter.

	# Yaml syntax:
	- action: image-partition
	  imagename: image_name
	  imagesize: size
	  partitiontype: gpt
	  diskid: string
	  gpt_gap: offset
	  partitions:
	    <list of partitions>
	  mountpoints:
	    <list of mount points>

Mandatory properties:

- imagename -- the name of the image file, relative to the artifact directory.

- imagesize -- generated image size in human-readable form, examples: 100MB, 1GB, etc.

- partitiontype -- partition table type. Currently only 'gpt' and 'msdos'
partition tables are supported.

- gpt_gap -- shifting GPT allow to use this gap for bootloaders, for example if
U-Boot intersects with original GPT placement.
Only works if parted supports an extra argument to mklabel to specify the gpt offset.

- partitions -- list of partitions, at least one partition is needed.
Partition properties are described below.

- mountpoints -- list of mount points for partitions.
Properties for mount points are described below.

Optional properties:

- diskid -- disk unique identifier string. For 'gpt' partition table, 'diskid'
should be in GUID format (e.g.: '00002222-4444-6666-AAAA-BBBBCCCCFFFF' where each
character is an hexadecimal digit). For 'msdos' partition table, 'diskid' should be
a 32 bits hexadecimal number (e.g. '1234ABCD' without any dash separator).

	   # Yaml syntax for the partitions list:
	   partitions:
	     - name: partition name
		   partlabel: partition label
		   fs: filesystem
		   fslabel: filesystem label
		   start: offset
		   end: offset
		   features: list of filesystem features
		   extendedoptions: list of filesystem extended options
		   mkfsoptions: list of extra mkfs arguments
		   flags: list of flags
		   fsck: bool
		   fsuuid: string
		   parttype: string
		   partuuid: string
		   partattrs: list of partition attribute bits to set
		   subvolumes: list of btrfs subvolumes

Mandatory properties:

- name -- is used for referencing named partition for mount points
configuration (below) and label the filesystem located on this partition. Must be
unique.

- fs -- filesystem type used for formatting.

'none' fs type should be used for partition without filesystem.

- start -- offset from beginning of the disk there the partition starts.

- end -- offset from beginning of the disk there the partition ends.

For 'start' and 'end' properties offset can be written in human readable
form -- '32MB', '1GB' or as disk percentage -- '100%'.

Optional properties:

- partlabel -- label for the partition in the GPT partition table. Defaults
to the `name` property of the partition. May only be used for GPT partitions.

- fslabel -- label for the filesystem. Defaults
to the `name` property of the partition. The filesystem label can be up to 11
characters long for {v}fat{12|16|32}, 16 characters long for ext2/3/4, 255
characters long for btrfs, 512 characters long for hfs/hfsplus and 12 characters
long for xfs.

- parttype -- set the partition type in the partition table. The string should
be in a hexadecimal format (2-characters) for msdos partition tables and GUID format
(36-characters) for GPT partition tables. For GPT, a partition type identifier may
also be used. For instance, "82" for msdos sets the partition type to Linux Swap.
Whereas "0657fd6d-a4ab-43c4-84e5-0933c84b4f4f" or "swap" for GPT sets the partition
type to Linux Swap.
For msdos partition types hex codes see: https://en.wikipedia.org/wiki/Partition_type
For gpt partition type GUIDs see: https://uapi-group.org/specifications/specs/discoverable_partitions_specification/,
apart from GUIDs type identifiers are supported for many common cases. The identifiers are supported:
* `root` - Root Partition
* `root-verity` - Root Verity
* `root-verity-sig` - Root Verity Signature Partition
* `usr`  - `/usr/` Partition
* `usr-verity` - `/usr/` Verity Partition
* `usr-verity-sig` - `/usr/` Verity Signature Partition
* `esp` - EFI System Partition
* `xbootldr` - Extended Boot Loader Partition
* `swap` - Swap
* `home` - Home Partition
* `srv` - Server Data Partition
* `var` - Variable Data Partition
* `tmp` - Temporary Data Partition
* `user-home` - Per-user Home Partition
* `linux-generic` - Generic Linux Data Partition

For types with architecture specific GUIDS, the right GUID is automatically selected based on the current architecture.

- features -- list of additional filesystem features which need to be enabled
for partition.

- flags -- list of additional flags for partition compatible with parted(8)
'set' command.

- partattrs -- list of GPT partition attribute bits to set, as defined in
https://uefi.org/specs/UEFI/2.10/05_GUID_Partition_Table_Format.html#defined-gpt-partition-entry-attributes.
Bit 0: "Required Partition", bit 1: "No Block IO Protocol", bit 2: "Legacy BIOS
Bootable". Bits 3-47 are reserved. Bits 48-63 are GUID specific. For example,
ChromeOS Kernel partitions (GUID=fe3a2a5d-4f32-41a7-b725-accc3285a309) use bit
56 for "successful boot" and bits 48-51 for "priority", where 0 means not
bootable, thus bits 56 and 48 need to be set through this property in order to
be able to boot a ChromeOS Kernel partition on a Chromebook, like so:
'partattrs: [56, 48]'.

- fsck -- if set to `false` -- then set fs_passno (man fstab) to 0 meaning no filesystem
checks in boot time. By default is set to `true` allowing checks on boot.

- fsuuid -- file system UUID string. This option is only supported for btrfs,
ext2, ext3, ext4 and xfs.

- partuuid -- GPT partition UUID string.
A version 5 UUID can be easily generated using the uuid5 template function
{{ uuid5 $namespace $data }} $namespace should be a valid UUID and $data can be
any string, to generate reproducible UUID value pass a fixed value of namespace
and data.

- extendedoptions -- list of additional filesystem extended options which need
to be enabled for the partition.

- mkfsoptions -- list of additional arguments passed as-is to the mkfs command
of the partition, after the arguments debos sets itself. Use it for mkfs flags
debos has no property for, e.g. '[-m, dup, -d, single, -s, "4096"]' for btrfs
allocation profiles and sector size. Each item is one argument; they are not
split on spaces. Not allowed for the 'none' filesystem type.

- subvolumes -- list of btrfs subvolumes to create on the partition. Only
supported for the 'btrfs' filesystem. Subvolumes are created in the order they
are listed, so nested subvolumes can be created by listing their parent first.
Properties for subvolumes are described below.

Names starting with '@', such as '@' and '@home' in the example below, are only
a common naming convention (used e.g. by Ubuntu, openSUSE, snapper and
Timeshift) for subvolumes mounted at '/' and '/home' rather than using the
top-level of the filesystem; the '@' has no special meaning to btrfs or debos.
Such names must be quoted in YAML, as a plain value cannot start with '@'.

	   # Yaml syntax for the subvolumes list:
	   subvolumes:
	     - name: subvolume name
		   properties: map of btrfs properties

Mandatory properties:

- name -- name of the subvolume to create, relative to the top-level of the
btrfs filesystem. Must be unique within the partition. Nested subvolumes are
named using '/' as separator (e.g. 'var/log'); the name must not be absolute or
contain empty, '.' or '..' components.

Optional properties:

- properties -- map of btrfs properties (key: value) to set on the subvolume
using `btrfs property set`, for example 'compression: none'. Properties are set
once all subvolumes have been created, in sorted order with 'ro' set last, so a
read-only subvolume can still have other properties and nested subvolumes.

	   # Yaml syntax for mount points:
	   mountpoints:
	     - mountpoint: path
		   partition: partition label
		   subvolume: btrfs subvolume name
		   options: list of options
		   buildtime: bool

Mandatory properties:

- partition -- partition name for mounting. The partion must exist under `partitions`.

- mountpoint -- path in the target root filesystem where the named partition
should be mounted. Must be unique, only one partition can be mounted per
mountpoint.

Optional properties:

- subvolume -- name of the btrfs subvolume to mount at this mountpoint. The
subvolume must be declared in the `subvolumes` list of the referenced partition.
The subvolume is selected at mount time with `subvol=` and the same is written
to the corresponding `/etc/fstab` entry. For the '/' mountpoint
`rootflags=subvol=` is also added to the generated kernel command line. Only
supported for the 'btrfs' filesystem. The name of a mounted subvolume must not
contain whitespace, commas, quotes or backslashes, as it is written into mount
options, `/etc/fstab` and the kernel command line. `subvol=` and `subvolid=`
must not also be given in `options`.

- options -- list of options to be added to appropriate entry in fstab file.

- buildtime -- if set to true then the mountpoint only used during the debos run.
No entry in `/etc/fstab` will be created.
The mountpoints directory will be removed from the image, so it is recommended
to define a `mountpoint` path which is temporary and unique for the image,
for example: `/mnt/temporary_mount`.
Defaults to false.

	# Layout example for Raspberry PI 3:
	- action: image-partition
	  imagename: "debian-rpi3.img"
	  imagesize: 1GB
	  partitiontype: msdos
	  mountpoints:
	    - mountpoint: /
	      partition: root
	    - mountpoint: /boot/firmware
	      partition: firmware
	      options: [ x-systemd.automount ]
	  partitions:
	    - name: firmware
	      fs: vfat
	      start: 0%
	      end: 64MB
	    - name: root
	      fs: ext4
	      start: 64MB
	      end: 100%
	      flags: [ boot ]

	# Layout example using btrfs subvolumes:
	- action: image-partition
	  imagename: "debian-btrfs.img"
	  imagesize: 2GB
	  partitiontype: gpt
	  mountpoints:
	    - mountpoint: /
	      partition: root
	      subvolume: "@"
	      options: [ compress=zstd, noatime ]
	    - mountpoint: /boot
	      partition: root
	      subvolume: boot
	    - mountpoint: /home
	      partition: root
	      subvolume: "@home"
	      options: [ compress=zstd, noatime ]
	  partitions:
	    - name: root
	      fs: btrfs
	      start: 0%
	      end: 100%
	      subvolumes:
	        - name: "@"
	        - name: boot
	          properties:
	            compression: none
	        - name: "@home"
*/
package actions

import (
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/docker/go-units"
	"github.com/freddierice/go-losetup/v2"
	"github.com/go-debos/fakemachine"

	"github.com/go-debos/debos"
)

// GPTPartitionTypeByArch lists GUID partitions types as described by the UAPI
// spec, for all partition types that are architecture qualified. This is not
// an exhaustive list, mostly limited by the architectures supported by debos
// through QEMU, see the UAPI spec for an exhaustive list:
//
// https://uapi-group.org/specifications/specs/discoverable_partitions_specification/
var GPTPartitionTypeByArch = map[string]map[string]string{
	"arm": {
		"root":            "69dad710-2ce4-4e3c-b16c-21a1d49abed3",
		"root-verity":     "7386cdf2-203c-47a9-a498-f2ecce45a2d6",
		"root-verity-sig": "42b0455f-eb11-491d-98d3-56145ba9d037",
		"usr":             "7d0359a3-02b3-4f0a-865c-654403e70625",
		"usr-verity":      "c215d751-7bcd-4649-be90-6627490a4c05",
		"usr-verity-sig":  "d7ff812f-37d1-4902-a810-d76ba57b975a",
	},

	"arm64": {
		"root":            "b921b045-1df0-41c3-af44-4c6f280d3fae",
		"root-verity":     "df3300ce-d69f-4c92-978c-9bfb0f38d820",
		"root-verity-sig": "6db69de6-29f4-4758-a7a5-962190f00ce3",
		"usr":             "b0e01050-ee5f-4390-949a-9101b17104e9",
		"usr-verity":      "6e11a4e7-fbca-4ded-b9e9-e1a512bb664e",
		"usr-verity-sig":  "c23ce4ff-44bd-4b00-b2d4-b41b3419e02a",
	},

	"i386": {
		"root":            "44479540-f297-41b2-9af7-d131d5f0458a",
		"root-verity":     "d13c5d3b-b5d1-422a-b29f-9454fdc89d76",
		"root-verity-sig": "5996fc05-109c-48de-808b-23fa0830b676",
		"usr":             "75250d76-8cc6-458e-bd66-bd47cc81a812",
		"usr-verity":      "8f461b0d-14ee-4e81-9aa9-049b6fb97abd",
		"usr-verity-sig":  "974a71c0-de41-43c3-be5d-5c5ccd1ad2c0",
	},

	"amd64": {
		"root":            "4f68bce3-e8cd-4db1-96e7-fbcaf984b709",
		"root-verity":     "2c7357ed-ebd2-46d9-aec1-23d437ec2bf5",
		"root-verity-sig": "41092b05-9fc8-4523-994f-2def0408b176",
		"usr":             "8484680c-9521-48c6-9c11-b0720656f69e",
		"usr-verity":      "77ff5f63-e7b6-4633-acf4-1565b864c0e6",
		"usr-verity-sig":  "e7bb33fb-06cf-4e81-8273-e543b413e2e2",
	},

	"mips": {
		"root":            "e9434544-6e2c-47cc-bae2-12d6deafb44c",
		"usr":             "773b2abc-2a99-4398-8bf5-03baac40d02b",
		"root-verity":     "7a430799-f711-4c7e-8e5b-1d685bd48607",
		"usr-verity":      "6e5a1bc8-d223-49b7-bca8-37a5fcceb996",
		"root-verity-sig": "bba210a2-9c5d-45ee-9e87-ff2ccbd002d0",
		"usr-verity-sig":  "97ae158d-f216-497b-8057-f7f905770f54",
	},

	"mipsel": {
		"root":            "37c58c8a-d913-4156-a25f-48b1b64e07f0",
		"usr":             "0f4868e9-9952-4706-979f-3ed3a473e947",
		"root-verity":     "d7d150d2-2a04-4a33-8f12-16651205ff7b",
		"usr-verity":      "46b98d8d-b55c-4e8f-aab3-37fca7f80752",
		"root-verity-sig": "c919cc1f-4456-4eff-918c-f75e94525ca5",
		"usr-verity-sig":  "3e23ca0b-a4bc-4b4e-8087-5ab6a26aa8a9",
	},

	"mips64el": {
		"root":            "700bda43-7a34-4507-b179-eeb93d7a7ca3",
		"usr":             "c97c1f32-ba06-40b4-9f22-236061b08aa8",
		"root-verity":     "16b417f8-3e06-4f57-8dd2-9b5232f41aa6",
		"usr-verity":      "3c3d61fe-b5f3-414d-bb71-8739a694a4ef",
		"root-verity-sig": "904e58ef-5c65-4a31-9c57-6af5fc7c5de7",
		"usr-verity-sig":  "f2c2c7ee-adcc-4351-b5c6-ee9816b66e16",
	},

	"riscv64": {
		"root":            "72ec70a6-cf74-40e6-bd49-4bda08e8f224",
		"usr":             "beaec34b-8442-439b-a40b-984381ed097d",
		"root-verity":     "b6ed5582-440b-4209-b8da-5ff7c419ea3d",
		"usr-verity":      "8f1056be-9b05-47c4-81d6-be53128e5b54",
		"root-verity-sig": "efe0f087-ea8d-4469-821a-4c2a96a8386a",
		"usr-verity-sig":  "d2f9000a-7a18-453f-b5cd-4d32f77a7b32",
	},
}

// GPTPartitionTypeArchless lists GUID partitions types as described by the UAPI
// spec, for all partition types that are architecture independent.
var GPTPartitionTypeArchless = map[string]string{
	"esp":           "c12a7328-f81f-11d2-ba4b-00a0c93ec93b",
	"xbootldr":      "bc13c2ff-59e6-4262-a352-b275fd6f7172",
	"swap":          "0657fd6d-a4ab-43c4-84e5-0933c84b4f4f",
	"home":          "933ac7e1-2eb4-4f13-b844-0e14e2aef915",
	"srv":           "3b8f8425-20e0-4f3b-907f-1a25a76f98e8",
	"var":           "4d21b016-b534-45c2-a9fb-5c16e091fd2d",
	"tmp":           "7ec6f557-3bc5-4aca-b293-16ef5df639d1",
	"user-home":     "773f91ef-66d4-49b5-bd83-d683bf40ad16",
	"linux-generic": "0fc63daf-8483-4772-8e79-3d69d8477de4",
}

func findPartTypeUUID(context *debos.Context, friendlyName string) (string, error) {
	// We check first if this is a regular UUID and not a mapping name
	guid, err := debos.ParseGUID(friendlyName)
	if err == nil {
		return guid.String(), nil
	}

	if typeUUID, ok := GPTPartitionTypeArchless[friendlyName]; ok {
		return typeUUID, nil
	}

	arch := context.Architecture
	switch arch {
	case "armhf", "armel":
		arch = "arm"
	}

	submap, ok := GPTPartitionTypeByArch[arch]
	if !ok {
		return "", fmt.Errorf("no GPT type identifiers for arch %s", arch)
	}

	if typeUUID, ok := submap[friendlyName]; ok {
		return typeUUID, nil
	}

	return "", fmt.Errorf("couldn't map %s against any known partition type UUIDs", friendlyName)
}

// Subvolume describes a btrfs subvolume created on a partition by the
// image-partition action.
type Subvolume struct {
	Name       string
	Properties map[string]string
}

// Partition describes a partition of the image created by the image-partition
// action.
type Partition struct {
	number          int
	Name            string
	PartLabel       string
	FSLabel         string
	PartType        string
	PartAttrs       []string
	PartUUID        string
	Start           string
	End             string
	FS              string
	Flags           []string
	Features        []string
	ExtendedOptions []string
	MkfsOptions     []string
	Fsck            bool `yaml:"fsck"`
	FSUUID          string
	Subvolumes      []Subvolume
}

// Mountpoint describes where a partition of the image is mounted by the
// image-partition action.
type Mountpoint struct {
	Mountpoint string
	Partition  string
	Subvolume  string
	Options    []string
	Buildtime  bool
	part       *Partition
}

type imageLocker struct {
	fd *os.File
}

func lockImage(context *debos.Context) (*imageLocker, error) {
	fd, err := os.Open(context.Image)
	if err != nil {
		return nil, fmt.Errorf("failed to open %s: %w", context.Image, err)
	}
	if err := syscall.Flock(int(fd.Fd()), syscall.LOCK_EX); err != nil {
		return nil, errors.Join(fmt.Errorf("failed to lock image: %w", err), fd.Close())
	}

	return &imageLocker{fd: fd}, nil
}

func (i *imageLocker) unlock() error {
	if i.fd == nil {
		return nil
	}
	err := i.fd.Close()
	i.fd = nil
	if err != nil {
		return fmt.Errorf("failed to unlock image: %w", err)
	}

	return nil
}

// ImagePartitionAction implements the image-partition action.
type ImagePartitionAction struct {
	debos.BaseAction `yaml:",inline"`

	ImageName     string
	ImageSize     string
	PartitionType string
	DiskID        string
	GptGap        string `yaml:"gpt_gap"`
	Partitions    []Partition
	Mountpoints   []Mountpoint
	size          int64
	loopDev       losetup.Device
	usingLoop     bool
}

// UnmarshalYAML decodes a partition from the recipe, rejecting unknown fields.
func (p *Partition) UnmarshalYAML(unmarshal func(any) error) error {
	type rawPartition Partition
	part := rawPartition{Fsck: true}
	if err := unmarshal(&part); err != nil {
		return err
	}
	*p = Partition(part)

	return nil
}

// fsMountOptions returns the filesystem-specific options required to mount m,
// used both for the build-time mount and the generated fstab entry.
func (m Mountpoint) fsMountOptions() []string {
	if m.Subvolume != "" {
		return []string{"subvol=" + m.Subvolume}
	}

	return nil
}

func (i *ImagePartitionAction) generateFSTab(context *debos.Context) error {
	context.ImageFSTab.Reset()

	for _, m := range i.Mountpoints {
		options := []string{"defaults"}
		options = append(options, m.fsMountOptions()...)
		options = append(options, m.Options...)
		if m.Buildtime {
			/* Do not need to add mount point into fstab */
			continue
		}
		if m.part.FSUUID == "" {
			return fmt.Errorf("missing fs UUID for partition %s", m.part.Name)
		}

		fsPassno := 0

		if m.part.Fsck {
			if m.Mountpoint == "/" {
				fsPassno = 1
			} else {
				fsPassno = 2
			}
		}

		fsType := m.part.FS
		switch m.part.FS {
		case "fat", "fat12", "fat16", "fat32", "msdos":
			fsType = "vfat"
		}

		fmt.Fprintf(&context.ImageFSTab, "UUID=%s\t%s\t%s\t%s\t0\t%d\n",
			m.part.FSUUID, m.Mountpoint, fsType,
			strings.Join(options, ","), fsPassno)
	}

	return nil
}

func (i *ImagePartitionAction) generateKernelRoot(context *debos.Context) error {
	for _, m := range i.Mountpoints {
		if m.Mountpoint == "/" {
			if m.part.FSUUID == "" {
				return errors.New("no fs UUID for root partition")
			}
			context.ImageKernelRoot = fmt.Sprintf("root=UUID=%s", m.part.FSUUID)
			if m.Subvolume != "" {
				context.ImageKernelRoot += " rootflags=subvol=" + m.Subvolume
			}

			break
		}
	}

	return nil
}

func (i *ImagePartitionAction) getPartitionDevice(number int, context debos.Context) (string, error) {
	/* Always look up canonical device as udev might not generate the by-id
	 * symlinks while there is an flock on /dev/vda */
	device, err := filepath.EvalSymlinks(context.Image)
	if err != nil {
		return "", fmt.Errorf("failed to resolve image device %s: %w", context.Image, err)
	}

	/* If the iamge device has a digit as the last character, the partition
	 * suffix is p<number> else it's just <number> */
	last := device[len(device)-1]
	if last >= '0' && last <= '9' {
		return fmt.Sprintf("%sp%d", device, number), nil
	}

	return fmt.Sprintf("%s%d", device, number), nil
}

func (i *ImagePartitionAction) triggerDeviceNodes(context *debos.Context) error {
	err := debos.Command{}.Run("udevadm", "udevadm", "trigger", "--settle", context.Image)
	if err != nil {
		return fmt.Errorf("failed to run udevadm trigger: %w", err)
	}

	return nil
}

// PreMachine prepares the image-partition action to run in the fake machine.
func (i *ImagePartitionAction) PreMachine(context *debos.Context, m *fakemachine.Machine,
	args *[]string,
) error {
	imagePath := path.Join(context.Artifactdir, i.ImageName)
	image, err := m.CreateImage(imagePath, i.size)
	if err != nil {
		return fmt.Errorf("failed to create image %s: %w", imagePath, err)
	}

	context.Image = image
	*args = append(*args, "--internal-image", image)

	return nil
}

func (i *ImagePartitionAction) formatPartition(p *Partition, context debos.Context) error {
	label := fmt.Sprintf("formatting partition %d", p.number)
	path, err := i.getPartitionDevice(p.number, context)
	if err != nil {
		return err
	}

	cmdline := []string{}
	switch p.FS {
	case "fat", "fat12", "fat16", "fat32", "msdos", "vfat":
		cmdline = append(cmdline, "mkfs.vfat", "-n", p.FSLabel)

		switch p.FS {
		case "fat12":
			cmdline = append(cmdline, "-F12")
		case "fat16":
			cmdline = append(cmdline, "-F16")
		case "fat32", "msdos", "vfat":
			cmdline = append(cmdline, "-F32")
		default:
			/* let mkfs.vfat autodetermine FAT type */
			break
		}

		if len(p.FSUUID) > 0 {
			cmdline = append(cmdline, "-i", p.FSUUID)
		}
	case "btrfs":
		// Force formatting to prevent failure in case if partition was formatted already
		cmdline = append(cmdline, "mkfs.btrfs", "-L", p.FSLabel, "-f")
		if len(p.Features) > 0 {
			cmdline = append(cmdline, "-O", strings.Join(p.Features, ","))
		}
		if len(p.FSUUID) > 0 {
			cmdline = append(cmdline, "-U", p.FSUUID)
		}
	case "f2fs":
		cmdline = append(cmdline, "mkfs.f2fs", "-l", p.FSLabel)
		if len(p.Features) > 0 {
			cmdline = append(cmdline, "-O", strings.Join(p.Features, ","))
		}
	case "hfs":
		cmdline = append(cmdline, "mkfs.hfs", "-h", "-v", p.FSLabel)
	case "hfsplus":
		cmdline = append(cmdline, "mkfs.hfsplus", "-v", p.FSLabel)
	case "hfsx":
		cmdline = append(cmdline, "mkfs.hfsplus", "-s", "-v", p.FSLabel)
		// hfsx is case-insensitive hfs+, should be treated as "normal" hfs+ from now on
		p.FS = "hfsplus"
	case "xfs":
		cmdline = append(cmdline, "mkfs.xfs", "-L", p.FSLabel)
		if len(p.FSUUID) > 0 {
			cmdline = append(cmdline, "-m", "uuid="+p.FSUUID)
		}
	case "none":
	default:
		cmdline = append(cmdline, fmt.Sprintf("mkfs.%s", p.FS), "-L", p.FSLabel)
		if len(p.Features) > 0 {
			cmdline = append(cmdline, "-O", strings.Join(p.Features, ","))
		}
		if len(p.ExtendedOptions) > 0 {
			cmdline = append(cmdline, "-E", strings.Join(p.ExtendedOptions, ","))
		}
		if len(p.FSUUID) > 0 {
			if p.FS == "ext2" || p.FS == "ext3" || p.FS == "ext4" {
				cmdline = append(cmdline, "-U", p.FSUUID)
			}
		}
	}

	if len(cmdline) != 0 {
		cmdline = append(cmdline, p.MkfsOptions...)
		cmdline = append(cmdline, path)

		cmd := debos.Command{}

		/* Some underlying device driver, e.g. the UML UBD driver, may manage holes
		 * incorrectly which will prevent to retrieve all useful zero ranges in
		 * filesystem, e.g. when using 'bmaptool create', see patch
		 * http://lists.infradead.org/pipermail/linux-um/2022-January/002074.html
		 *
		 * Adding UNIX_IO_NOZEROOUT environment variable prevent mkfs.ext[234]
		 * utilities to create zero range spaces using fallocate with
		 * FALLOC_FL_ZERO_RANGE or FALLOC_FL_PUNCH_HOLE */
		if p.FS == "ext2" || p.FS == "ext3" || p.FS == "ext4" {
			cmd.AddEnv("UNIX_IO_NOZEROOUT=1")
		}

		if err := cmd.Run(label, cmdline...); err != nil {
			return fmt.Errorf("failed to format %s: %w", path, err)
		}
	}

	if p.FS != "none" && p.FSUUID == "" {
		//nolint:gosec // blkid probe of a partition debos created; no shell is invoked.
		uuid, err := exec.Command("blkid", "-o", "value", "-s", "UUID", "-p", "-c", "none", path).Output()
		if err != nil {
			return fmt.Errorf("failed to get uuid: %w", err)
		}
		p.FSUUID = strings.TrimSpace(string(uuid))
	}

	return nil
}

// setupBtrfsSubvolumes mounts the btrfs partition, creates the configured subvolumes
// in the order they are listed (so that nested subvolumes can be created by ordering
// parents first) and applies subvolume properties.
func (i *ImagePartitionAction) setupBtrfsSubvolumes(p *Partition, context debos.Context) (err error) {
	if len(p.Subvolumes) == 0 {
		return nil
	}

	dev, err := i.getPartitionDevice(p.number, context)
	if err != nil {
		return err
	}
	mntpath, err := os.MkdirTemp(context.Scratchdir, "btrfs-subvol-")
	if err != nil {
		return fmt.Errorf("failed to create temporary mountpoint: %w", err)
	}
	defer func() {
		if removeErr := os.Remove(mntpath); removeErr != nil {
			err = errors.Join(err, fmt.Errorf("%s: failed to remove temporary mountpoint: %w", p.Name, removeErr))
		}
	}()

	if err := syscall.Mount(dev, mntpath, "btrfs", 0, ""); err != nil {
		return fmt.Errorf("%s: failed to mount for subvolume creation: %w", p.Name, err)
	}
	defer func() {
		if unmountErr := syscall.Unmount(mntpath, 0); unmountErr != nil {
			err = errors.Join(err, fmt.Errorf("%s: failed to unmount temporary mountpoint: %w", p.Name, unmountErr))
		}
	}()

	// Create all subvolumes before setting any properties, as a read-only
	// parent would prevent its nested subvolumes from being created.
	for _, sv := range p.Subvolumes {
		svPath := path.Join(mntpath, sv.Name)
		label := fmt.Sprintf("Creating subvolume %s on partition %s", sv.Name, p.Name)
		err := debos.Command{}.Run(label, "btrfs", "subvolume", "create", svPath)
		if err != nil {
			return fmt.Errorf("%s: failed to create subvolume %s: %w", p.Name, sv.Name, err)
		}
	}

	for _, sv := range p.Subvolumes {
		svPath := path.Join(mntpath, sv.Name)
		for _, key := range subvolumePropertyOrder(sv.Properties) {
			value := sv.Properties[key]
			label := fmt.Sprintf("Setting property %s=%s on subvolume %s", key, value, sv.Name)
			err := debos.Command{}.Run(label, "btrfs", "property", "set", svPath, key, value)
			if err != nil {
				return fmt.Errorf("%s: failed to set property %s on subvolume %s: %w", p.Name, key, sv.Name, err)
			}
		}
	}

	return nil
}

// subvolumePropertyOrder returns the keys of props in the order to set them:
// sorted, so the result does not depend on map iteration order, with "ro" last
// as no other property can be changed once the subvolume is read-only.
func subvolumePropertyOrder(props map[string]string) []string {
	keys := slices.Sorted(maps.Keys(props))
	if idx := slices.Index(keys, "ro"); idx >= 0 {
		keys = append(slices.Delete(keys, idx, idx+1), "ro")
	}

	return keys
}

// PreNoMachine prepares the image-partition action to run without a fake
// machine.
func (i *ImagePartitionAction) PreNoMachine(context *debos.Context) error {
	imagePath := path.Join(context.Artifactdir, i.ImageName)
	img, err := os.OpenFile(imagePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	if err != nil {
		return fmt.Errorf("couldn't open image file: %w", err)
	}

	err = img.Truncate(i.size)
	if err != nil {
		return errors.Join(fmt.Errorf("couldn't resize image file: %w", err), img.Close())
	}

	if err = img.Close(); err != nil {
		return fmt.Errorf("couldn't close image file: %w", err)
	}

	// losetup.Attach() can fail due to concurrent attaches in other processes
	retries := 60
	for t := 1; t <= retries; t++ {
		i.loopDev, err = losetup.Attach(imagePath, 0, false)
		if err == nil {
			break
		}
		log.Printf("Setup loop device: try %d/%d failed: %v", t, retries, err)
		time.Sleep(200 * time.Millisecond)
	}

	if err != nil {
		return fmt.Errorf("failed to setup loop device: %w", err)
	}

	// go-losetup doesn't provide a way to change the loop device sector size
	// see https://github.com/freddierice/go-losetup/pull/10
	if context.SectorSize != 512 {
		command := []string{"losetup", "--sector-size", strconv.Itoa(context.SectorSize), i.loopDev.Path()}
		err = debos.Command{}.Run("losetup", command...)
		if err != nil {
			return fmt.Errorf("failed to set loop device sector size: %w", err)
		}
	}

	context.Image = i.loopDev.Path()
	i.usingLoop = true

	return nil
}

// Run runs the image-partition action.
func (i *ImagePartitionAction) Run(context *debos.Context) (err error) { //nolint:cyclop // sequential image setup steps, each with its own error check
	/* On certain disk device events udev will call the BLKRRPART ioctl to
	 * re-read the partition table. This will cause the partition devices
	 * (e.g. vda3) to temporarily disappear while the rescanning happens.
	 * udev does this while holding an exclusive flock. This means to avoid partition
	 * devices disappearing while doing operations on them (e.g. formatting
	 * and mounting) we need to do it while holding an exclusive lock
	 */
	command := []string{"parted", "-s", context.Image, "mklabel", i.PartitionType}
	if len(i.GptGap) > 0 {
		command = append(command, i.GptGap)
	}
	err = debos.Command{}.Run("parted", command...)
	if err != nil {
		return fmt.Errorf("failed to create partition table: %w", err)
	}

	if len(i.DiskID) > 0 {
		command := []string{"sfdisk", "--disk-id", context.Image, i.DiskID}
		err = debos.Command{}.Run("sfdisk", command...)
		if err != nil {
			return fmt.Errorf("failed to set disk id: %w", err)
		}
	}

	for idx := range i.Partitions {
		p := &i.Partitions[idx]

		if p.PartLabel == "" {
			p.PartLabel = p.Name
		}

		var name string
		if i.PartitionType == "msdos" {
			if len(i.Partitions) <= 4 {
				name = "primary"
			} else {
				switch {
				case idx < 3:
					name = "primary"
				case idx == 3:
					name = "extended"
				default:
					name = "logical"
				}
			}
		} else {
			name = p.PartLabel
		}

		command := []string{"parted", "-a", "none", "-s", "--", context.Image, "mkpart", name}
		switch p.FS {
		case "fat16":
			command = append(command, "fat16")
		case "fat", "fat12", "fat32", "msdos", "vfat", "exfat":
			/* TODO: Not sure if this is correct. Perhaps
			   fat12 should be treated the same as fat16 ? */
			command = append(command, "fat32")
		case "hfsplus":
			command = append(command, "hfs+")
		case "f2fs":
		case "none":
		default:
			command = append(command, p.FS)
		}
		command = append(command, p.Start, p.End)

		err = debos.Command{}.Run("parted", command...)
		if err != nil {
			return fmt.Errorf("failed to create partition %d: %w", p.number, err)
		}

		if p.Flags != nil {
			for _, flag := range p.Flags {
				err = debos.Command{}.Run("parted", "parted", "-s", context.Image, "set",
					strconv.Itoa(p.number), flag, "on")
				if err != nil {
					return fmt.Errorf("failed to set flag %s on partition %d: %w", flag, p.number, err)
				}
			}
		}

		if p.PartType != "" {
			err = debos.Command{}.Run("sfdisk", "sfdisk", "--part-type", context.Image, strconv.Itoa(p.number), p.PartType)
			if err != nil {
				return fmt.Errorf("failed to set partition type: %w", err)
			}
		}

		if len(p.PartAttrs) > 0 {
			/* Convert bits numbers to bits names due to a libfdisk's limitation
			 * https://github.com/util-linux/util-linux/issues/3353
			 */
			for idx, attr := range p.PartAttrs {
				switch attr {
				case "0":
					p.PartAttrs[idx] = "RequiredPartition"
				case "1":
					p.PartAttrs[idx] = "NoBlockIOProtocol"
				case "2":
					p.PartAttrs[idx] = "LegacyBIOSBootable"
				}
			}
			err = debos.Command{}.Run("sfdisk", "sfdisk", "--part-attrs", context.Image, strconv.Itoa(p.number), strings.Join(p.PartAttrs, ","))
			if err != nil {
				return fmt.Errorf("failed to set partition attributes: %w", err)
			}
		}

		/* PartUUID will only be set for gpt partitions */
		if len(p.PartUUID) > 0 {
			err = debos.Command{}.Run("sfdisk", "sfdisk", "--part-uuid", context.Image, strconv.Itoa(p.number), p.PartUUID)
			if err != nil {
				return fmt.Errorf("failed to set partition uuid: %w", err)
			}
		}

		lock, err := lockImage(context)
		if err != nil {
			return err
		}
		defer func() {
			if unlockErr := lock.unlock(); unlockErr != nil {
				err = errors.Join(err, unlockErr)
			}
		}()

		err = i.formatPartition(p, *context)
		if err != nil {
			return err
		}

		err = i.setupBtrfsSubvolumes(p, *context)
		if err != nil {
			return err
		}
		if err = lock.unlock(); err != nil {
			return err
		}

		devicePath, err := i.getPartitionDevice(p.number, *context)
		if err != nil {
			return err
		}
		context.ImagePartitions = append(context.ImagePartitions,
			debos.Partition{Name: p.Name, DevicePath: devicePath})
	}

	context.ImageMntDir = path.Join(context.Scratchdir, "mnt")
	if err := os.MkdirAll(context.ImageMntDir, 0o755); err != nil {
		return fmt.Errorf("failed to create mount directory: %w", err)
	}

	// sort mountpoints based on position in filesystem hierarchy
	sort.SliceStable(i.Mountpoints, func(a, b int) bool {
		mntA := i.Mountpoints[a].Mountpoint
		mntB := i.Mountpoints[b].Mountpoint

		// root should always be mounted first
		if mntA == "/" {
			return true
		}
		if mntB == "/" {
			return false
		}

		return strings.Count(mntA, "/") < strings.Count(mntB, "/")
	})

	lock, err := lockImage(context)
	if err != nil {
		return err
	}
	defer func() {
		if unlockErr := lock.unlock(); unlockErr != nil {
			err = errors.Join(err, unlockErr)
		}
	}()

	for _, m := range i.Mountpoints {
		dev, err := i.getPartitionDevice(m.part.number, *context)
		if err != nil {
			return err
		}
		mntpath := path.Join(context.ImageMntDir, m.Mountpoint)
		if err := os.MkdirAll(mntpath, 0o755); err != nil {
			return fmt.Errorf("failed to create mountpoint %s: %w", mntpath, err)
		}
		fsType := m.part.FS
		switch m.part.FS {
		case "fat", "fat12", "fat16", "fat32", "msdos":
			fsType = "vfat"
		}

		err = syscall.Mount(dev, mntpath, fsType, 0, strings.Join(m.fsMountOptions(), ","))
		if err != nil {
			return fmt.Errorf("%s mount failed: %w", m.part.Name, err)
		}
	}
	if err = lock.unlock(); err != nil {
		return err
	}

	err = i.generateFSTab(context)
	if err != nil {
		return err
	}

	err = i.generateKernelRoot(context)
	if err != nil {
		return err
	}

	/* Now that all partitions are created (re)trigger all udev events for
	 * the image file to make sure everything is in a reasonable state
	 */
	if err := i.triggerDeviceNodes(context); err != nil {
		return fmt.Errorf("failed to trigger device nodes: %w", err)
	}

	return nil
}

// Cleanup cleans up after the image-partition action.
func (i *ImagePartitionAction) Cleanup(context *debos.Context) error {
	for _, m := range slices.Backward(i.Mountpoints) {
		mntpath := path.Join(context.ImageMntDir, m.Mountpoint)
		err := syscall.Unmount(mntpath, 0)
		if err != nil {
			log.Printf("Unmount failure can cause images being incomplete!")

			return fmt.Errorf("failed to unmount %s: %w", m.Mountpoint, err)
		}
		if m.Buildtime {
			if err = os.Remove(mntpath); err != nil {
				var pathErr *os.PathError
				if errors.As(err, &pathErr) && pathErr.Err.Error() == "read-only file system" {
					log.Printf("Failed to remove temporary mount point %s: %s", m.Mountpoint, err)

					continue
				}

				return fmt.Errorf("failed to remove mount point %s: %w", m.Mountpoint, err)
			}
		}
	}

	if i.usingLoop {
		err := i.loopDev.Detach()
		if err != nil {
			return fmt.Errorf("failed to detach loop device: %w", err)
		}

		for range 60 {
			err = i.loopDev.Remove()
			if err == nil {
				break
			}
			time.Sleep(time.Second)
		}

		if err != nil {
			return fmt.Errorf("failed to remove loop device: %w", err)
		}
	}

	return nil
}

// PostMachineCleanup cleans up the image-partition action on the host after the
// fake machine has run.
func (i *ImagePartitionAction) PostMachineCleanup(context *debos.Context) error {
	image := path.Join(context.Artifactdir, i.ImageName)
	/* Remove the image in case of any action failure */
	if context.State != debos.Success {
		if err := os.Remove(image); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("failed to remove image %s: %w", image, err)
		}
	}

	return nil
}

// verifySubvolumes checks the btrfs subvolumes configured for partition p.
func verifySubvolumes(p *Partition) error {
	if len(p.Subvolumes) > 0 && p.FS != "btrfs" {
		return fmt.Errorf("subvolumes are only supported on btrfs partitions, but %s is %s", p.Name, p.FS)
	}

	for sidx := range p.Subvolumes {
		sv := &p.Subvolumes[sidx]
		if sv.Name == "" {
			return fmt.Errorf("subvolume without a name in partition %s", p.Name)
		}
		for component := range strings.SplitSeq(sv.Name, "/") {
			if component == "" || component == "." || component == ".." {
				return fmt.Errorf("invalid subvolume name %s in partition %s", sv.Name, p.Name)
			}
		}
		// check for duplicate subvolume names
		for j := sidx + 1; j < len(p.Subvolumes); j++ {
			if p.Subvolumes[j].Name == sv.Name {
				return fmt.Errorf("subvolume %s already exists in partition %s", sv.Name, p.Name)
			}
		}
	}

	return nil
}

// verifyMountpointSubvolume checks the btrfs subvolume selected by mountpoint m.
func verifyMountpointSubvolume(m *Mountpoint) error {
	if m.Subvolume == "" {
		return nil
	}

	if m.part.FS != "btrfs" {
		return fmt.Errorf("subvolume can only be set on btrfs partitions, but %s is on %s partition %s", m.Mountpoint, m.part.FS, m.part.Name)
	}

	if !slices.ContainsFunc(m.part.Subvolumes, func(sv Subvolume) bool { return sv.Name == m.Subvolume }) {
		return fmt.Errorf("mountpoint %s references subvolume %s which is not defined in partition %s", m.Mountpoint, m.Subvolume, m.part.Name)
	}

	// The name is written into mount options, fstab and the kernel cmdline
	if strings.ContainsFunc(m.Subvolume, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune(`,"'\`, r)
	}) {
		return fmt.Errorf("mountpoint %s: subvolume name '%s' must not contain whitespace, commas, quotes or backslashes", m.Mountpoint, m.Subvolume)
	}

	// Each option may itself hold several comma separated options
	for _, opts := range m.Options {
		for opt := range strings.SplitSeq(opts, ",") {
			if strings.HasPrefix(opt, "subvol=") || strings.HasPrefix(opt, "subvolid=") {
				return fmt.Errorf("mountpoint %s: option %s conflicts with subvolume %s", m.Mountpoint, opt, m.Subvolume)
			}
		}
	}

	return nil
}

// Verify checks the properties of the image-partition action.
func (i *ImagePartitionAction) Verify(context *debos.Context) error { //nolint:cyclop // flat list of independent property checks
	supportedPartTypes := []string{"gpt", "msdos"}
	if !slices.Contains(supportedPartTypes, i.PartitionType) {
		return fmt.Errorf("only GPT and MSDOS partition types are supported, not %s", i.PartitionType)
	}

	if i.PartitionType == "msdos" {
		for idx := range i.Partitions {
			p := &i.Partitions[idx]

			if idx == 3 && len(i.Partitions) > 4 {
				var name string
				var part Partition

				name = "extended"
				part.number = idx + 1
				part.Name = name
				part.Start = p.Start
				tmpN := len(i.Partitions) - 1
				tmp := &i.Partitions[tmpN]
				part.End = tmp.End
				part.FS = "none"

				i.Partitions = append(i.Partitions[:idx+1], i.Partitions[idx:]...)
				i.Partitions[idx] = part

				num := 1
				for idx := range i.Partitions {
					p := &i.Partitions[idx]
					p.number = num
					num++
				}
			}
		}
	}

	if len(i.GptGap) > 0 {
		log.Println("WARNING: special version of parted is needed for 'gpt_gap' option")
		if i.PartitionType != "gpt" {
			return errors.New("gpt_gap property could be used only with 'gpt' label")
		}
		// Just check if it contains correct value
		_, err := units.FromHumanSize(i.GptGap)
		if err != nil {
			return fmt.Errorf("failed to parse gpt_gap %s: %w", i.GptGap, err)
		}
	}

	if len(i.DiskID) > 0 {
		switch i.PartitionType {
		case "gpt":
			_, err := debos.ParseGUID(i.DiskID)
			if err != nil {
				return fmt.Errorf("incorrect disk GUID %s: %w", i.DiskID, err)
			}
		case "msdos":
			_, err := hex.DecodeString(i.DiskID)
			if err != nil || len(i.DiskID) != 8 {
				return fmt.Errorf("incorrect disk ID %s, should be 32-bit hexadecimal number", i.DiskID)
			}
			// Add 0x prefix
			i.DiskID = "0x" + i.DiskID
		}
	}

	num := 1
	for idx := range i.Partitions {
		maxLength := 0
		p := &i.Partitions[idx]
		p.number = num
		num++
		if p.Name == "" {
			return errors.New("partition without a name")
		}

		// check for duplicate partition names
		for j := idx + 1; j < len(i.Partitions); j++ {
			if i.Partitions[j].Name == p.Name {
				return fmt.Errorf("partition %s already exists", p.Name)
			}
		}

		if len(p.FSUUID) > 0 {
			switch p.FS {
			case "btrfs", "ext2", "ext3", "ext4", "xfs":
				_, err := debos.ParseGUID(p.FSUUID)
				if err != nil {
					return fmt.Errorf("incorrect UUID %s: %w", p.FSUUID, err)
				}
			case "fat", "fat12", "fat16", "fat32", "msdos", "vfat":
				_, err := hex.DecodeString(p.FSUUID)
				if err != nil || len(p.FSUUID) != 8 {
					return fmt.Errorf("incorrect UUID %s, should be 32-bit hexadecimal number", p.FSUUID)
				}
			default:
				return fmt.Errorf("setting the UUID is not supported for filesystem %s", p.FS)
			}
		}

		if len(p.MkfsOptions) > 0 && p.FS == "none" {
			return fmt.Errorf("mkfsoptions set for partition %s which has no filesystem", p.Name)
		}

		if i.PartitionType != "gpt" && p.PartLabel != "" {
			return errors.New("can only set partition partlabel on GPT filesystem")
		}

		if len(p.PartUUID) > 0 {
			switch i.PartitionType {
			case "gpt":
				_, err := debos.ParseGUID(p.PartUUID)
				if err != nil {
					return fmt.Errorf("incorrect partition UUID %s: %w", p.PartUUID, err)
				}
			default:
				return fmt.Errorf("setting the partition UUID is not supported for %s", i.PartitionType)
			}
		}

		if len(p.PartType) > 0 {
			switch i.PartitionType {
			case "gpt":
				typeUUID, err := findPartTypeUUID(context, p.PartType)
				if err != nil { // Invalid GUID, but could be a valid identifier
					return fmt.Errorf("invalid GPT partition type %q for partition %q: %w", p.PartType, p.Name, err)
				}

				p.PartType = typeUUID
			case "msdos":
				msdosPartTypeLen := 2
				if len(p.PartType) != msdosPartTypeLen {
					return fmt.Errorf("incorrect partition type for '%s', should be %d characters", p.Name, msdosPartTypeLen)
				}
				// No default case, this is checked during Verify()
			}
		}

		for _, bitStr := range p.PartAttrs {
			bit, err := strconv.ParseInt(bitStr, 0, 0)
			if err != nil || bit < 0 || bit > 2 && bit < 48 || bit > 63 {
				return fmt.Errorf("partition attribute bit '%s' outside of valid range (0-2, 48-63)", bitStr)
			}
		}

		if p.Start == "" {
			return fmt.Errorf("partition %s missing start", p.Name)
		}
		if p.End == "" {
			return fmt.Errorf("partition %s missing end", p.Name)
		}

		if p.FS == "" {
			return fmt.Errorf("partition %s missing fs type", p.Name)
		}

		if p.FSLabel == "" {
			p.FSLabel = p.Name
		}

		switch p.FS {
		case "fat", "fat12", "fat16", "fat32", "msdos", "vfat":
			maxLength = 11
		case "ext2", "ext3", "ext4":
			maxLength = 16
		case "btrfs":
			maxLength = 255
		case "f2fs":
			maxLength = 512
		case "hfs", "hfsplus":
			maxLength = 255
		case "xfs":
			maxLength = 12
		case "none":
		default:
			log.Printf("Warning: setting a fs label for %s is unsupported", p.FS)
		}

		if maxLength > 0 && len(p.FSLabel) > maxLength {
			return fmt.Errorf("fs label for %s '%s' is too long", p.Name, p.FSLabel)
		}

		if err := verifySubvolumes(p); err != nil {
			return err
		}
	}

	for idx := range i.Mountpoints {
		m := &i.Mountpoints[idx]

		if len(m.Mountpoint) == 0 {
			return errors.New("mountpoint property is mandatory for mountpoints")
		}

		if len(m.Partition) == 0 {
			return errors.New("partition property is mandatory for mountpoints")
		}

		// check for duplicate mountpoints
		for j := idx + 1; j < len(i.Mountpoints); j++ {
			if i.Mountpoints[j].Mountpoint == m.Mountpoint {
				return fmt.Errorf("mountpoint %s already exists", m.Mountpoint)
			}
		}

		for pidx := range i.Partitions {
			p := &i.Partitions[pidx]
			if m.Partition == p.Name {
				m.part = p

				break
			}
		}
		if m.part == nil {
			return fmt.Errorf("couldn't find partition for %s", m.Mountpoint)
		}

		if strings.ToLower(m.part.FS) == "none" {
			return fmt.Errorf("cannot mount %s: filesystem not present", m.Mountpoint)
		}

		if err := verifyMountpointSubvolume(m); err != nil {
			return err
		}
	}

	// Calculate the size based on the unit (binary or decimal)
	// binary units are multiples of 1024 - KiB, MiB, GiB, TiB, PiB
	// decimal units are multiples of 1000 - KB, MB, GB, TB, PB
	var getSizeValueFunc func(size string) (int64, error)
	if regexp.MustCompile(`^[0-9.]+[kmgtp]ib+$`).MatchString(strings.ToLower(i.ImageSize)) {
		getSizeValueFunc = units.RAMInBytes
	} else {
		getSizeValueFunc = units.FromHumanSize
	}

	size, err := getSizeValueFunc(i.ImageSize)
	if err != nil {
		return fmt.Errorf("failed to parse image size %s: %w", i.ImageSize, err)
	}

	i.size = size

	return nil
}
