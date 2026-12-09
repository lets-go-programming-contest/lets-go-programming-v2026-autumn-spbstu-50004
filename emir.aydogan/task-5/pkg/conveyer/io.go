package conveyer

import "errors"

const undefined = "undefined"

var (
	errChannelNotFound = errors.New("chan not found")
	errStopped         = errors.New("conveyer has stopped")
)

func (c *Conveyer) Send(input, data string) error {
	c.mu.Lock()

	channel, exists := c.channels[input]
	if !exists {
		c.mu.Unlock()

		return errChannelNotFound
	}

	select {
	case <-c.stopping:
		c.mu.Unlock()

		return errStopped
	default:
		c.sends.Add(1)
		c.mu.Unlock()
	}

	defer c.sends.Done()

	select {
	case <-c.stopping:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, exists := c.channels[output]
	c.mu.Unlock()

	if !exists {
		return "", errChannelNotFound
	}

	value, open := <-channel
	if !open {
		return undefined, nil
	}

	return value, nil
}
