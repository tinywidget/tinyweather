//go:build esp32p4 && bench

package radio

// Drop makes the C6 leave the network, without the link knowing. To the app it
// looks as if the network got lost.
func (r *Radio) Drop() error {
	if r.host == nil {
		return nil
	}
	return r.host.Disconnect()
}
