package app

// Wait returns once no work goes on without its caller. It closes nothing.
func (c *Connections) Wait() { c.lasting.running.Wait() }
