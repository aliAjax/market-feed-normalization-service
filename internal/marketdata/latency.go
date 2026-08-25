package marketdata

import "time"

type Latency struct{ SourceToReceive, ReceiveToPublish time.Duration }

func Measure(source, received, published time.Time) Latency {
	return Latency{SourceToReceive: received.Sub(source), ReceiveToPublish: published.Sub(received)}
}
func (l Latency) Micros() map[string]int64 {
	return map[string]int64{"source_receive": l.SourceToReceive.Microseconds(), "receive_publish": l.ReceiveToPublish.Microseconds()}
}
