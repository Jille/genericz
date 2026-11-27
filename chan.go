package genericz

// NonblockingChannelSend sends v to ch, unless ch is full.
// It returns false if the channel was full.
func NonblockingChannelSend[T any](ch chan<- T, v T) bool {
	select {
	case ch <- v:
		return true
	default:
		return false
	}
}
