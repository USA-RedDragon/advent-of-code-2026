package main

func NewProcessor() *Processor {
	return &Processor{}
}

type Processor struct {
}

func (p *Processor) Process(s []byte, line int) (err error) {
	return nil
}

func (p *Processor) Answer() string {
	return ""
}
