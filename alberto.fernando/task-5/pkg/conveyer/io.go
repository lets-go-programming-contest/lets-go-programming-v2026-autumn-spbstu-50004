package conveyer

func (c *Conveyer) Send(input string, data string) error {
	channel, ok := c.get(input)
	if !ok {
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
	channel, ok := c.get(output)
	if !ok {
		return "", errChanNotFound
	}

	value, ok := <-channel
	if !ok {
		return undefined, nil
	}

	return value, nil
}
