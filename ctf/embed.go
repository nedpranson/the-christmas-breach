package ctf

import _ "embed"

//go:embed workshop_remodel.jpg
var WorkshopRemodel []byte

//go:embed packet_snowstorm.pcapng
var PacketSnowstorm []byte

//go:embed optimize_toys.exe
var OptimizeToys []byte

//go:embed sleighjacker.exe
var SleighJacker []byte

const (
	WorkshopRemodelOffset = 0x172
	PacketSnowstormOffset = 0x2ecf9
	OptimizeToysOffset    = 0x9fb0
	SleighJackerOffset    = 0xa0d0
)
