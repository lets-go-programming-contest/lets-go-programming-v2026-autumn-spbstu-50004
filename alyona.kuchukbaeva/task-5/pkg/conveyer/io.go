package conveyer

func (c *Conveyer) Send(input string, data string) error {
	ch, exists := c.getChannel(input)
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
	case ch <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, exists := c.getChannel(output)
	if !exists {
		return "", ErrChanNotFound
	}

	val, open := <-ch
	if !open {
		return undefinedValue, nil
	}

	return val, nil
}
