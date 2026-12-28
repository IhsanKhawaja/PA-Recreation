package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// rl.DrawMeshInstanced makes and frees a buffer on the graphics card for
// every call. A battle needs hundreds of calls (each moving part of each
// model at each detail level), and that alone took most of a frame. An
// instBatch gathers the matrices of a whole pass instead, uploads them once
// and draws every mesh from that one buffer.

type instBatch struct {
	data  [][16]float32
	draws []instDraw
	vbo   uint32
	n     int // matrices the buffer holds
	keep  bool
}

type instDraw struct {
	mesh     *lookMesh
	from, to int32
}

// glMatrix is m as the graphics card reads it, column by column.
func glMatrix(m *rl.Matrix) [16]float32 {
	return [16]float32{m.M0, m.M1, m.M2, m.M3, m.M4, m.M5, m.M6, m.M7, m.M8, m.M9, m.M10, m.M11, m.M12, m.M13, m.M14, m.M15}
}

func (b *instBatch) reset() { b.data, b.draws, b.keep = b.data[:0], b.draws[:0], false }

func (b *instBatch) add(mesh *lookMesh, mats []rl.Matrix) {
	if len(mats) == 0 || len(mesh.parts) == 0 {
		return
	}
	from := int32(len(b.data))
	for i := range mats {
		b.data = append(b.data, glMatrix(&mats[i]))
	}
	b.draws = append(b.draws, instDraw{mesh, from, int32(len(b.data))})
}

func (b *instBatch) upload() {
	if b.keep || len(b.data) == 0 {
		return
	}
	// A new buffer, not an update: the old one may still be in use for the
	// last frame, and waiting for it would cost more.
	b.unload()
	b.vbo, b.n, b.keep = rl.LoadVertexBuffer(b.data, true), len(b.data), true
}

func (b *instBatch) unload() {
	if b.vbo != 0 {
		rl.UnloadVertexBuffer(b.vbo)
	}
	b.vbo, b.n, b.keep = 0, 0, false
}

// draw draws the batch with sh, inside BeginMode3D. sh's other uniforms are
// set already.
func (b *instBatch) draw(sh rl.Shader, st *lookStats) {
	b.upload()
	if len(b.draws) == 0 {
		return
	}
	rl.DrawRenderBatchActive()
	rl.EnableShader(sh.ID)
	rl.SetUniformMatrix(sh.GetLocation(rl.ShaderLocMatrixMvp), rl.MatrixMultiply(rl.GetMatrixModelview(), rl.GetMatrixProjection()))
	at := uint32(sh.GetLocation(rl.ShaderLocVertexInstancetransform))
	for _, d := range b.draws {
		for i := range d.mesh.parts {
			p := &d.mesh.parts[i]
			rl.EnableVertexArray(p.VaoID)
			rl.EnableVertexBuffer(b.vbo)
			for c := range uint32(4) {
				rl.EnableVertexAttribute(at + c)
				rl.SetVertexAttribute(at+c, 4, rl.Float, false, 64, d.from*64+int32(c)*16)
				rl.SetVertexAttributeDivisor(at+c, 1)
			}
			rl.DrawVertexArrayElementsInstanced(0, p.TriangleCount*3, nil, d.to-d.from)
			st.draws++
		}
		st.tris += d.mesh.tris * int(d.to-d.from)
	}
	rl.DisableVertexArray()
	rl.DisableVertexBuffer()
	rl.DisableShader()
}
