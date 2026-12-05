package utilities

import "libvirt.org/go/libvirt"

// Brand-neutral storage-pool flag types (wrap libvirt flag enums).
// Convention: pool flags live under Flags.Pool.* and the types carry a Pool
// prefix (PoolDefineFlags, …) so the domain is explicit. Prefer these on
// Connection APIs — not raw libvirt imports.

// PoolDefineFlags wraps libvirt.StoragePoolDefineFlags (Define / DefineAs).
type PoolDefineFlags uint

// PoolCreateFlags wraps libvirt.StoragePoolCreateFlags (Start / CreateTransient / CreateAs).
type PoolCreateFlags uint

// PoolBuildFlags wraps libvirt.StoragePoolBuildFlags (Build).
type PoolBuildFlags uint

// PoolDeleteFlags wraps libvirt.StoragePoolDeleteFlags (Delete).
type PoolDeleteFlags uint

// PoolListFlags wraps libvirt.ConnectListAllStoragePoolsFlags (List / List*).
type PoolListFlags uint

// PoolXMLFlags wraps libvirt.StorageXMLFlags (List xmlFlags, Dump).
type PoolXMLFlags uint

// Libvirt returns the underlying libvirt define flags.
func (f PoolDefineFlags) Libvirt() libvirt.StoragePoolDefineFlags {
	return libvirt.StoragePoolDefineFlags(f)
}

// Libvirt returns the underlying libvirt create/start flags.
func (f PoolCreateFlags) Libvirt() libvirt.StoragePoolCreateFlags {
	return libvirt.StoragePoolCreateFlags(f)
}

// Libvirt returns the underlying libvirt build flags.
func (f PoolBuildFlags) Libvirt() libvirt.StoragePoolBuildFlags {
	return libvirt.StoragePoolBuildFlags(f)
}

// Libvirt returns the underlying libvirt delete flags.
func (f PoolDeleteFlags) Libvirt() libvirt.StoragePoolDeleteFlags {
	return libvirt.StoragePoolDeleteFlags(f)
}

// Libvirt returns the underlying libvirt list-all-storage-pools flags.
func (f PoolListFlags) Libvirt() libvirt.ConnectListAllStoragePoolsFlags {
	return libvirt.ConnectListAllStoragePoolsFlags(f)
}

// Libvirt returns the underlying libvirt storage XML flags.
func (f PoolXMLFlags) Libvirt() libvirt.StorageXMLFlags {
	return libvirt.StorageXMLFlags(f)
}

type defineFlagConsts struct {
	None     PoolDefineFlags
	Validate PoolDefineFlags
}

type createFlagConsts struct {
	Normal               PoolCreateFlags
	WithBuild            PoolCreateFlags
	WithBuildOverwrite   PoolCreateFlags
	WithBuildNoOverwrite PoolCreateFlags
}

type buildFlagConsts struct {
	New         PoolBuildFlags
	Repair      PoolBuildFlags
	Resize      PoolBuildFlags
	NoOverwrite PoolBuildFlags
	Overwrite   PoolBuildFlags
}

type deleteFlagConsts struct {
	Normal PoolDeleteFlags
	Zeroed PoolDeleteFlags
}

type listFlagConsts struct {
	Inactive    PoolListFlags
	Active      PoolListFlags
	Persistent  PoolListFlags
	Transient   PoolListFlags
	Autostart   PoolListFlags
	NoAutostart PoolListFlags
	Dir         PoolListFlags
	FS          PoolListFlags
	NetFS       PoolListFlags
	Logical     PoolListFlags
	Disk        PoolListFlags
	ISCSI       PoolListFlags
	SCSI        PoolListFlags
	Mpath       PoolListFlags
	RBD         PoolListFlags
	Sheepdog    PoolListFlags
	Gluster     PoolListFlags
	ZFS         PoolListFlags
	VStorage    PoolListFlags
	ISCSIDirect PoolListFlags
}

type xmlFlagConsts struct {
	None     PoolXMLFlags
	Inactive PoolXMLFlags
}

// poolFlagConsts groups every storage-pool flag group under Flags.Pool.
type poolFlagConsts struct {
	Define defineFlagConsts
	Create createFlagConsts
	Build  buildFlagConsts
	Delete deleteFlagConsts
	List   listFlagConsts
	XML    xmlFlagConsts
}

type flagsRoot struct {
	Pool poolFlagConsts
}

// Flags groups libvirt flag constants for callers by object kind.
// Pool flags are scoped under Flags.Pool.* with Pool*Flags types; future
// non-pool groups (e.g. domain, network) get sibling keys on flagsRoot.
var Flags = flagsRoot{
	Pool: poolFlagConsts{
		Define: defineFlagConsts{
			None:     0,
			Validate: PoolDefineFlags(libvirt.STORAGE_POOL_DEFINE_VALIDATE),
		},
		Create: createFlagConsts{
			Normal:               PoolCreateFlags(libvirt.STORAGE_POOL_CREATE_NORMAL),
			WithBuild:            PoolCreateFlags(libvirt.STORAGE_POOL_CREATE_WITH_BUILD),
			WithBuildOverwrite:   PoolCreateFlags(libvirt.STORAGE_POOL_CREATE_WITH_BUILD_OVERWRITE),
			WithBuildNoOverwrite: PoolCreateFlags(libvirt.STORAGE_POOL_CREATE_WITH_BUILD_NO_OVERWRITE),
		},
		Build: buildFlagConsts{
			New:         PoolBuildFlags(libvirt.STORAGE_POOL_BUILD_NEW),
			Repair:      PoolBuildFlags(libvirt.STORAGE_POOL_BUILD_REPAIR),
			Resize:      PoolBuildFlags(libvirt.STORAGE_POOL_BUILD_RESIZE),
			NoOverwrite: PoolBuildFlags(libvirt.STORAGE_POOL_BUILD_NO_OVERWRITE),
			Overwrite:   PoolBuildFlags(libvirt.STORAGE_POOL_BUILD_OVERWRITE),
		},
		Delete: deleteFlagConsts{
			Normal: PoolDeleteFlags(libvirt.STORAGE_POOL_DELETE_NORMAL),
			Zeroed: PoolDeleteFlags(libvirt.STORAGE_POOL_DELETE_ZEROED),
		},
		List: listFlagConsts{
			Inactive:    PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_INACTIVE),
			Active:      PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_ACTIVE),
			Persistent:  PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_PERSISTENT),
			Transient:   PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_TRANSIENT),
			Autostart:   PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_AUTOSTART),
			NoAutostart: PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_NO_AUTOSTART),
			Dir:         PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_DIR),
			FS:          PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_FS),
			NetFS:       PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_NETFS),
			Logical:     PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_LOGICAL),
			Disk:        PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_DISK),
			ISCSI:       PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_ISCSI),
			SCSI:        PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_SCSI),
			Mpath:       PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_MPATH),
			RBD:         PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_RBD),
			Sheepdog:    PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_SHEEPDOG),
			Gluster:     PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_GLUSTER),
			ZFS:         PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_ZFS),
			VStorage:    PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_VSTORAGE),
			ISCSIDirect: PoolListFlags(libvirt.CONNECT_LIST_STORAGE_POOLS_ISCSI_DIRECT),
		},
		XML: xmlFlagConsts{
			None:     0,
			Inactive: PoolXMLFlags(libvirt.STORAGE_XML_INACTIVE),
		},
	},
}
