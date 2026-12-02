package domain

const (
	MAX_DOTS_PER_SCANLINE    = 341
	MAX_VISIBLE_DOTS         = 256
	RESET_V_DOT              = 257
	MAX_SCANLINES            = 262
	MAX_VISIBLE_SCANLINES    = 240
	INITIAL_V_BLANK_SCANLINE = 241
	LAST_V_BLANK_SCANLINE    = 261
	START_OAM_DOT            = 258
	END_OAM_DOT              = 320
)

const (
	PPU_CONTROL = 0x2000
)

var ColorPallet = [64]uint32{
	0x7C7C7C, 0x0000FC, 0x0000BC, 0x4428BC, 0x940084, 0xA80020, 0xA81000, 0x881400,
	0x503000, 0x007800, 0x006800, 0x005800, 0x004058, 0x000000, 0x000000, 0x000000,
	0xBCBCBC, 0x0070EC, 0x3C40FC, 0x7C00FA, 0xA800B4, 0xC43800, 0xE04000, 0xE86814,
	0x9C9400, 0x44B400, 0x34C400, 0x00D840, 0x00BCBC, 0x000000, 0x000000, 0x000000,
	0x3CBCFC, 0x0078F8, 0x0058F8, 0x6844FC, 0xD800CC, 0xE40058, 0xF83800, 0xE45C10,
	0xAC7C00, 0x00B800, 0x00A800, 0x00A844, 0x008888, 0x000000, 0x000000, 0x000000,
	0xF8F8F8, 0xA4E4FC, 0xB8B8F8, 0xD8B8F8, 0xF8B8F8, 0xF8A4C0, 0xF0D0B0, 0xFCE0A8,
	0xE8D878, 0xD8F878, 0xB8F8B8, 0xB8F8D8, 0x00FCFC, 0xD8D8D8, 0x000000, 0x000000,
}

type PPU struct {
	scanline                  uint16
	dot                       uint16
	enableBackgroundRendering bool
	enableSpriteRendering     bool
	frameBuffer               *PPUFrameBuffer
	v                         uint16
	t                         uint16
	x                         byte
	bgLayer                   *BGLayer
}

type PPUFrameBuffer [MAX_VISIBLE_SCANLINES][MAX_VISIBLE_DOTS]uint32

func NewPPU() *PPU {
	return &PPU{
		scanline:                  MAX_SCANLINES - 1,
		dot:                       0,
		enableBackgroundRendering: false,
		enableSpriteRendering:     false,
		frameBuffer:               &PPUFrameBuffer{},
		bgLayer:                   NewBGLayer(),
	}
}

func (p *PPU) MoveToNextDot() {
	p.dot = (p.dot + 1) % MAX_DOTS_PER_SCANLINE

	if p.dot == 0 {
		p.scanline = (p.scanline + 1) % MAX_SCANLINES
	}

	p.handleCoarseXReset()

	//TODO: handle specifics non-visible dots for oam

	p.handleCoarseXIncrement()
	p.handleCoarseYIncrementAtEndOfScanline()

	p.bgLayer.ShiftRegisters()
}

func (p *PPU) handleCoarseXReset() {
	if p.dot == RESET_V_DOT {
		p.copyCoarseXFromTtoV()
	}
}

func (p *PPU) handleCoarseXIncrement() {
	if p.dot >= START_OAM_DOT && p.dot <= END_OAM_DOT {
		return
	}

	if p.dot%8 == 0 {
		if p.GetCoarseX() == 31 {
			p.flipHNametable()
			p.clearCoarseX()
		} else {
			p.v++
		}
	}
}

func (p *PPU) handleCoarseYIncrementAtEndOfScanline() {
	if p.dot%MAX_VISIBLE_DOTS == 0 {
		p.v += 32
	}
}

func (p *PPU) GetScanline() uint16 {
	return p.scanline
}

func (p *PPU) GetDot() uint16 {
	return p.dot
}

func (p *PPU) IsBackgroundRenderingEnabled() bool {
	return p.enableBackgroundRendering
}

func (p *PPU) IsSpriteRenderingEnabled() bool {
	return p.enableSpriteRendering
}

func (p *PPU) IsRenderingEnabled() bool {
	return p.enableBackgroundRendering || p.enableSpriteRendering
}

func (p *PPU) IsVBlankStarted() bool {
	return p.scanline+1 == INITIAL_V_BLANK_SCANLINE && p.dot == 0
}

func (p *PPU) PushPixelColorToFrameBuffer(color uint32) {
	currentDot := max(int(p.dot)-1, 0)

	if currentDot >= MAX_VISIBLE_DOTS {
		return
	}

	if p.scanline >= MAX_VISIBLE_SCANLINES {
		return
	}

	p.frameBuffer[p.scanline][currentDot] = color
}

func (p *PPU) ClearFrameBuffer() {
	*p.frameBuffer = PPUFrameBuffer{}
}

func (p *PPU) GetFrameBuffer() *PPUFrameBuffer {
	return p.frameBuffer
}

func (p *PPU) SetVDirectly(v uint16) {
	p.v = v
}

func (p *PPU) SetTDirectly(t uint16) {
	p.t = t
}

func (p *PPU) GetV() uint16 {
	return p.v
}

func (p *PPU) GetFineY() byte {
	return byte(p.v >> 12)
}

func (p *PPU) SetFineX(value byte) {
	p.x = value & 0b111
}

func (p *PPU) GetFineX() byte {
	return p.x
}

func (p *PPU) GetCoarseX() byte {
	return byte(p.v & 0b11111)
}

func (p *PPU) GetCoarseY() byte {
	return byte((p.v >> 5) & 0b11111)
}

func (p *PPU) GetNametable() byte {
	const mask = 0b11
	return byte((p.v >> 10) & mask)
}

func (p *PPU) SetCurrentBgTileIndex(index byte) {
	p.bgLayer.SetTileIndex(index)
}

func (p *PPU) GetCurrentBgTileIndex() byte {
	return p.bgLayer.GetTileIndex()
}

func (p *PPU) SetCurrentBgAttribute(attribute byte) {
	p.bgLayer.SetTileAttributeIndex(p.calculateTileAttributeIndex(attribute))
}

func (p *PPU) GetCurrentBgAttribute() byte {
	return p.bgLayer.GetTileAttributeIndex()
}

func (p *PPU) SetLowBgPatternLatch(latch byte) {
	p.bgLayer.SetLowPatternLatch(latch)
}

func (p *PPU) GetLowBgPatternLatch() byte {
	return p.bgLayer.GetLowPatternLatch()
}

func (p *PPU) SetHighBgPatternLatch(latch byte) {
	p.bgLayer.SetHighPatternLatch(latch)
}

func (p *PPU) GetHighBgPatternLatch() byte {
	return p.bgLayer.GetHighPatternLatch()
}

func (p *PPU) GetNameTableAddress() uint16 {
	const nametable_base_address = 0x2000
	const nametable_v_register_mask = 0x0FFF
	return nametable_base_address | (p.v & nametable_v_register_mask)
}

func (p *PPU) GetAttributeTableAddress() uint16 {
	const attribute_table_base_address = 0x23C0
	const coarse_bits_mask = 0x0C00
	const coarse_y_mask = 0x38
	const coarse_x_mask = 0x7

	return attribute_table_base_address | (p.v & coarse_bits_mask) | ((p.v >> 4) & coarse_y_mask) | ((p.v >> 2) & coarse_x_mask)
}

func (p *PPU) GetPaletteIndexFromTileAttribute() byte {
	return p.bgLayer.GetTileAttributeIndex()
}

func (p *PPU) GetShiftRegisters() (uint16, uint16, byte, byte) {
	return p.bgLayer.GetLowPatternShiftRegister(), p.bgLayer.GetHighPatternShiftRegister(), p.bgLayer.GetLowAttributeShiftRegister(), p.bgLayer.GetHighAttributeShiftRegister()
}

func (p *PPU) LoadBgShiftRegistersFromLatches() {
	p.bgLayer.LoadShiftRegistersFromLatches()
}

func (p *PPU) GetPaletteIndex() byte {
	const highest_bit_index = 15
	bitPosition := highest_bit_index - p.GetFineX()
	patternHighBit := getBitFromBitPositionOn2ByteRegister(p.bgLayer.GetHighPatternShiftRegister(), bitPosition)
	patternLowBit := getBitFromBitPositionOn2ByteRegister(p.bgLayer.GetLowPatternShiftRegister(), bitPosition)
	attributeHighBit := getBitFromBitPositionOnByteRegister(p.bgLayer.GetHighAttributeShiftRegister(), p.GetFineX())
	attributeLowBit := getBitFromBitPositionOnByteRegister(p.bgLayer.GetLowAttributeShiftRegister(), p.GetFineX())

	return (attributeHighBit << 3) | (attributeLowBit << 2) | (byte(patternHighBit) << 1) | byte(patternLowBit)
}

func (p *PPU) calculateTileAttributeIndex(attibute byte) byte {
	const palette_mask = 0b11
	const coarse_x_mask = 0b10
	const coarse_y_mask = 0b00010_00000

	attrPosition := byte((((p.v & coarse_x_mask) >> 1) | ((p.v & coarse_y_mask) >> 5)))
	return attibute >> (attrPosition * 2) & palette_mask
}

func getBitFromBitPositionOn2ByteRegister(register uint16, bitPosition byte) uint16 {
	value := register & (1 << bitPosition)
	return value >> bitPosition
}

func getBitFromBitPositionOnByteRegister(register byte, bitPosition byte) byte {
	value := register & (1 << bitPosition)
	return value >> bitPosition
}

func (p *PPU) flipHNametable() {
	const mask = 0b1_00000_00000
	a := p.v ^ mask
	p.v = a
}

func (p *PPU) clearCoarseX() {
	p.v ^= (p.v & 0b11111)
}

func (p *PPU) copyCoarseXFromTtoV() {
	const coarse_x_mask uint16 = 0b1_00000_11111
	p.v = p.v ^ (p.v & coarse_x_mask)
	p.v |= (p.t & coarse_x_mask)
}

//TODO: implement increment in x and y coarse
