package conveyer

func (c *Conveyer) Send(input string, data string) error {
	channel, exists := c.getChannel(input)
	if !exists {
		return ErrChanNotFound
	}

	c.sendGuard.RLock()
	defer c.sendGuard.RUnlock()

	select {
	case <-c.closedCh:
		return ErrConveyerStopped
	default:
	}

	select {
	case <-c.closedCh:
		return ErrConveyerStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, exists := c.getChannel(output)
	if !exists {
		return "", ErrChanNotFound
	}

	val, open := <-channel
	if !open {
		return undefinedValue, nil
	}

	return val, nil
}
