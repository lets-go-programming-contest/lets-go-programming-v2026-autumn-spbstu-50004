package conveyer

func (c *Conveyer) Send(input string, data string) error {
	ch, ok := c.get(input)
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
	case ch <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, ok := c.get(output)
	if !ok {
		return "", errChanNotFound
	}

	v, ok := <-ch
	if !ok {
		return undefined, nil
	}
	return v, nil
}
