package conveyer

func (conv *Conveyer) Send(input string, data string) error {
	conv.mutex.RLock()
	channel, exists := conv.channels[input]
	isClosed := conv.closed
	conv.mutex.RUnlock()

	if !exists {
		return ErrChanNotFound
	}

	if isClosed {
		return ErrChanClosed
	}

	channel <- data

	return nil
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
