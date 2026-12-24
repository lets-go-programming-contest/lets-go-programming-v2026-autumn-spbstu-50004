package conveyer

func (conv *Conveyer) Send(input string, data string) error {
	conv.mutex.RLock()

	channel, exists := conv.channels[input]
	isClosed := conv.closed

	if !exists {
		conv.mutex.RUnlock()

		return ErrChanNotFound
	}

	if isClosed {
		conv.mutex.RUnlock()

		return ErrChanClosed
	}

	conv.sendWg.Add(1)
	conv.mutex.RUnlock()

	defer conv.sendWg.Done()

	select {
	case <-conv.done:
		return ErrChanClosed
	case channel <- data:
		return nil
	}
}

func (conv *Conveyer) Recv(output string) (string, error) {
	conv.mutex.RLock()
	channel, exists := conv.channels[output]
	conv.mutex.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	data, ok := <-channel
	if !ok {
		return undefinedValue, nil
	}

	return data, nil
}
