package storagePool

import (
	"github.com/Hari-Kiri/virest/utilities"
	"libvirt.org/go/libvirt"
)

// lookupPool looks up a pool by UUID or name (virsh-style ref). Caller must Free.
// UUID-shaped refs use LookupStoragePoolByUUIDString only (one round-trip).
func (connection *Connection) lookupPool(ref string) (poolHandle, error) {
	if connection == nil || connection.hypervisor == nil {
		return nil, errConnectionClosed
	}

	if utilities.LooksLikeUUID(ref) {
		pool, err := connection.hypervisor.LookupStoragePoolByUUIDString(ref)
		if err != nil {
			return nil, wrap("lookup storage pool", err)
		}

		return pool, nil
	}

	pool, err := connection.hypervisor.LookupStoragePoolByName(ref)
	if err != nil {
		return nil, wrap("lookup storage pool", err)
	}

	return pool, nil
}

// poolXML fetches the pool's XML description (virsh pool-dumpxml source) and
// unmarshals it into a typed utilities.StoragePool model.
// flags select the active or inactive (persistent) XML variant.
// The caller owns pool and must Free it.
func poolXML(pool poolHandle, flags libvirt.StorageXMLFlags) (utilities.StoragePool, error) {
	doc, err := pool.GetXMLDesc(flags)
	if err != nil {
		return utilities.StoragePool{}, wrap("get pool xml", err)
	}

	var model utilities.StoragePool
	err = model.Unmarshal(doc)
	if err != nil {
		return utilities.StoragePool{}, wrap("unmarshal pool xml", err)
	}

	return model, nil
}

// finishFree frees p; if free fails and *err is still nil, *err becomes the free error.
func finishFree(p poolHandle, err *error) {
	freeErr := p.Free()
	if freeErr == nil || *err != nil {
		return
	}

	*err = wrap("free pool", freeErr)
}

// finishDeregister deregisters callbackID; if that fails and *err is still nil, *err becomes it.
func finishDeregister(hv hypervisor, callbackID int, err *error) {
	deregErr := hv.StoragePoolEventDeregister(callbackID)
	if deregErr == nil || *err != nil {
		return
	}

	*err = wrap("deregister event", deregErr)
}

// freePoolsFrom frees pools[from:] and returns the first free error, if any.
func freePoolsFrom(pools []poolHandle, from int) error {
	var first error
	for i := from; i < len(pools); i++ {
		freeErr := pools[i].Free()
		if freeErr != nil && first == nil {
			first = wrap("free pool", freeErr)
		}
	}

	return first
}
