package utilities

import (
	"testing"

	"libvirt.org/go/libvirt"
)

func TestFlagsDefineCreateBuildDelete(t *testing.T) {
	if Flags.Pool.Define.None != 0 {
		t.Fatalf("Define.None=%v", Flags.Pool.Define.None)
	}
	if Flags.Pool.Define.Validate.Libvirt() != libvirt.STORAGE_POOL_DEFINE_VALIDATE {
		t.Fatalf("Define.Validate mismatch")
	}
	if Flags.Pool.Create.Normal.Libvirt() != libvirt.STORAGE_POOL_CREATE_NORMAL {
		t.Fatalf("Create.Normal mismatch")
	}
	if Flags.Pool.Create.WithBuild.Libvirt() != libvirt.STORAGE_POOL_CREATE_WITH_BUILD {
		t.Fatalf("Create.WithBuild mismatch")
	}
	if Flags.Pool.Create.WithBuildOverwrite.Libvirt() != libvirt.STORAGE_POOL_CREATE_WITH_BUILD_OVERWRITE {
		t.Fatalf("Create.WithBuildOverwrite mismatch")
	}
	if Flags.Pool.Create.WithBuildNoOverwrite.Libvirt() != libvirt.STORAGE_POOL_CREATE_WITH_BUILD_NO_OVERWRITE {
		t.Fatalf("Create.WithBuildNoOverwrite mismatch")
	}
	if Flags.Pool.Build.New.Libvirt() != libvirt.STORAGE_POOL_BUILD_NEW {
		t.Fatalf("Build.New mismatch")
	}
	if Flags.Pool.Build.Repair.Libvirt() != libvirt.STORAGE_POOL_BUILD_REPAIR {
		t.Fatalf("Build.Repair mismatch")
	}
	if Flags.Pool.Build.Resize.Libvirt() != libvirt.STORAGE_POOL_BUILD_RESIZE {
		t.Fatalf("Build.Resize mismatch")
	}
	if Flags.Pool.Build.NoOverwrite.Libvirt() != libvirt.STORAGE_POOL_BUILD_NO_OVERWRITE {
		t.Fatalf("Build.NoOverwrite mismatch")
	}
	if Flags.Pool.Build.Overwrite.Libvirt() != libvirt.STORAGE_POOL_BUILD_OVERWRITE {
		t.Fatalf("Build.Overwrite mismatch")
	}
	if Flags.Pool.Delete.Normal.Libvirt() != libvirt.STORAGE_POOL_DELETE_NORMAL {
		t.Fatalf("Delete.Normal mismatch")
	}
	if Flags.Pool.Delete.Zeroed.Libvirt() != libvirt.STORAGE_POOL_DELETE_ZEROED {
		t.Fatalf("Delete.Zeroed mismatch")
	}
}

func TestFlagsListAndXML(t *testing.T) {
	cases := []struct {
		name string
		got  libvirt.ConnectListAllStoragePoolsFlags
		want libvirt.ConnectListAllStoragePoolsFlags
	}{
		{"Inactive", Flags.Pool.List.Inactive.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_INACTIVE},
		{"Active", Flags.Pool.List.Active.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_ACTIVE},
		{"Persistent", Flags.Pool.List.Persistent.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_PERSISTENT},
		{"Transient", Flags.Pool.List.Transient.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_TRANSIENT},
		{"Autostart", Flags.Pool.List.Autostart.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_AUTOSTART},
		{"NoAutostart", Flags.Pool.List.NoAutostart.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_NO_AUTOSTART},
		{"Dir", Flags.Pool.List.Dir.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_DIR},
		{"FS", Flags.Pool.List.FS.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_FS},
		{"NetFS", Flags.Pool.List.NetFS.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_NETFS},
		{"Logical", Flags.Pool.List.Logical.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_LOGICAL},
		{"Disk", Flags.Pool.List.Disk.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_DISK},
		{"ISCSI", Flags.Pool.List.ISCSI.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_ISCSI},
		{"SCSI", Flags.Pool.List.SCSI.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_SCSI},
		{"Mpath", Flags.Pool.List.Mpath.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_MPATH},
		{"RBD", Flags.Pool.List.RBD.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_RBD},
		{"Sheepdog", Flags.Pool.List.Sheepdog.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_SHEEPDOG},
		{"Gluster", Flags.Pool.List.Gluster.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_GLUSTER},
		{"ZFS", Flags.Pool.List.ZFS.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_ZFS},
		{"VStorage", Flags.Pool.List.VStorage.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_VSTORAGE},
		{"ISCSIDirect", Flags.Pool.List.ISCSIDirect.Libvirt(), libvirt.CONNECT_LIST_STORAGE_POOLS_ISCSI_DIRECT},
	}
	n := len(cases)
	for i := 0; i < n; i++ {
		c := cases[i]
		if c.got != c.want {
			t.Fatalf("%s: got %v want %v", c.name, c.got, c.want)
		}
	}
	if Flags.Pool.XML.None != 0 {
		t.Fatalf("XML.None=%v", Flags.Pool.XML.None)
	}
	if Flags.Pool.XML.Inactive.Libvirt() != libvirt.STORAGE_XML_INACTIVE {
		t.Fatalf("XML.Inactive mismatch")
	}
	combined := Flags.Pool.List.Active | Flags.Pool.List.Dir
	if combined.Libvirt() != libvirt.CONNECT_LIST_STORAGE_POOLS_ACTIVE|libvirt.CONNECT_LIST_STORAGE_POOLS_DIR {
		t.Fatalf("OR combine failed: %v", combined)
	}
}

func TestFlagsNegativeDistinct(t *testing.T) {
	if Flags.Pool.Create.WithBuild == Flags.Pool.Create.WithBuildOverwrite {
		t.Fatal("WithBuild must differ from WithBuildOverwrite")
	}
	if Flags.Pool.Build.Overwrite == Flags.Pool.Build.NoOverwrite {
		t.Fatal("Overwrite must differ from NoOverwrite")
	}
	if Flags.Pool.Delete.Normal == Flags.Pool.Delete.Zeroed {
		t.Fatal("Delete Normal must differ from Zeroed")
	}
	if Flags.Pool.Define.Validate == Flags.Pool.Define.None {
		t.Fatal("Validate must differ from None")
	}
	if Flags.Pool.List.Active == Flags.Pool.List.Inactive {
		t.Fatal("List Active must differ from Inactive")
	}
	if Flags.Pool.XML.Inactive == Flags.Pool.XML.None {
		t.Fatal("XML Inactive must differ from None")
	}
}

func BenchmarkFlagsLibvirtConvert(b *testing.B) {
	f := Flags.Pool.Create.WithBuild
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = f.Libvirt()
	}
}

func BenchmarkFlagsListLibvirtConvert(b *testing.B) {
	f := Flags.Pool.List.Active | Flags.Pool.List.Dir
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = f.Libvirt()
	}
}
