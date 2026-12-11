package conveyer

func (c *Conveyer) Send(input string, data string) error {
	channel, exists := c.get(input)
	if !exists {
		return errChanNotFound
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.done:
		return errChanClosed
	default:
	}

	select {
	case <-c.done:
		return errChanClosed
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, exists := c.get(output)
	if !exists {
		return "", errChanNotFound
	}

	value, exists := <-channel
	if !exists {
		return undefined, nil
	}

	return value, nil
}
